// Package aqwebsocket 提供 WebSocket 服务启动工具，支持心跳、日志拦截、优雅退出等。
package aqwebsocket

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/annie-lv/lynlib/aqlog"
	"github.com/annie-lv/lynlib/config"
	aqoptions "github.com/annie-lv/lynlib/options"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
)

const (
	DefaultPort = 8080
	// 心跳配置
	defaultPingPeriod = 30 * time.Second
	defaultPongWait   = 60 * time.Second
	defaultReadWait   = 60 * time.Second
	defaultWriteWait  = 10 * time.Second
	// 消息缓冲区大小
	defaultMessageBufferSize = 256
	// HTTP Server 配置
	defaultReadTimeout  = 15 * time.Second
	defaultWriteTimeout = 15 * time.Second
	defaultIdleTimeout  = 60 * time.Second
	// 消息大小限制（默认 512KB）
	defaultMaxMessageSize = 512 * 1024
	// WebSocket 缓冲区大小
	defaultReadBufferSize  = 1024
	defaultWriteBufferSize = 1024
	// 优雅关闭超时
	defaultShutdownTimeout = 5 * time.Second
)

// Options WebSocket Server 启动参数。
type Options struct {
	// Addr 监听地址（优先级高于 Port）
	Addr string
	// Port 监听端口（当 Addr 为空时生效）
	Port int
	// Path WebSocket 路径，默认为 "/ws"
	Path string
	// PingPeriod 服务端发送 ping 的间隔
	PingPeriod time.Duration
	// PongWait 等待 pong 响应的超时时间
	PongWait time.Duration
	// ReadWait 读取消息的超时时间
	ReadWait time.Duration
	// WriteWait 写入消息的超时时间
	WriteWait time.Duration
	// MessageBufferSize 消息缓冲区大小
	MessageBufferSize int
	// MaxMessageSize 最大消息大小（字节），0 表示无限制
	MaxMessageSize int64
	// CheckOrigin 检查 Origin 的函数，nil 表示允许所有来源
	CheckOrigin func(r *http.Request) bool
	// EnableCompression 是否启用压缩
	EnableCompression bool
	// ReadBufferSize WebSocket 读缓冲区大小
	ReadBufferSize int
	// WriteBufferSize WebSocket 写缓冲区大小
	WriteBufferSize int
	// HTTP Server 配置
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

// DefaultOptions 返回默认配置。
func DefaultOptions() Options {
	return Options{
		Port:              DefaultPort,
		Path:              "/ws",
		PingPeriod:        defaultPingPeriod,
		PongWait:          defaultPongWait,
		ReadWait:          defaultReadWait,
		WriteWait:         defaultWriteWait,
		MessageBufferSize: defaultMessageBufferSize,
		MaxMessageSize:    defaultMaxMessageSize,
		CheckOrigin: func(r *http.Request) bool {
			return true // 生产环境应该验证 Origin
		},
		EnableCompression: true,
		ReadBufferSize:    defaultReadBufferSize,
		WriteBufferSize:   defaultWriteBufferSize,
		ReadTimeout:       defaultReadTimeout,
		WriteTimeout:      defaultWriteTimeout,
		IdleTimeout:       defaultIdleTimeout,
	}
}

// ListenAddr 返回最终监听地址。
func (o Options) ListenAddr() string {
	if o.Addr != "" {
		return o.Addr
	}
	return fmt.Sprintf(":%d", o.Port)
}

func (o Options) normalized() Options {
	if o.Port == 0 {
		o.Port = DefaultPort
	}
	if o.Path == "" {
		o.Path = "/ws"
	}
	if o.PingPeriod <= 0 {
		o.PingPeriod = defaultPingPeriod
	}
	if o.PongWait <= 0 {
		o.PongWait = defaultPongWait
	}
	if o.ReadWait <= 0 {
		o.ReadWait = defaultReadWait
	}
	if o.WriteWait <= 0 {
		o.WriteWait = defaultWriteWait
	}
	if o.MessageBufferSize <= 0 {
		o.MessageBufferSize = defaultMessageBufferSize
	}
	if o.MaxMessageSize <= 0 {
		o.MaxMessageSize = defaultMaxMessageSize
	}
	if o.ReadBufferSize <= 0 {
		o.ReadBufferSize = defaultReadBufferSize
	}
	if o.WriteBufferSize <= 0 {
		o.WriteBufferSize = defaultWriteBufferSize
	}
	if o.ReadTimeout <= 0 {
		o.ReadTimeout = defaultReadTimeout
	}
	if o.WriteTimeout <= 0 {
		o.WriteTimeout = defaultWriteTimeout
	}
	if o.IdleTimeout <= 0 {
		o.IdleTimeout = defaultIdleTimeout
	}
	return o
}

// MessageHandler 消息处理函数类型。
type MessageHandler func(conn *Connection, message []byte)

// OnConnectHandler 连接建立时的回调函数。
// 如果需要在连接建立时访问原始 HTTP 请求，可以使用 OnConnectWithRequestHandler。
type OnConnectHandler func(conn *Connection)

// OnConnectWithRequestHandler 连接建立时的回调函数，可以访问原始 HTTP 请求。
// 用于从请求中提取用户ID等信息。
type OnConnectWithRequestHandler func(conn *Connection, r *http.Request)

// OnDisconnectHandler 连接断开时的回调函数。
type OnDisconnectHandler func(conn *Connection, err error)

// LoggingInterceptor 日志拦截器函数类型，用于包装 MessageHandler 并添加日志。
type LoggingInterceptor func(logger *aqlog.Logger, handler MessageHandler) MessageHandler

// DefaultLoggingInterceptor 默认日志拦截器，使用 aqlog.LoggingWebSocketInterceptor。
func DefaultLoggingInterceptor(logger *aqlog.Logger, handler MessageHandler) MessageHandler {
	interceptor := aqlog.LoggingWebSocketInterceptor(logger)
	return func(conn *Connection, message []byte) {
		interceptor(conn, message, func(c aqlog.WebSocketConnection, msg []byte) {
			handler(conn, msg)
		})
	}
}

// Connection WebSocket 连接封装。
type Connection struct {
	conn       *websocket.Conn
	logger     *aqlog.Logger
	remoteAddr string
	ctx        context.Context
	cancel     context.CancelFunc
	sendChan   chan []byte
	mu         sync.RWMutex
	closed     bool
	opt        Options
	handler    MessageHandler
	// 连接元数据
	metadata map[string]any
	metaMu   sync.RWMutex
}

// RemoteAddr 返回远程地址（实现 aqlog.WebSocketConnection 接口）。
func (c *Connection) RemoteAddr() string {
	return c.remoteAddr
}

// SetMetadata 设置连接元数据。
func (c *Connection) SetMetadata(key string, value any) {
	c.metaMu.Lock()
	defer c.metaMu.Unlock()
	if c.metadata == nil {
		c.metadata = make(map[string]any)
	}
	c.metadata[key] = value
}

// GetMetadata 获取连接元数据。
func (c *Connection) GetMetadata(key string) (any, bool) {
	c.metaMu.RLock()
	defer c.metaMu.RUnlock()
	if c.metadata == nil {
		return nil, false
	}
	value, ok := c.metadata[key]
	return value, ok
}

// Send 发送消息。
func (c *Connection) Send(message []byte) error {
	if c.isClosed() {
		return fmt.Errorf("connection is closed")
	}
	select {
	case c.sendChan <- message:
		return nil
	case <-c.ctx.Done():
		return c.ctx.Err()
	default:
		if c.logger != nil {
			c.logger.Warn("Send buffer full, dropping message", zap.String("remote", c.remoteAddr))
		}
		return fmt.Errorf("send buffer full")
	}
}

// Close 关闭连接。
func (c *Connection) Close() {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.closed = true
	c.mu.Unlock()

	c.cancel()
	close(c.sendChan)
	c.conn.Close()
}

func (c *Connection) isClosed() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.closed
}

