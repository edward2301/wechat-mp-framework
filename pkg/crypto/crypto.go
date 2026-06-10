// Package crypto 提供加密工具
package crypto

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"time"
)

// MD5 计算 MD5 哈希
func MD5(data string) string {
	h := md5.Sum([]byte(data))
	return hex.EncodeToString(h[:])
}

// SHA256 计算 SHA256 哈希
func SHA256(data string) string {
	h := sha256.Sum256([]byte(data))
	return hex.EncodeToString(h[:])
}

// HMACSHA256 计算 HMAC-SHA256
func HMACSHA256(data, key string) string {
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(data))
	return hex.EncodeToString(mac.Sum(nil))
}

// SaltHash 密码加盐哈希
func SaltHash(password, salt string) string {
	return MD5(password + salt)
}

// ConstantTimeCompare 常量时间字符串比较
func ConstantTimeCompare(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

// GenerateRandomString 生成安全随机字符串
func GenerateRandomString(n int) (string, error) {
	bytes := make([]byte, n)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(bytes)[:n], nil
}

// GenerateToken 生成认证 Token
func GenerateToken(userID string, secret string) string {
	data := fmt.Sprintf("%s:%s:%d", userID, secret, time.Now().Unix())
	return MD5(data)
}
