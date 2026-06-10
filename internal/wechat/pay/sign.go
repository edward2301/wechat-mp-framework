// Package pay 微信支付服务
package pay

import (
	"sort"
	"strings"

	"wechat-beego-framework/pkg/crypto"
)

// SignType 签名类型
const (
	SignTypeMD5        = "MD5"
	SignTypeHMACSHA256 = "HMAC-SHA256"
)

// BuildPaySignString 构建待签名字符串（按 key 字典序排列）
func BuildPaySignString(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		if k == "sign" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var buf strings.Builder
	for i, k := range keys {
		v := params[k]
		if v == "" {
			continue
		}
		if i > 0 {
			buf.WriteByte('&')
		}
		buf.WriteString(k)
		buf.WriteByte('=')
		buf.WriteString(v)
	}
	return buf.String()
}

// PaySign 计算微信支付签名
// signType: MD5 或 HMAC-SHA256
func PaySign(params map[string]string, apiKey, signType string) string {
	str := BuildPaySignString(params) + "&key=" + apiKey

	switch signType {
	case SignTypeHMACSHA256:
		return strings.ToUpper(crypto.HMACSHA256(str, apiKey))
	default:
		return strings.ToUpper(crypto.MD5(str))
	}
}

// VerifySign 验证微信支付签名
func VerifySign(params map[string]string, apiKey, sign, signType string) bool {
	if params == nil || apiKey == "" || sign == "" {
		return false
	}
	expected := PaySign(params, apiKey, signType)
	return expected == sign
}