func newConnection(conn *websocket.Conn, logger *aqlog.Logger, opt Options, handler MessageHandler) *Connection {
	ctx, cancel := context.WithCancel(context.Background())
	return &Connection{
		conn:       conn,
		logger:     logger,
		remoteAddr: conn.RemoteAddr().String(),
		ctx:        ctx,
		cancel:     cancel,
		sendChan:   make(chan []byte, opt.MessageBufferSize),
		opt:        opt,
		handler:    handler,
		metadata:   make(map[string]any),
	}
}

// runPingTicker 运行心跳 goroutine，定期发送 ping 消息。
func (c *Connection) runPingTicker(ctx context.Context) error {
	ticker := time.NewTicker(c.opt.PingPeriod)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if c.isClosed() {
				return nil
			}
			if err := c.sendPing(); err != nil {
				return err
			}
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// sendPing 发送 ping 消息。
func (c *Connection) sendPing() error {
	c.conn.SetWriteDeadline(time.Now().Add(c.opt.WriteWait))
	if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
		if c.logger != nil {
			c.logger.Debug("Failed to send ping", zap.String("remote", c.remoteAddr), zap.Error(err))
		}
		return err
	}
	return nil
}

// runWriter 运行写入 goroutine，从 sendChan 读取消息并写入连接。
func (c *Connection) runWriter(ctx context.Context) error {
	for {
		select {
		case message, ok := <-c.sendChan:
			if !ok {
				return c.sendCloseMessage()
			}
			if err := c.writeMessage(message); err != nil {
				return err
			}
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// writeMessage 写入消息到连接。
func (c *Connection) writeMessage(message []byte) error {
	c.conn.SetWriteDeadline(time.Now().Add(c.opt.WriteWait))
	if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
		if c.logger != nil {
			c.logger.Error("Failed to write message", zap.String("remote", c.remoteAddr), zap.Error(err))
		}
		return err
	}
	return nil
}

// sendCloseMessage 发送关闭消息。
func (c *Connection) sendCloseMessage() error {
	_ = c.conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
	return nil
}

// runReader 运行读取 goroutine，从连接读取消息并处理。
func (c *Connection) runReader(ctx context.Context) error {
	defer func() {
		if err := recover(); err != nil {
			if c.logger != nil {
				c.logger.Error("Reader panic recovered", zap.String("remote", c.remoteAddr), zap.Any("error", err))
			}
		}
		c.Close()
	}()

	c.setupReader()

	for {
		if c.isClosed() {
			return nil
		}

		messageType, message, err := c.readMessage()
		if err != nil {
			return c.handleReadError(err)
		}

		if err := c.handleMessage(messageType, message); err != nil {
			return err
		}
	}
}

// setupReader 设置读取器的配置（pong handler、消息大小限制等）。
func (c *Connection) setupReader() {
	c.conn.SetReadDeadline(time.Now().Add(c.opt.PongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(c.opt.PongWait))
		return nil
	})

	if c.opt.MaxMessageSize > 0 {
		c.conn.SetReadLimit(c.opt.MaxMessageSize)
	}
}

// readMessage 从连接读取消息。
func (c *Connection) readMessage() (int, []byte, error) {
	c.conn.SetReadDeadline(time.Now().Add(c.opt.ReadWait))
	return c.conn.ReadMessage()
}

// handleReadError 处理读取错误。
func (c *Connection) handleReadError(err error) error {
	if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
		if c.logger != nil {
			c.logger.Error("WebSocket read error", zap.String("remote", c.remoteAddr), zap.Error(err))
		}
	}
	return err
}

