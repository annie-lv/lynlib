// Package aqgrpc 提供 gRPC 服务启动工具，支持监听、health、reflection、优雅退出等。
package aqgrpc

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/annie-lv/lynlib/aqlog"
	"github.com/annie-lv/lynlib/config"
	aqoptions "github.com/annie-lv/lynlib/options"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

const (
	DefaultPort            = 9090
	defaultShutdownTimeout = 5 * time.Second
)

// Options gRPC Server 启动参数。
type Options struct {
	// Addr 监听地址（优先级高于 Port）
	Addr string
	// Port 监听端口（当 Addr 为空时生效）
	Port int
	// EnableReflection 是否开启 gRPC reflection
	EnableReflection bool
	// EnableHealth 是否开启 gRPC health check
	EnableHealth bool
	// HealthServiceName health service 名称，空串表示全局
	HealthServiceName string
	// ShutdownTimeout 优雅退出超时时间
	ShutdownTimeout time.Duration
}

// DefaultOptions 返回默认配置。
func DefaultOptions() Options {
	return Options{
		Port:             DefaultPort,
		EnableReflection: true,
		EnableHealth:     true,
		ShutdownTimeout:  defaultShutdownTimeout,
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
	if o.ShutdownTimeout <= 0 {
		o.ShutdownTimeout = defaultShutdownTimeout
	}
	return o
}

// RegisterFunc 用于注册 gRPC service。
type RegisterFunc func(*grpc.Server)

type runConfig struct {
	server            *grpc.Server // 如果提供，直接使用；否则自动创建
	serverOpts        []grpc.ServerOption
	unaryInterceptors []grpc.UnaryServerInterceptor // 收集所有拦截器
}

// RunOption 运行时可选参数。
type RunOption = aqoptions.RunOption[runConfig]

// WithServer 使用已创建的 grpc.Server。
func WithServer(s *grpc.Server) RunOption {
	return func(cfg *runConfig) {
		cfg.server = s
	}
}

// WithServerOptions 追加 grpc.ServerOption（拦截器、TLS 等）。
func WithServerOptions(opts ...grpc.ServerOption) RunOption {
	return func(cfg *runConfig) {
		if cfg.server == nil {
			cfg.serverOpts = append(cfg.serverOpts, opts...)
		}
	}
}

// applyInterceptors 将收集的拦截器应用到 serverOpts 中。
func applyInterceptors(cfg *runConfig) {
	if len(cfg.unaryInterceptors) == 0 {
		return
	}
	cfg.serverOpts = append(cfg.serverOpts, grpc.ChainUnaryInterceptor(cfg.unaryInterceptors...))
}

// createServer 创建或使用已提供的 gRPC Server。
func createServer(cfg *runConfig) *grpc.Server {
	if cfg.server != nil {
		return cfg.server
	}
	applyInterceptors(cfg)
	return grpc.NewServer(cfg.serverOpts...)
}

// registerHealthService 注册 health 服务。
func registerHealthService(s *grpc.Server, serviceName string) {
	hs := health.NewServer()
	hs.SetServingStatus(serviceName, healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(s, hs)
}

// registerBuiltinServices 注册内置服务（health、reflection）。
func registerBuiltinServices(s *grpc.Server, opt Options, useCustomServer bool) {
	// 仅在自动创建的 server 上，或用户明确要求时注册
	if useCustomServer && !opt.EnableHealth {
		return
	}

	if opt.EnableHealth {
		registerHealthService(s, opt.HealthServiceName)
	}
	if opt.EnableReflection {
		reflection.Register(s)
	}
}

// registerServices 注册所有服务（内置服务 + 业务服务）。
func registerServices(s *grpc.Server, opt Options, register RegisterFunc, useCustomServer bool) {
	registerBuiltinServices(s, opt, useCustomServer)
	if register != nil {
		register(s)
	}
}

// runServer 运行 gRPC Server，直到 ctx 结束或返回错误。
func runServer(ctx context.Context, s *grpc.Server, lis net.Listener, timeout time.Duration) error {
	errCh := make(chan error, 1)
	go func() {
		errCh <- s.Serve(lis)
	}()

	select {
	case <-ctx.Done():
		return gracefulStop(s, timeout)
	case err := <-errCh:
		return handleServeError(err)
	}
}

// handleServeError 处理 Serve 返回的错误。
func handleServeError(err error) error {
	// 正常停止场景：Stop/GracefulStop 或 listener 被关闭导致 Serve 退出
	if err == nil || errors.Is(err, grpc.ErrServerStopped) || errors.Is(err, net.ErrClosed) {
		return nil
	}
	return err
}

// gracefulStop 优雅停止 gRPC Server。
func gracefulStop(s *grpc.Server, timeout time.Duration) error {
	if timeout <= 0 {
		timeout = defaultShutdownTimeout
	}

	done := make(chan struct{})
	go func() {
		s.GracefulStop()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-time.After(timeout):
		s.Stop()
		return nil
	}
}

// Run 创建 listener 并启动 gRPC Server，直到 ctx 结束或返回错误。
func Run(ctx context.Context, opt Options, register RegisterFunc, opts ...RunOption) error {
	if ctx == nil {
		ctx = context.Background()
	}
	opt = opt.normalized()

	addr := opt.ListenAddr()
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen %s failed: %w", addr, err)
	}
	defer func() { _ = lis.Close() }()

	return Serve(ctx, lis, opt, register, opts...)
}

// Serve 使用已创建的 listener 启动 gRPC Server，直到 ctx 结束或返回错误。
func Serve(ctx context.Context, lis net.Listener, opt Options, register RegisterFunc, opts ...RunOption) error {
	if ctx == nil {
		ctx = context.Background()
	}
	opt = opt.normalized()
	cfg := aqoptions.ApplyRunOptions(opts)

	if lis == nil {
		return fmt.Errorf("listener is nil")
	}

	s := createServer(&cfg)
	useCustomServer := cfg.server != nil
	registerServices(s, opt, register, useCustomServer)

	return runServer(ctx, s, lis, opt.ShutdownTimeout)
}

// NotifyContext signal.NotifyContext 的包装。
func NotifyContext(parent context.Context, signals ...os.Signal) (context.Context, context.CancelFunc) {
	return signal.NotifyContext(parent, signals...)
}

// OptionsFromYAML 从 YAML 配置创建 Options（未实现，请使用 OptionsFromYAMLReader）。
func OptionsFromYAML(base Options) Options {
	return base.normalized()
}

// readIntFromConfig 从配置读取器读取整数配置。
func readIntFromConfig(reader config.YAMLConfigReader, section, key string) (int, bool) {
	if reader == nil {
		return 0, false
	}
	value, err := reader.ReadInt(section, key)
	return value, err == nil && value > 0
}

// readStringFromConfig 从配置读取器读取字符串配置。
func readStringFromConfig(reader config.YAMLConfigReader, section, key string) (string, bool) {
	if reader == nil {
		return "", false
	}
	value, err := reader.ReadString(section, key)
	return value, err == nil && value != ""
}

// parseBoolConfig 解析布尔配置值。
func parseBoolConfig(value string) bool {
	return value == "true" || value == "1"
}

// OptionsFromYAMLReader 从配置读取器创建 Options。
// 配置路径：grpc.port、grpc.addr、grpc.enable_reflection、grpc.enable_health、grpc.shutdown_timeout。
func OptionsFromYAMLReader(reader config.YAMLConfigReader, base Options) Options {
	opt := base.normalized()

	if port, ok := readIntFromConfig(reader, "grpc", "port"); ok {
		opt.Port = port
	}

	if timeout, ok := readIntFromConfig(reader, "grpc", "shutdown_timeout"); ok {
		opt.ShutdownTimeout = time.Duration(timeout) * time.Second
	}

	if addr, ok := readStringFromConfig(reader, "grpc", "addr"); ok {
		opt.Addr = addr
	}

	if reflection, ok := readStringFromConfig(reader, "grpc", "enable_reflection"); ok {
		opt.EnableReflection = parseBoolConfig(reflection)
	}

	if health, ok := readStringFromConfig(reader, "grpc", "enable_health"); ok {
		opt.EnableHealth = parseBoolConfig(health)
	}

	return opt
}

// Service 服务接口，用于多服务协调启动。
type Service interface {
	Name() string
	Run(ctx context.Context) error
}

type grpcService struct {
	name     string
	opt      Options
	register RegisterFunc
	opts     []RunOption
}

func (s *grpcService) Name() string {
	return s.name
}

func (s *grpcService) Run(ctx context.Context) error {
	return Run(ctx, s.opt, s.register, s.opts...)
}

// NewGRPCService 创建 gRPC 服务实例。
func NewGRPCService(name string, opt Options, register RegisterFunc, opts ...RunOption) Service {
	return &grpcService{
		name:     name,
		opt:      opt,
		register: register,
		opts:     opts,
	}
}

// startService 启动单个服务。
func startService(svc Service, ctx context.Context, errCh chan<- error) {
	if err := svc.Run(ctx); err != nil {
		errCh <- fmt.Errorf("%s service failed: %w", svc.Name(), err)
	}
}

// RunServices 运行多个服务，自动处理信号和优雅退出。
func RunServices(services ...Service) error {
	if len(services) == 0 {
		return fmt.Errorf("no services to run")
	}

	ctx, stop := NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, len(services))
	for _, svc := range services {
		svc := svc // 避免闭包问题
		go startService(svc, ctx, errCh)
	}

	select {
	case <-ctx.Done():
		// 信号触发，所有服务会通过 ctx 优雅退出
		return nil
	case err := <-errCh:
		// 某个服务出错
		return err
	}
}

