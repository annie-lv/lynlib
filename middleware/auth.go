package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	// HTTPTokenHeaderKey Token 在 HTTP Header 中的键名
	HTTPTokenHeaderKey = "Authorization"
	// HTTPTokenCookieKey Token 在 Cookie 中的键名
	HTTPTokenCookieKey = "token"
	// HTTPTokenQueryKey Token 在查询参数中的键名
	HTTPTokenQueryKey = "token"
	// BearerPrefix Bearer Token 前缀
	BearerPrefix = "Bearer "

	TestToken = "aqrose-token"
)

// HTTPAuthConfig HTTP 认证中间件配置
type HTTPAuthConfig struct {
	// PublicPaths 不需要认证的路径列表（支持前缀匹配）
	PublicPaths map[string]bool
	// TokenHeaderKey Header 中的 token 键名，默认为 "Authorization"
	TokenHeaderKey string
	// TokenCookieKey Cookie 中的 token 键名，默认为 "token"
	TokenCookieKey string
	// TokenQueryKey 查询参数中的 token 键名，默认为 "token"
	TokenQueryKey string
	// SkipAuth 是否跳过认证（用于测试或开发环境）
	SkipAuth bool
}

// DefaultHTTPAuthConfig 返回默认配置
func DefaultHTTPAuthConfig() *HTTPAuthConfig {
	return &HTTPAuthConfig{
		PublicPaths:    make(map[string]bool),
		TokenHeaderKey: HTTPTokenHeaderKey,
		TokenCookieKey: HTTPTokenCookieKey,
		TokenQueryKey:  HTTPTokenQueryKey,
		SkipAuth:       false,
	}
}

// NewHTTPAuthConfig 创建 HTTP 认证配置，支持直接传入公开路径列表
func NewHTTPAuthConfig(publicPaths ...string) *HTTPAuthConfig {
	config := DefaultHTTPAuthConfig()
	if len(publicPaths) > 0 {
		config.AddPublicPaths(publicPaths...)
	}
	return config
}

// ensurePublicPaths 确保 PublicPaths 已初始化
func (c *HTTPAuthConfig) ensurePublicPaths() {
	if c.PublicPaths == nil {
		c.PublicPaths = make(map[string]bool)
	}
}

// AddPublicPath 添加公开路径（不需要认证）
func (c *HTTPAuthConfig) AddPublicPath(path string) *HTTPAuthConfig {
	c.ensurePublicPaths()
	c.PublicPaths[path] = true
	return c
}

// AddPublicPaths 批量添加公开路径
func (c *HTTPAuthConfig) AddPublicPaths(paths ...string) *HTTPAuthConfig {
	c.ensurePublicPaths()
	for _, path := range paths {
		c.PublicPaths[path] = true
	}
	return c
}

// SetSkipAuth 设置是否跳过认证
func (c *HTTPAuthConfig) SetSkipAuth(skip bool) *HTTPAuthConfig {
	c.SkipAuth = skip
	return c
}

// TokenExtractor Token 提取器接口，用于从请求中提取 Token
type TokenExtractor interface {
	GetHeader(key string) string
	GetCookie(name string) (string, error)
	GetQuery(key string) string
}

// ginTokenExtractor Gin 框架的 Token 提取器实现
type ginTokenExtractor struct {
	ctx *gin.Context
}

func (e *ginTokenExtractor) GetHeader(key string) string {
	return e.ctx.GetHeader(key)
}

func (e *ginTokenExtractor) GetCookie(name string) (string, error) {
	return e.ctx.Cookie(name)
}

func (e *ginTokenExtractor) GetQuery(key string) string {
	return e.ctx.Query(key)
}