// handleMessage 处理接收到的消息。
func (c *Connection) handleMessage(messageType int, message []byte) error {
	switch messageType {
	case websocket.PingMessage:
		return c.handlePing()
	case websocket.CloseMessage:
		return nil // 正常关闭，返回 nil
	case websocket.TextMessage, websocket.BinaryMessage:
		c.handleBusinessMessage(message)
		return nil
	default:
		return nil
	}
}

// handlePing 处理客户端发送的 ping 消息，回复 pong。
func (c *Connection) handlePing() error {
	c.conn.SetWriteDeadline(time.Now().Add(c.opt.WriteWait))
	if err := c.conn.WriteMessage(websocket.PongMessage, nil); err != nil {
		if c.logger != nil {
			c.logger.Error("Failed to send pong", zap.String("remote", c.remoteAddr), zap.Error(err))
		}
		return err
	}
	return nil
}

// handleBusinessMessage 处理业务消息。
func (c *Connection) handleBusinessMessage(message []byte) {
	if c.handler == nil {
		return
	}

	defer func() {
		if err := recover(); err != nil {
			if c.logger != nil {
				c.logger.Error("Message handler panic", zap.String("remote", c.remoteAddr), zap.Any("error", err))
			}
		}
	}()

	c.handler(c, message)
}

