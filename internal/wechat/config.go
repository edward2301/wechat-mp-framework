// Package wechat 微信配置管理
package wechat

import (
	"crypto/rand"
	"crypto/sha1"
	"fmt"
	"sort"
	"strings"
	"sync"

	"wechat-beego-framework/pkg/utils"
)

type Config struct {
	AppID          string
	AppSecret      string
	Token          string
	AESKey         string
	EncodingAESKey string
	AccountType    AccountType
}

var (
	defaultConfig *Config
	configOnce    sync.Once
)

// loadConfigFromFile 从配置文件加载微信配置
func loadConfigFromFile() *Config {
	return &Config{
		AppID:          utils.GetConfig("wechat_appid"),
		AppSecret:      utils.GetConfig("wechat_secret"),
		Token:          utils.GetConfig("wechat_token"),
		EncodingAESKey: utils.GetConfig("wechat_encodingaeskey"),
		AESKey:         utils.GetConfig("wechat_encodingaeskey"),
	}
}

func GetConfig() *Config {
	configOnce.Do(func() {
		defaultConfig = loadConfigFromFile()
	})
	return defaultConfig
}

func InitConfig(cfg Config) {
	configOnce.Do(func() {
		defaultConfig = &cfg
	})
}

func InitFromConfig() {
	// 从配置文件加载微信配置
	configOnce.Do(func() {
		defaultConfig = loadConfigFromFile()
	})
}

// URL 签名验证
func ValidateURL(signature, timestamp, nonce string) bool {
	config := GetConfig()
	token := config.Token

	arr := []string{token, timestamp, nonce}
	sort.Strings(arr)
	str := strings.Join(arr, "")

	hash := sha1.Sum([]byte(str))
	s := fmt.Sprintf("%x", hash)

	return s == signature
}

// 生成安全随机字符串
func GenerateNonce(length int) (string, error) {
	const chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	for i, b := range bytes {
		bytes[i] = chars[int(b)%len(chars)]
	}
	return string(bytes), nil
}
