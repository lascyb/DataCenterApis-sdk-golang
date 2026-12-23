package apis

import (
	"errors"
	"fmt"
)

var (
	// ErrMissingCredential baseURL、clientId 或 secret 为空。
	ErrMissingCredential = errors.New("apis: baseURL, clientId and secret are required")
)

// APIError 网关返回非 2xx 状态码。
type APIError struct {
	StatusCode int
	Body       []byte
}

func (e *APIError) Error() string {
	return fmt.Sprintf("apis: http status %d: %s", e.StatusCode, e.Body)
}
