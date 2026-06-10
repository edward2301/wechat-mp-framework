package wechat_core

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"wechat-beego-framework/pkg/log"
)

// ============================================================
// 微信消息加解密
// ============================================================

const (
	aesKeyLength       = 32
	aesBlockSize       = 32
	aesIVLength        = 16
	randomStringLength = 16
)

// WechatCrypto 微信消息加解密
type WechatCrypto struct {
	token          string
	encodingAESKey string
	aesKey         []byte
	appID          string
}

// NewWechatCrypto 创建微信加解密实例
func NewWechatCrypto(token, encodingAESKey, appID string) (*WechatCrypto, error) {
	if encodingAESKey == "" {
		return nil, fmt.Errorf("encodingAESKey is empty")
	}

	aesKey, err := base64.StdEncoding.DecodeString(encodingAESKey + "=")
	if err != nil {
		return nil, fmt.Errorf("invalid EncodingAESKey: %w", err)
	}

	if len(aesKey) != aesKeyLength {
		return nil, fmt.Errorf("invalid AES key length: expected %d, got %d", aesKeyLength, len(aesKey))
	}

	return &WechatCrypto{
		token:          token,
		encodingAESKey: encodingAESKey,
		aesKey:         aesKey,
		appID:          appID,
	}, nil
}

// DecryptMessage 解密微信加密消息
func (wc *WechatCrypto) DecryptMessage(encryptedMsg, msgSignature, timestamp, nonce string) ([]byte, string, error) {
	if !wc.VerifyMsgSignature(msgSignature, timestamp, nonce, encryptedMsg) {
		return nil, "", fmt.Errorf("message signature verification failed")
	}

	ciphertext, err := base64.StdEncoding.DecodeString(encryptedMsg)
	if err != nil {
		return nil, "", fmt.Errorf("base64 decode failed: %w", err)
	}

	plaintext, err := wc.aesDecrypt(ciphertext)
	if err != nil {
		return nil, "", fmt.Errorf("aes decrypt failed: %w", err)
	}

	if len(plaintext) < randomStringLength+4 {
		return nil, "", fmt.Errorf("plaintext too short")
	}

	msgLen := binary.BigEndian.Uint32(plaintext[randomStringLength : randomStringLength+4])
	if int(randomStringLength+4+msgLen) > len(plaintext) {
		return nil, "", fmt.Errorf("invalid message length")
	}

	msgBytes := plaintext[randomStringLength+4 : randomStringLength+4+msgLen]
	appIDBytes := plaintext[randomStringLength+4+msgLen:]

	if string(appIDBytes) != wc.appID {
		return nil, "", fmt.Errorf("appID mismatch: expected %s, got %s", wc.appID, string(appIDBytes))
	}

	return msgBytes, string(appIDBytes), nil
}

// EncryptMessage 加密回复消息
// 返回: encrypted(密文), signature(签名), timestamp(时间戳), nonce(随机串), error
func (wc *WechatCrypto) EncryptMessage(replyMsg string) (string, string, string, string, error) {
	randomStr := generateCryptoRandomString(randomStringLength)
	msgBytes := []byte(replyMsg)

	buf := new(bytes.Buffer)
	buf.Write([]byte(randomStr))
	_ = binary.Write(buf, binary.BigEndian, uint32(len(msgBytes)))
	buf.Write(msgBytes)
	buf.Write([]byte(wc.appID))

	padded := pkcs7Pad(buf.Bytes(), aesBlockSize)

	ciphertext, err := wc.aesEncrypt(padded)
	if err != nil {
		return "", "", "", "", fmt.Errorf("aes encrypt failed: %w", err)
	}

	encrypted := base64.StdEncoding.EncodeToString(ciphertext)

	timestamp := fmt.Sprintf("%d", getCurrentTimestamp())
	nonce := generateCryptoRandomString(randomStringLength)
	signature := wc.GenerateMsgSignature(timestamp, nonce, encrypted)

	return encrypted, signature, timestamp, nonce, nil
}

// VerifyMsgSignature 验证消息签名
func (wc *WechatCrypto) VerifyMsgSignature(signature, timestamp, nonce, encrypt string) bool {
	calculated := wc.GenerateMsgSignature(timestamp, nonce, encrypt)
	return subtleConstantTimeStringCompare(signature, calculated)
}

// GenerateMsgSignature 生成消息签名
func (wc *WechatCrypto) GenerateMsgSignature(timestamp, nonce, encrypt string) string {
	parts := []string{wc.token, timestamp, nonce, encrypt}
	sort.Strings(parts)

	h := sha1.New()
	io.WriteString(h, strings.Join(parts, ""))
	return hex.EncodeToString(h.Sum(nil))
}

// aesDecrypt AES-256-CBC 解密
func (wc *WechatCrypto) aesDecrypt(ciphertext []byte) ([]byte, error) {
	block, err := aes.NewCipher(wc.aesKey)
	if err != nil {
		return nil, err
	}

	iv := wc.aesKey[:aesIVLength]

	if len(ciphertext)%aesIVLength != 0 {
		return nil, fmt.Errorf("ciphertext is not a multiple of the block size")
	}

	mode := cipher.NewCBCDecrypter(block, iv)
	plaintext := make([]byte, len(ciphertext))
	mode.CryptBlocks(plaintext, ciphertext)

	return pkcs7Unpad(plaintext, aesBlockSize), nil
}

// aesEncrypt AES-256-CBC 加密
func (wc *WechatCrypto) aesEncrypt(plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(wc.aesKey)
	if err != nil {
		return nil, err
	}

	iv := wc.aesKey[:aesIVLength]

	ciphertext := make([]byte, len(plaintext))
	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(ciphertext, plaintext)

	return ciphertext, nil
}

// pkcs7Pad PKCS#7 填充
func pkcs7Pad(data []byte, blockSize int) []byte {
	padding := blockSize - len(data)%blockSize
	padText := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(data, padText...)
}

// pkcs7Unpad 去除 PKCS#7 填充
func pkcs7Unpad(data []byte, blockSize int) []byte {
	if len(data) == 0 {
		return data
	}
	padding := int(data[len(data)-1])
	if padding < 1 || padding > blockSize {
		return data
	}
	for i := len(data) - padding; i < len(data); i++ {
		if int(data[i]) != padding {
			return data
		}
	}
	return data[:len(data)-padding]
}

// generateCryptoRandomString 生成加密安全的随机字符串
func generateCryptoRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	_, err := rand.Read(b)
	if err != nil {
		log.Error("Failed to generate random string: %v", err)
		for i := range b {
			b[i] = charset[i%len(charset)]
		}
		return string(b)
	}
	for i := range b {
		b[i] = charset[int(b[i])%len(charset)]
	}
	return string(b)
}

// getCurrentTimestamp 获取当前时间戳
func getCurrentTimestamp() int64 {
	return time.Now().Unix()
}

// subtleConstantTimeStringCompare 常量时间字符串比较
func subtleConstantTimeStringCompare(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	var result byte
	for i := 0; i < len(a); i++ {
		result |= a[i] ^ b[i]
	}
	return result == 0
}
