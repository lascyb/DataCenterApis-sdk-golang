// Package apis 是 data-center-apis 网关的 Go 调用方 SDK。
//
// 负责 HMAC 签名与 HTTP 调用；业务 path 与字段由调用方按网关文档自行组织。
package apis

import (
	"net/http"
	"strings"
	"time"
)

const (
	defaultUserAgent = "data-center-apis-sdk-golang"
	defaultTimeout   = 60 * time.Second

	HeaderClientID  = "X-Client-Id"
	HeaderTimestamp = "X-Timestamp"
	HeaderNonce     = "X-Nonce"
	HeaderSignature = "X-Signature"
	HeaderAccount   = "X-Account"
)

// Client 网关 HMAC 客户端，可并发使用。
type Client struct {
	baseURL           string
	clientID          string
	secret            string
	account           string
	httpClient        *http.Client
	userAgent         string
	maxNetworkRetries int
}

// NewClient 创建客户端。baseURL 如 http://127.0.0.1:8080。
func NewClient(baseURL, clientID, secret string, opts ...Option) (*Client, error) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" || clientID == "" || secret == "" {
		return nil, ErrMissingCredential
	}
	c := &Client{
		baseURL:           baseURL,
		clientID:          clientID,
		secret:            secret,
		httpClient:        &http.Client{Timeout: defaultTimeout},
		userAgent:         defaultUserAgent,
		maxNetworkRetries: 2,
	}
	for _, opt := range opts {
		opt(c)
	}
	if c.httpClient == nil {
		c.httpClient = &http.Client{Timeout: defaultTimeout}
	}
	return c, nil
}
