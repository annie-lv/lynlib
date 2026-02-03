// Package middleware 提供 gRPC 认证中间件，支持 JWT Token 验证
package middleware

import (
	"context"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// UserIDKey 上下文中的用户ID键
type userIDKey struct{}

const (
	// TokenMetadataKey Token 在 metadata 中的键名
	TokenMetadataKey = "authorization"
)

// 错误消息常量
const (
	errMsgMissingAuth    = "缺少认证信息"
	errMsgMissingToken   = "缺少 Token"
	errMsgInvalidToken   = "Token 无效或已过期"
	errMsgUserIDNotFound = "用户ID不存在于上下文中，请确保使用了认证拦截器"
)

// GRPCAuthConfig gRPC 认证拦截器配置
// 用于配置哪些方法需要认证、Token 的获取方式等
type GRPCAuthConfig struct {
	// PublicMethods 不需要认证的方法列表（全路径，如 "/userpb.UserService/Login"）
	PublicMethods map[string]bool
	// TokenKey metadata 中的 token 键名，默认为 "authorization"
	TokenKey string
	// SkipAuth 是否跳过认证（用于测试或开发环境）
	SkipAuth bool
}

// DefaultGRPCAuthConfig 返回默认配置
func DefaultGRPCAuthConfig() *GRPCAuthConfig {
	return &GRPCAuthConfig{
		PublicMethods: make(map[string]bool),
		TokenKey:      TokenMetadataKey,
		SkipAuth:      false,
	}
}

// NewGRPCAuthConfig 创建认证配置，支持直接传入公开方法列表
// 使用示例：
//
//	config := NewGRPCAuthConfig("/userpb.UserService/Login", "/userpb.UserService/Register")
func NewGRPCAuthConfig(publicMethods ...string) *GRPCAuthConfig {
	config := DefaultGRPCAuthConfig()
	if len(publicMethods) > 0 {
		config.AddPublicMethods(publicMethods...)
	}
	return config
}

// ensurePublicMethods 确保 PublicMethods 已初始化
func (c *GRPCAuthConfig) ensurePublicMethods() {
	if c.PublicMethods == nil {
		c.PublicMethods = make(map[string]bool)
	}
}

// AddPublicMethod 添加公开方法（不需要认证）
// 支持链式调用，例如：config.AddPublicMethod("/userpb.UserService/Login").AddPublicMethod("/userpb.UserService/Register")
func (c *GRPCAuthConfig) AddPublicMethod(fullMethod string) *GRPCAuthConfig {
	c.ensurePublicMethods()
	c.PublicMethods[fullMethod] = true
	return c
}

// AddPublicMethods 批量添加公开方法
// 支持链式调用
func (c *GRPCAuthConfig) AddPublicMethods(methods ...string) *GRPCAuthConfig {
	c.ensurePublicMethods()
	for _, method := range methods {
		c.PublicMethods[method] = true
	}
	return c
}

// SetSkipAuth 设置是否跳过认证
// 支持链式调用
func (c *GRPCAuthConfig) SetSkipAuth(skip bool) *GRPCAuthConfig {
	c.SkipAuth = skip
	return c
}

// SetTokenKey 设置 Token 键名
// 支持链式调用
func (c *GRPCAuthConfig) SetTokenKey(key string) *GRPCAuthConfig {
	c.TokenKey = key
	return c
}

// extractTokenFromMetadata 从 metadata 中提取 Token
// 支持 Bearer Token 格式（"Bearer <token>"）和直接 Token 格式
func extractTokenFromMetadata(md metadata.MD, tokenKey string) string {
	authHeaders := md.Get(tokenKey)
	if len(authHeaders) == 0 {
		return ""
	}

	authHeader := authHeaders[0]
	if strings.HasPrefix(authHeader, BearerPrefix) {
		return strings.TrimPrefix(authHeader, BearerPrefix)
	}
	return authHeader
}

// shouldSkipAuth 判断是否应该跳过认证
func (c *GRPCAuthConfig) shouldSkipAuth(fullMethod string) bool {
	if c.SkipAuth {
		return true
	}
	if c.PublicMethods != nil && c.PublicMethods[fullMethod] {
		return true
	}
	return false
}

// authenticate 执行认证流程
// 返回认证后的上下文和错误
func authenticate(ctx context.Context, md metadata.MD, tokenKey string) (context.Context, error) {
	token := extractTokenFromMetadata(md, tokenKey)
	if token == "" {
		return nil, status.Errorf(codes.Unauthenticated, errMsgMissingToken)
	}

	// 如果是开发的token, 跳过认证
	if token == TestToken {
		return ctx, nil
	}

	claims, err := ParseToken(token)
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, errMsgInvalidToken)
	}

	ctx = context.WithValue(ctx, userIDKey{}, claims.UserID)
	return ctx, nil
}