// extractToken 从请求中提取 Token（解耦 Gin 框架）
// 优先级：Header > Cookie > Query
func extractToken(extractor TokenExtractor, config *HTTPAuthConfig) string {
	// 1. 从 Header 获取（Bearer Token）
	authHeader := extractor.GetHeader(config.TokenHeaderKey)
	if authHeader != "" && strings.HasPrefix(authHeader, BearerPrefix) {
		return strings.TrimPrefix(authHeader, BearerPrefix)
	}

	// 2. 从 Cookie 获取
	if config.TokenCookieKey != "" {
		cookie, err := extractor.GetCookie(config.TokenCookieKey)
		if err == nil && cookie != "" {
			return cookie
		}
	}

	// 3. 从查询参数获取（可选，通常不推荐）
	if config.TokenQueryKey != "" {
		token := extractor.GetQuery(config.TokenQueryKey)
		if token != "" {
			return token
		}
	}

	return ""
}

// isPublicPath 判断路径是否为公开路径（不需要认证）
func (c *HTTPAuthConfig) isPublicPath(path string) bool {
	if c.PublicPaths == nil {
		return false
	}
	// 精确匹配
	if c.PublicPaths[path] {
		return true
	}
	// 前缀匹配
	for publicPath := range c.PublicPaths {
		if strings.HasPrefix(path, publicPath) {
			return true
		}
	}
	return false
}

// shouldSkipAuth 判断是否应该跳过认证
func (c *HTTPAuthConfig) shouldSkipAuth(path string) bool {
	if c.SkipAuth {
		return true
	}
	return c.isPublicPath(path)
}

// normalizeHTTPAuthConfig 规范化配置
func normalizeHTTPAuthConfig(config *HTTPAuthConfig) *HTTPAuthConfig {
	if config == nil {
		config = DefaultHTTPAuthConfig()
	}
	if config.TokenHeaderKey == "" {
		config.TokenHeaderKey = HTTPTokenHeaderKey
	}
	if config.TokenCookieKey == "" {
		config.TokenCookieKey = HTTPTokenCookieKey
	}
	if config.TokenQueryKey == "" {
		config.TokenQueryKey = HTTPTokenQueryKey
	}
	return config
}

// sendUnauthorizedResponse 发送未授权响应
func sendUnauthorizedResponse(c *gin.Context, message string) {
	c.JSON(http.StatusUnauthorized, gin.H{
		"code":    401,
		"message": message,
	})
	c.Abort()
}

// authenticateRequest 执行认证流程
// 返回 Claims、token 和错误信息
func authenticateRequest(c *gin.Context, config *HTTPAuthConfig) (*Claims, string, error) {
	extractor := &ginTokenExtractor{ctx: c}
	token := extractToken(extractor, config)
	if token == "" {
		return nil, "", ErrMissingToken
	}

	// 如果是开发的token, 跳过认证
	if token == TestToken {
		return nil, token, nil
	}

	claims, err := ParseToken(token)
	if err != nil {
		return nil, "", ErrInvalidToken
	}

	return claims, token, nil
}

// setUserContext 将用户信息存储到上下文
func setUserContext(c *gin.Context, claims *Claims, token string) {
	c.Set("user_id", claims.UserID)
	c.Set("token", token)
}

// HTTPAuthMiddleware 创建 HTTP 认证中间件（支持 JWT Token）
func HTTPAuthMiddleware(config *HTTPAuthConfig) gin.HandlerFunc {
	config = normalizeHTTPAuthConfig(config)

	return func(c *gin.Context) {
		path := c.Request.URL.Path

		// 检查是否需要跳过认证
		if config.shouldSkipAuth(path) {
			c.Next()
			return
		}

		// 执行认证
		claims, token, err := authenticateRequest(c, config)
		if err != nil {
			message := errMsgMissingToken
			if err == ErrInvalidToken {
				message = errMsgInvalidToken
			}
			sendUnauthorizedResponse(c, message)
			return
		}

		// 将用户信息存储到上下文
		setUserContext(c, claims, token)

		c.Next()
	}
}

// GetUserID 从上下文获取用户ID（在认证中间件之后使用）
func GetUserID(c *gin.Context) string {
	userID, exists := c.Get("user_id")
	if !exists {
		return ""
	}
	return userID.(string)
}
