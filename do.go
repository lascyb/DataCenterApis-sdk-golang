package apis

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Do 调用网关。path 以 / 开头，如 /jinghui/api/getOrderList。
//
// req 为 []byte、string 或 json.RawMessage 时原样作为 body，其他类型经 json.Marshal 编码。
// GET/HEAD 不发送 body。resp 不为 nil 时把响应 JSON 解码到 resp。
func (c *Client) Do(ctx context.Context, method, path string, req, resp any) error {
	body, err := marshalBody(req)
	if err != nil {
		return err
	}
	raw, err := c.DoRaw(ctx, method, path, body)
	if err != nil {
		return err
	}
	if resp != nil {
		if err := json.Unmarshal(raw, resp); err != nil {
			return fmt.Errorf("apis: decode response: %w", err)
		}
	}
	return nil
}

// DoRaw 以原始 body 调用网关，返回原始响应体。每次尝试都会重新签名。
func (c *Client) DoRaw(ctx context.Context, method, path string, body []byte) ([]byte, error) {
	method = strings.ToUpper(strings.TrimSpace(method))
	if method == "" {
		method = http.MethodPost
	}
	var lastErr error
	attempts := c.maxNetworkRetries + 1
	for i := 0; i < attempts; i++ {
		raw, status, err := c.doOnce(ctx, method, path, body)
		if err != nil {
			lastErr = err
			if ctx.Err() != nil {
				return nil, err
			}
			continue
		}
		if status < 200 || status >= 300 {
			return nil, &APIError{StatusCode: status, Body: raw}
		}
		return raw, nil
	}
	return nil, lastErr
}

func (c *Client) doOnce(ctx context.Context, method, path string, body []byte) ([]byte, int, error) {
	signPath, reqURL, err := c.resolvePath(path)
	if err != nil {
		return nil, 0, err
	}
	sendBody := body
	if method == http.MethodGet || method == http.MethodHead {
		sendBody = nil
	}

	nonce, err := newNonce()
	if err != nil {
		return nil, 0, err
	}
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	payload := SignPayload(timestamp, nonce, method, signPath, BodySHA256(sendBody))
	signature := ComputeSignature(c.secret, payload)

	var reader io.Reader
	if sendBody != nil {
		reader = bytes.NewReader(sendBody)
	}
	httpReq, err := http.NewRequestWithContext(ctx, method, reqURL, reader)
	if err != nil {
		return nil, 0, fmt.Errorf("apis: build request: %w", err)
	}
	if sendBody != nil {
		httpReq.Header.Set("Content-Type", "application/json")
		httpReq.GetBody = func() (io.ReadCloser, error) {
			return io.NopCloser(bytes.NewReader(sendBody)), nil
		}
	}
	httpReq.Header.Set(HeaderClientID, c.clientID)
	httpReq.Header.Set(HeaderTimestamp, timestamp)
	httpReq.Header.Set(HeaderNonce, nonce)
	httpReq.Header.Set(HeaderSignature, signature)
	httpReq.Header.Set("User-Agent", c.userAgent)
	if c.account != "" {
		httpReq.Header.Set(HeaderAccount, c.account)
	}

	httpResp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, 0, fmt.Errorf("apis: send request: %w", err)
	}
	defer httpResp.Body.Close()
	raw, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, 0, fmt.Errorf("apis: read response: %w", err)
	}
	return raw, httpResp.StatusCode, nil
}

func (c *Client) resolvePath(path string) (signPath, reqURL string, err error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", "", fmt.Errorf("apis: path is empty")
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	u, err := url.Parse(path)
	if err != nil {
		return "", "", fmt.Errorf("apis: path: %w", err)
	}
	signPath = u.Path
	if u.RawQuery != "" {
		signPath += "?" + u.RawQuery
	}
	return signPath, c.baseURL + path, nil
}

func marshalBody(req any) ([]byte, error) {
	switch v := req.(type) {
	case nil:
		return nil, nil
	case []byte:
		return v, nil
	case json.RawMessage:
		return v, nil
	case string:
		return []byte(v), nil
	}
	b, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("apis: encode request: %w", err)
	}
	return b, nil
}

func newNonce() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("apis: nonce: %w", err)
	}
	return hex.EncodeToString(b[:]), nil
}