// normalizeConfig 规范化配置，确保所有字段都有合理的默认值
func normalizeConfig(config *GRPCAuthConfig) *GRPCAuthConfig {
	if config == nil {
		config = DefaultGRPCAuthConfig()
	}
	if config.TokenKey == "" {
		config.TokenKey = TokenMetadataKey
	}
	return config
}

// GRPCAuthInterceptor 创建 gRPC 认证拦截器（支持 JWT Token）
// 功能：
//   - 支持配置公开方法（不需要认证）
//   - 支持跳过认证（用于测试或开发环境）
//   - 自动从 metadata 中提取 Token（支持 Bearer 格式）
//   - 验证 Token 并将用户ID注入到上下文
//   - 返回统一的错误格式
//
// 使用示例：
//
//	// 方式1：使用配置对象（推荐用于复杂场景）
//	config := DefaultGRPCAuthConfig().
//		AddPublicMethod("/userpb.UserService/Login").
//		AddPublicMethod("/userpb.UserService/Register")
//	interceptor := GRPCAuthInterceptor(config)
//
//	// 方式2：使用便捷函数（推荐用于简单场景）
//	interceptor := NewGRPCAuthInterceptor("/userpb.UserService/Login", "/userpb.UserService/Register")
func GRPCAuthInterceptor(config *GRPCAuthConfig) grpc.UnaryServerInterceptor {
	config = normalizeConfig(config)

	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		// 检查是否需要跳过认证
		if config.shouldSkipAuth(info.FullMethod) {
			return handler(ctx, req)
		}

		// 从上下文获取 metadata
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Errorf(codes.Unauthenticated, errMsgMissingAuth)
		}

		// 执行认证
		authCtx, err := authenticate(ctx, md, config.TokenKey)
		if err != nil {
			return nil, err
		}

		return handler(authCtx, req)
	}
}

// NewGRPCAuthInterceptor 快速创建认证拦截器，支持直接传入公开方法列表
// 这是最便捷的使用方式，适用于大多数场景
//
// 使用示例：
//
//	// 简单场景：直接传入公开方法
//	interceptor := NewGRPCAuthInterceptor("/userpb.UserService/Login", "/userpb.UserService/Register")
//
//	// 在 aqgrpc 中使用（推荐方式）
//	opts := []aqgrpc.RunOption{
//		aqgrpc.WithAuth(NewGRPCAuthInterceptor("/userpb.UserService/Login")),
//	}
//
//	// 同时使用认证和日志拦截器（推荐顺序：先认证，后日志）
//	opts := []aqgrpc.RunOption{
//		aqgrpc.WithAuth(NewGRPCAuthInterceptor("/userpb.UserService/Login")),
//		aqgrpc.WithLogger(logger, aqlog.LoggingGRPCInterceptor, ExtractUserIDForLogging()),
//	}
//
//	// 或者使用 WithServerOptions（更底层的方式）
//	opts := []aqgrpc.RunOption{
//		aqgrpc.WithServerOptions(grpc.UnaryInterceptor(NewGRPCAuthInterceptor("/userpb.UserService/Login"))),
//	}
//
//	// 如果需要更复杂的配置，使用 GRPCAuthInterceptor 配合配置对象
func NewGRPCAuthInterceptor(publicMethods ...string) grpc.UnaryServerInterceptor {
	config := NewGRPCAuthConfig(publicMethods...)
	return GRPCAuthInterceptor(config)
}

// GetUserIDFromContext 从 gRPC 上下文获取用户ID
// 返回用户ID和是否存在的布尔值
// 使用示例：
//
//	userID, ok := GetUserIDFromContext(ctx)
//	if !ok {
//		// 处理用户ID不存在的情况
//	}
func GetUserIDFromContext(ctx context.Context) (string, bool) {
	userID, ok := ctx.Value(userIDKey{}).(string)
	return userID, ok
}

// MustGetUserIDFromContext 从 gRPC 上下文获取用户ID（如果不存在则 panic）
// 适用于确定用户ID一定存在的场景，如果不存在会触发 panic
// 使用示例：
//
//	userID := MustGetUserIDFromContext(ctx)
func MustGetUserIDFromContext(ctx context.Context) string {
	userID, ok := GetUserIDFromContext(ctx)
	if !ok {
		panic(errMsgUserIDNotFound)
	}
	return userID
}

// ExtractUserIDForLogging 用于日志拦截器的用户ID提取函数
// 返回一个函数，可以从 context 中提取 userID（如果存在）
// 使用示例：
//
//	// 在 aqgrpc 中使用
//	opts := []aqgrpc.RunOption{
//		aqgrpc.WithLogger(logger, aqlog.LoggingGRPCInterceptor, middleware.ExtractUserIDForLogging()),
//	}
func ExtractUserIDForLogging() func(context.Context) string {
	return func(ctx context.Context) string {
		userID, ok := GetUserIDFromContext(ctx)
		if !ok {
			return ""
		}
		return userID
	}
}