// run 运行连接的所有 goroutine（心跳、写入、读取），使用 errgroup 统一管理。
func (c *Connection) run() error {
	g, ctx := errgroup.WithContext(c.ctx)

	g.Go(func() error { return c.runPingTicker(ctx) })
	g.Go(func() error { return c.runWriter(ctx) })
	g.Go(func() error { return c.runReader(ctx) })

	return g.Wait()
}

type runConfig struct {
	logger                *aqlog.Logger
	interceptor           LoggingInterceptor
	onConnect             OnConnectHandler
	onConnectWithRequest  OnConnectWithRequestHandler
	onDisconnect          OnDisconnectHandler
	autoRegisterToDefault bool // 是否自动注册到默认管理器
}

// RunOption 运行时可选参数。
type RunOption = aqoptions.RunOption[runConfig]

// WithLogger 配置日志拦截器。
func WithLogger(logger *aqlog.Logger, interceptor LoggingInterceptor) RunOption {
	return func(cfg *runConfig) {
		cfg.logger = logger
		cfg.interceptor = interceptor
	}
}

// WithOnConnect 配置连接建立时的回调。
func WithOnConnect(handler OnConnectHandler) RunOption {
	return func(cfg *runConfig) {
		cfg.onConnect = handler
	}
}

// WithOnConnectWithRequest 配置连接建立时的回调，可以访问原始 HTTP 请求。
// 用于从请求中提取用户ID等信息。
func WithOnConnectWithRequest(handler OnConnectWithRequestHandler) RunOption {
	return func(cfg *runConfig) {
		cfg.onConnectWithRequest = handler
	}
}

// WithOnDisconnect 配置连接断开时的回调。
func WithOnDisconnect(handler OnDisconnectHandler) RunOption {
	return func(cfg *runConfig) {
		cfg.onDisconnect = handler
	}
}

// WithAutoRegisterToDefaultManager 配置是否自动注册连接到默认管理器。
// 启用后，连接建立时自动添加到默认管理器，断开时自动移除。
func WithAutoRegisterToDefaultManager(enabled bool) RunOption {
	return func(cfg *runConfig) {
		cfg.autoRegisterToDefault = enabled
	}
}

// handleConnection 处理单个 WebSocket 连接。
func handleConnection(conn *websocket.Conn, r *http.Request, logger *aqlog.Logger, opt Options, handler MessageHandler, cfg *runConfig) {
	wsConn := newConnection(conn, logger, opt, handler)

	if logger != nil {
		logger.Info("WebSocket client connected", zap.String("remote", wsConn.remoteAddr))
	}

	// 自动注册到默认管理器
	if cfg.autoRegisterToDefault {
		defaultMgr := GetDefaultManager()
		defaultMgr.AddConnection(wsConn)

		// 尝试从请求中提取 key（可选）
		if key := extractKeyFromRequest(r); key != "" {
			defaultMgr.SetKey(wsConn, key)
		}
	}

	// 优先使用带请求的回调（可以访问原始请求）
	if cfg.onConnectWithRequest != nil {
		cfg.onConnectWithRequest(wsConn, r)
	} else if cfg.onConnect != nil {
		cfg.onConnect(wsConn)
	}

	defer func() {
		wsConn.Close()

		// 自动从默认管理器移除
		if cfg.autoRegisterToDefault {
			GetDefaultManager().RemoveConnection(wsConn)
		}

		if cfg.onDisconnect != nil {
			cfg.onDisconnect(wsConn, nil)
		}
		if logger != nil {
			logger.Info("WebSocket client disconnected", zap.String("remote", wsConn.remoteAddr))
		}
	}()

	if err := wsConn.run(); err != nil && err != context.Canceled {
		if logger != nil {
			logger.Debug("WebSocket connection error", zap.String("remote", wsConn.remoteAddr), zap.Error(err))
		}
	}
}

