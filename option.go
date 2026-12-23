package apis

import (
	"net/http"
	"time"
)

// Option 配置 Client。
type Option func(*Client)

// WithAccount 设置 X-Account。空则不传该头，网关按 default。
func WithAccount(account string) Option {
	return func(c *Client) { c.account = account }
}

// WithHTTPClient 替换底层 http.Client。传 nil 时忽略。
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		if hc != nil {
			c.httpClient = hc
		}
	}
}

// WithTimeout 设置请求超时。会复制当前 http.Client，不修改调用方传入的实例。
func WithTimeout(d time.Duration) Option {
	return func(c *Client) {
		hc := *c.httpClient
		hc.Timeout = d
		c.httpClient = &hc
	}
}

// WithUserAgent 设置 User-Agent，默认 data-center-apis-sdk-golang。
func WithUserAgent(ua string) Option {
	return func(c *Client) { c.userAgent = ua }
}

// WithMaxNetworkRetries 设置网络错误最大重试次数，默认 2。401/403 不重试。
func WithMaxNetworkRetries(n int) Option {
	return func(c *Client) {
		if n >= 0 {
			c.maxNetworkRetries = n
		}
	}
}
