package middleware

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// JWT 错误定义
var (
	ErrMissingToken = errors.New("缺少 Token! 请检查请求头、Cookie或查询参数中是否包含Token。")
	ErrInvalidToken = errors.New("Token 无效或已过期! 请检查Token是否正确。")
)

var (
	// JWTSecret JWT 密钥（应该从配置文件读取，这里使用默认值）
	JWTSecret = []byte("secret-key-change-in-production")
	// TokenExpireDuration Token 过期时间
	TokenExpireDuration = 24 * time.Hour
)

// Claims JWT 载荷
type Claims struct {
	UserID string `json:"user_id"` // 用户业务ID
	jwt.RegisteredClaims
}

// GenerateToken 生成 JWT Token
func GenerateToken(userID string) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(TokenExpireDuration)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(JWTSecret)
}

// ParseToken 解析并验证 JWT Token
// 验证内容包括：
// 1. Token格式是否正确
// 2. 签名方法是否为HS256
// 3. 签名是否有效（使用JWTSecret验证）
// 4. Token是否过期（ExpiresAt）
// 5. Token是否在有效期内（NotBefore）
// 返回Claims表示Token有效，返回error表示Token无效
func ParseToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (any, error) {
		// 验证签名方法必须是HS256
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("无效的签名方法")
		}
		return JWTSecret, nil
	})

	if err != nil {
		// jwt/v5 的错误处理：直接返回错误信息
		// err可能包含：token is expired, signature is invalid, token is malformed 等
		return nil, err
	}

	// 验证Token是否有效且Claims类型正确
	// token.Valid 会自动检查过期时间、生效时间等
	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("无效的 Token")
}

// ValidateToken 验证Token是否有效（返回bool，不返回详细错误）
func ValidateToken(tokenString string) bool {
	_, err := ParseToken(tokenString)
	return err == nil
}

// SetJWTSecret 设置 JWT 密钥（从配置文件调用）
func SetJWTSecret(secret string) {
	JWTSecret = []byte(secret)
}