// createUpgrader 创建 WebSocket upgrader。
func createUpgrader(opt Options) websocket.Upgrader {
	return websocket.Upgrader{
		CheckOrigin:       opt.CheckOrigin,
		EnableCompression: opt.EnableCompression,
		ReadBufferSize:    opt.ReadBufferSize,
		WriteBufferSize:   opt.WriteBufferSize,
	}
}

// createHTTPServer 创建 HTTP Server。
func createHTTPServer(addr string, handler http.Handler, opt Options) *http.Server {
	return &http.Server{
		Addr:         addr,
		Handler:      handler,
		ReadTimeout:  opt.ReadTimeout,
		WriteTimeout: opt.WriteTimeout,
		IdleTimeout:  opt.IdleTimeout,
	}
}

// Run 启动 WebSocket Server，直到 ctx 结束或返回错误。
func Run(ctx context.Context, opt Options, handler MessageHandler, opts ...RunOption) error {
	if ctx == nil {
		ctx = context.Background()
	}
	opt = opt.normalized()
	cfg := aqoptions.ApplyRunOptions(opts)

	// 应用日志拦截器
	if cfg.logger != nil && cfg.interceptor != nil {
		handler = cfg.interceptor(cfg.logger, handler)
	}

	upgrader := createUpgrader(opt)
	mux := http.NewServeMux()

	mux.HandleFunc(opt.Path, func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			if cfg.logger != nil {
				cfg.logger.Error("WebSocket upgrade failed", zap.String("remote", r.RemoteAddr), zap.Error(err))
			}
			return
		}

		var logger *aqlog.Logger
		if cfg.logger != nil {
			logger = cfg.logger.Named("websocket")
		}

		handleConnection(conn, r, logger, opt, handler, &cfg)
	})

	addr := opt.ListenAddr()
	server := createHTTPServer(addr, mux, opt)

	if cfg.logger != nil {
		cfg.logger.Info("WebSocket server starting", zap.String("address", addr), zap.String("path", opt.Path))
	}

	return runServer(ctx, server)
}

// runServer 运行 HTTP Server，支持优雅关闭。
func runServer(ctx context.Context, server *http.Server) error {
	errCh := make(chan error, 1)
	go func() {
		errCh <- server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), defaultShutdownTimeout)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	case err := <-errCh:
		return err
	}
}

// OptionsFromYAMLReader 从配置读取器创建 Options，配置路径：
//   - websocket.port、websocket.addr、websocket.path
//   - websocket.ping_period、websocket.pong_wait、websocket.read_wait、websocket.write_wait
//   - websocket.message_buffer_size、websocket.max_message_size
//   - websocket.enable_compression
//   - websocket.read_buffer_size、websocket.write_buffer_size
//   - websocket.read_timeout、websocket.write_timeout、websocket.idle_timeout
func OptionsFromYAMLReader(reader config.YAMLConfigReader, base Options) Options {
	opt := base.normalized()

	if reader != nil {
		// 读取端口
		if port, err := reader.ReadInt("websocket", "port"); err == nil && port > 0 {
			opt.Port = port
		}

		// 读取心跳配置（秒）
		if pingPeriod, err := reader.ReadInt("websocket", "ping_period"); err == nil && pingPeriod > 0 {
			opt.PingPeriod = time.Duration(pingPeriod) * time.Second
		}
		if pongWait, err := reader.ReadInt("websocket", "pong_wait"); err == nil && pongWait > 0 {
			opt.PongWait = time.Duration(pongWait) * time.Second
		}
		if readWait, err := reader.ReadInt("websocket", "read_wait"); err == nil && readWait > 0 {
			opt.ReadWait = time.Duration(readWait) * time.Second
		}
		if writeWait, err := reader.ReadInt("websocket", "write_wait"); err == nil && writeWait > 0 {
			opt.WriteWait = time.Duration(writeWait) * time.Second
		}

		// 读取缓冲区配置
		if bufferSize, err := reader.ReadInt("websocket", "message_buffer_size"); err == nil && bufferSize > 0 {
			opt.MessageBufferSize = bufferSize
		}
		if maxSize, err := reader.ReadInt("websocket", "max_message_size"); err == nil && maxSize > 0 {
			opt.MaxMessageSize = int64(maxSize)
		}
		if readBufferSize, err := reader.ReadInt("websocket", "read_buffer_size"); err == nil && readBufferSize > 0 {
			opt.ReadBufferSize = readBufferSize
		}
		if writeBufferSize, err := reader.ReadInt("websocket", "write_buffer_size"); err == nil && writeBufferSize > 0 {
			opt.WriteBufferSize = writeBufferSize
		}

		// 读取 HTTP Server 超时配置（秒）
		if readTimeout, err := reader.ReadInt("websocket", "read_timeout"); err == nil && readTimeout > 0 {
			opt.ReadTimeout = time.Duration(readTimeout) * time.Second
		}
		if writeTimeout, err := reader.ReadInt("websocket", "write_timeout"); err == nil && writeTimeout > 0 {
			opt.WriteTimeout = time.Duration(writeTimeout) * time.Second
		}
		if idleTimeout, err := reader.ReadInt("websocket", "idle_timeout"); err == nil && idleTimeout > 0 {
			opt.IdleTimeout = time.Duration(idleTimeout) * time.Second
		}

		// 读取地址（优先级高于端口）
		if addr, err := reader.ReadString("websocket", "addr"); err == nil && addr != "" {
			opt.Addr = addr
		}

		// 读取路径
		if path, err := reader.ReadString("websocket", "path"); err == nil && path != "" {
			opt.Path = path
		}

		// 读取压缩配置
		if compression, err := reader.ReadString("websocket", "enable_compression"); err == nil {
			opt.EnableCompression = compression == "true" || compression == "1"
		}
	}

	return opt
}

