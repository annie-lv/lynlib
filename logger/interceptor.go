package aqlog

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// RequestContext 请求上下文，用于日志记录。
type RequestContext struct {
	Protocol   string      // 协议类型：grpc, websocket
	Method     string      // 方法名或路径
	RemoteAddr string      // 远程地址
	StartTime  time.Time   // 开始时间
	Fields     []zap.Field // 额外字段
}

// logRequestStart 记录请求开始。
func logRequestStart(logger *Logger, ctx *RequestContext) {
	fields := []zap.Field{
		zap.String("protocol", ctx.Protocol),
		zap.String("method", ctx.Method),
		zap.Duration("start_time", time.Since(ctx.StartTime)),
	}
	if ctx.RemoteAddr != "" {
		fields = append(fields, zap.String("remote", ctx.RemoteAddr))
	}
	fields = append(fields, ctx.Fields...)
	logger.Info(fmt.Sprintf("%s request received", ctx.Protocol), fields...)
}

// logRequestSuccess 记录请求成功。
func logRequestSuccess(logger *Logger, ctx *RequestContext) {
	duration := time.Since(ctx.StartTime)
	fields := []zap.Field{
		zap.String("protocol", ctx.Protocol),
		zap.String("method", ctx.Method),
		zap.Duration("duration", duration),
	}
	if ctx.RemoteAddr != "" {
		fields = append(fields, zap.String("remote", ctx.RemoteAddr))
	}
	fields = append(fields, ctx.Fields...)
	logger.Info(fmt.Sprintf("%s request completed successfully", ctx.Protocol), fields...)
}

// logRequestError 记录请求错误。
func logRequestError(logger *Logger, ctx *RequestContext, err error) {
	duration := time.Since(ctx.StartTime)
	fields := []zap.Field{
		zap.String("protocol", ctx.Protocol),
		zap.String("method", ctx.Method),
		zap.Duration("duration", duration),
		zap.Error(err),
	}
	if ctx.RemoteAddr != "" {
		fields = append(fields, zap.String("remote", ctx.RemoteAddr))
	}
	fields = append(fields, ctx.Fields...)
	logger.Error(fmt.Sprintf("%s request failed", ctx.Protocol), fields...)
}

// logRequestPanic 记录请求 panic。
func logRequestPanic(logger *Logger, ctx *RequestContext, panicValue any) {
	duration := time.Since(ctx.StartTime)
	fields := []zap.Field{
		zap.String("protocol", ctx.Protocol),
		zap.String("method", ctx.Method),
		zap.Duration("duration", duration),
		zap.Any("panic", panicValue),
	}
	if ctx.RemoteAddr != "" {
		fields = append(fields, zap.String("remote", ctx.RemoteAddr))
	}
	fields = append(fields, ctx.Fields...)
	logger.Error(fmt.Sprintf("%s request panic", ctx.Protocol), fields...)
}

// UserIDExtractor 从 context 中提取用户ID的函数类型（可选）
// 如果返回空字符串，表示未找到用户ID
type UserIDExtractor func(ctx context.Context) string

// grpcInterceptor gRPC 拦截器结构，用于存储 logger。
type grpcInterceptor struct {
	logger          *Logger
	userIDExtractor UserIDExtractor
}

// intercept 实现 grpc.UnaryServerInterceptor 接口。
func (gi *grpcInterceptor) intercept(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	reqCtx := &RequestContext{
		Protocol:  "gRPC",
		Method:    info.FullMethod,
		StartTime: time.Now(),
	}

	// 尝试从 context 中提取 userID（如果存在）
	if gi.userIDExtractor != nil {
		if userID := gi.userIDExtractor(ctx); userID != "" {
			reqCtx.Fields = append(reqCtx.Fields, zap.String("user_id", userID))
		}
	}

	logRequestStart(gi.logger, reqCtx)

	var resp any
	var err error

	// 捕获 panic
	defer func() {
		if r := recover(); r != nil {
			// 在 panic 时，尝试从 context 中获取 userID
			if gi.userIDExtractor != nil {
				if userID := gi.userIDExtractor(ctx); userID != "" {
					// 检查是否已经设置了 userID
					hasUserID := false
					for _, field := range reqCtx.Fields {
						if field.Key == "user_id" {
							hasUserID = true
							break
						}
					}
					if !hasUserID {
						reqCtx.Fields = append(reqCtx.Fields, zap.String("user_id", userID))
					}
				}
			}
			logRequestPanic(gi.logger, reqCtx, r)
			err = status.Error(codes.Internal, fmt.Sprintf("internal server error: %v", r))
		}
	}()

	// 执行处理函数
	// 注意：如果认证拦截器在内层，它会在 handler 调用前修改 context
	// 但由于 gRPC 拦截器链的特性，外层拦截器（日志）接收到的 ctx 可能不包含内层修改
	// 因此我们在 handler 执行后再次尝试获取 userID（如果认证拦截器在外层，此时 ctx 已包含 userID）
	resp, err = handler(ctx, req)

	// 在记录结果前，再次尝试从 context 中获取 userID
	// 这样可以处理认证拦截器在外层的情况
	if gi.userIDExtractor != nil {
		if userID := gi.userIDExtractor(ctx); userID != "" {
			// 检查是否已经设置了 userID，避免重复
			hasUserID := false
			for _, field := range reqCtx.Fields {
				if field.Key == "user_id" {
					hasUserID = true
					break
				}
			}
			if !hasUserID {
				reqCtx.Fields = append(reqCtx.Fields, zap.String("user_id", userID))
			}
		}
	}

	// 记录结果
	if err != nil {
		logGRPCRequestError(gi.logger, reqCtx, err)
	} else {
		logRequestSuccess(gi.logger, reqCtx)
	}

	return resp, err
}

