package apis

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// BodySHA256 返回 body 的 hex sha256。空 body 按空字节计算。
func BodySHA256(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

// SignPayload 与网关约定的签名字符串，段之间用换行连接，末尾不加换行。
func SignPayload(timestamp, nonce, method, path, bodySHA256Hex string) string {
	return strings.Join([]string{timestamp, nonce, strings.ToUpper(method), path, bodySHA256Hex}, "\n")
}

// ComputeSignature 计算 hex(HMAC-SHA256(secret, payload))。
func ComputeSignature(secret, payload string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}