// Service 服务接口，用于多服务协调启动。
type Service interface {
	Name() string
	Run(ctx context.Context) error
}

type websocketService struct {
	name    string
	opt     Options
	handler MessageHandler
	opts    []RunOption
}

func (s *websocketService) Name() string {
	return s.name
}

func (s *websocketService) Run(ctx context.Context) error {
	return Run(ctx, s.opt, s.handler, s.opts...)
}

// NewWebSocketService 创建 WebSocket 服务实例。
func NewWebSocketService(name string, opt Options, handler MessageHandler, opts ...RunOption) Service {
	return &websocketService{
		name:    name,
		opt:     opt,
		handler: handler,
		opts:    opts,
	}
}

// RunWithYAML 从 YAML 配置读取参数并启动 WebSocket 服务，自动处理信号。
func RunWithYAML(reader config.YAMLConfigReader, handler MessageHandler, opts ...RunOption) error {
	opt := OptionsFromYAMLReader(reader, DefaultOptions())
	svc := NewWebSocketService("websocket", opt, handler, opts...)
	return RunServices(svc)
}

// RunServices 运行多个服务，自动处理信号和优雅退出。
func RunServices(services ...Service) error {
	if len(services) == 0 {
		return fmt.Errorf("no services to run")
	}

	ctx, stop := signalNotifyContext(context.Background())
	defer stop()

	errCh := make(chan error, len(services))
	for _, svc := range services {
		svc := svc
		go func() {
			if err := svc.Run(ctx); err != nil {
				errCh <- fmt.Errorf("%s service failed: %w", svc.Name(), err)
			}
		}()
	}

	select {
	case <-ctx.Done():
		return nil
	case err := <-errCh:
		return err
	}
}

// signalNotifyContext 创建信号上下文。
func signalNotifyContext(parent context.Context) (context.Context, context.CancelFunc) {
	return signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM)
}

// extractKeyFromRequest 从 HTTP 请求中提取 key（用于自动注册）。
// 按优先级尝试：URL 参数 key、Header X-Connection-Key、Cookie key。
func extractKeyFromRequest(r *http.Request) string {
	// 从 URL 查询参数获取
	if key := r.URL.Query().Get("key"); key != "" {
		return strings.TrimSpace(key)
	}

	// 从 Header 获取
	if key := r.Header.Get("X-Connection-Key"); key != "" {
		return strings.TrimSpace(key)
	}

	// 从 Cookie 获取
	if cookie, err := r.Cookie("key"); err == nil && cookie != nil && cookie.Value != "" {
		return strings.TrimSpace(cookie.Value)
	}

	return "" // 如果都没有，返回空字符串
}