// LoggingGRPCInterceptor 包装 gRPC unary handler 并添加日志。
// 如果提供了 userIDExtractor，会自动从 context 中提取并记录 userID。
func LoggingGRPCInterceptor(logger *Logger, userIDExtractor ...UserIDExtractor) grpc.UnaryServerInterceptor {
	gi := &grpcInterceptor{logger: logger}
	if len(userIDExtractor) > 0 && userIDExtractor[0] != nil {
		gi.userIDExtractor = userIDExtractor[0]
	}
	return gi.intercept
}

// logGRPCRequestError 记录 gRPC 请求错误（包含 gRPC 特定的错误处理）。
func logGRPCRequestError(logger *Logger, ctx *RequestContext, err error) {
	duration := time.Since(ctx.StartTime)
	baseFields := []zap.Field{
		zap.String("protocol", ctx.Protocol),
		zap.String("method", ctx.Method),
		zap.Duration("duration", duration),
	}

	// 尝试从 gRPC status 中提取错误信息
	st, ok := status.FromError(err)
	if !ok {
		// 非 gRPC 标准错误
		logger.Error("gRPC request failed", append(baseFields, zap.Error(err))...)
		return
	}

	// gRPC 标准错误
	code := st.Code()
	errorFields := append(baseFields,
		zap.String("code", code.String()),
		zap.String("message", st.Message()),
		zap.Error(err),
	)

	// 根据错误类型选择日志级别
	if isClientError(code) {
		logger.Warn("gRPC request completed with client error", errorFields...)
	} else {
		logger.Error("gRPC request failed", errorFields...)
	}
}

// isClientError 判断是否为客户端错误（4xx 类型错误）。
func isClientError(code codes.Code) bool {
	return code == codes.InvalidArgument ||
		code == codes.NotFound ||
		code == codes.AlreadyExists ||
		code == codes.Unauthenticated ||
		code == codes.PermissionDenied
}

// WebSocketConnection 用于日志记录的 WebSocket 连接接口（避免循环依赖）。
type WebSocketConnection interface {
	RemoteAddr() string
}

// WebSocketHandler WebSocket 消息处理函数类型。
type WebSocketHandler func(conn WebSocketConnection, message []byte)

// websocketInterceptor WebSocket 拦截器结构，用于存储 logger。
type websocketInterceptor struct {
	logger *Logger
}

// intercept 实现 WebSocket 拦截逻辑。
func (wi *websocketInterceptor) intercept(conn WebSocketConnection, message []byte, handler WebSocketHandler) {
	reqCtx := &RequestContext{
		Protocol:   "WebSocket",
		Method:     "message",
		RemoteAddr: conn.RemoteAddr(),
		StartTime:  time.Now(),
		Fields: []zap.Field{
			zap.ByteString("message", message),
			zap.Int("size", len(message)),
		},
	}

	logRequestStart(wi.logger, reqCtx)

	// 执行处理函数
	handler(conn, message)

	// 记录成功
	logRequestSuccess(wi.logger, reqCtx)
}

// LoggingWebSocketInterceptor WebSocket 日志拦截器。
// 返回一个包装函数，自动记录消息收发和处理时间。
func LoggingWebSocketInterceptor(logger *Logger) func(conn WebSocketConnection, message []byte, handler WebSocketHandler) {
	wi := &websocketInterceptor{logger: logger}
	return wi.intercept
}