// RunWithYAML 从 YAML 配置读取参数并启动 gRPC 服务，自动处理信号。
func RunWithYAML(reader config.YAMLConfigReader, register RegisterFunc, opts ...RunOption) error {
	opt := OptionsFromYAMLReader(reader, DefaultOptions())
	svc := NewGRPCService("grpc", opt, register, opts...)
	return RunServices(svc)
}

// LoggingInterceptor 日志拦截器创建函数，通常传入 aqlog.LoggingGRPCInterceptor。
type LoggingInterceptor func(logger *aqlog.Logger) grpc.UnaryServerInterceptor

// createLoggingInterceptor 创建日志拦截器。
func createLoggingInterceptor(logger *aqlog.Logger, interceptor LoggingInterceptor, userIDExtractor aqlog.UserIDExtractor) grpc.UnaryServerInterceptor {
	grpcLogger := logger.Named("grpc")
	if userIDExtractor != nil {
		return aqlog.LoggingGRPCInterceptor(grpcLogger, userIDExtractor)
	}
	return interceptor(grpcLogger)
}

// WithLogger 自动配置日志拦截器。
// 如果提供了 userIDExtractor，会自动从 context 中提取并记录 userID。
func WithLogger(logger *aqlog.Logger, interceptor LoggingInterceptor, userIDExtractor ...aqlog.UserIDExtractor) RunOption {
	return func(cfg *runConfig) {
		if cfg.server != nil || logger == nil || interceptor == nil {
			return
		}

		var extractor aqlog.UserIDExtractor
		if len(userIDExtractor) > 0 {
			extractor = userIDExtractor[0]
		}

		unaryInterceptor := createLoggingInterceptor(logger, interceptor, extractor)
		if unaryInterceptor != nil {
			cfg.unaryInterceptors = append(cfg.unaryInterceptors, unaryInterceptor)
		}
	}
}

// WithAuth 自动配置认证拦截器。
func WithAuth(interceptor grpc.UnaryServerInterceptor) RunOption {
	return func(cfg *runConfig) {
		if cfg.server == nil && interceptor != nil {
			cfg.unaryInterceptors = append(cfg.unaryInterceptors, interceptor)
		}
	}
}
