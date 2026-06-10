package jwt

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	tokenExpiration = 24 * time.Hour
	secretKey       = "wechat-mp-framework-secret-key-change-in-production"
)

// TokenClaims JWT Claims
type TokenClaims struct {
	Username     string `json:"username"`
	TokenVersion int64  `json:"token_version,omitempty"` // SSO Token版本号
	jwt.RegisteredClaims
}

// GenerateTokenPair 生成 Token 对（AccessToken + ExpiresAt）
func GenerateTokenPair(username string) (string, int64) {
	return GenerateTokenPairWithVersion(username, 0)
}

// GenerateTokenPairWithVersion 生成带版本号的 Token 对
func GenerateTokenPairWithVersion(username string, version int64) (string, int64) {
	expiresAt := time.Now().Add(tokenExpiration).Unix()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, TokenClaims{
		Username:     username,
		TokenVersion: version,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Unix(expiresAt, 0)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	})

	tokenString, _ := token.SignedString([]byte(secretKey))
	return tokenString, expiresAt
}

// ValidateToken 验证并解析 Token
func ValidateToken(tokenString string) (*TokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &TokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return []byte(secretKey), nil
	})

	if err != nil {
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(*TokenClaims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	return claims, nil
}

// GetTokenVersionFromClaims 从Claims中获取Token版本号
func GetTokenVersionFromClaims(claims *TokenClaims) int64 {
	return claims.TokenVersion
}
