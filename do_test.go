package apis

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestDoRawSignsAndChangesNonce(t *testing.T) {
	var hits atomic.Int32
	var lastNonce string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		body, _ := io.ReadAll(r.Body)
		ts := r.Header.Get(HeaderTimestamp)
		nonce := r.Header.Get(HeaderNonce)
		if nonce == "" || nonce == lastNonce {
			t.Errorf("nonce %q last %q", nonce, lastNonce)
		}
		lastNonce = nonce
		signPath := r.URL.Path
		if r.URL.RawQuery != "" {
			signPath += "?" + r.URL.RawQuery
		}
		payload := SignPayload(ts, nonce, r.Method, signPath, BodySHA256(body))
		want := ComputeSignature("secret", payload)
		if r.Header.Get(HeaderSignature) != want {
			t.Errorf("signature mismatch")
		}
		if r.Header.Get(HeaderClientID) != "test" {
			t.Errorf("client id")
		}
		if r.Header.Get(HeaderAccount) != "default" {
			t.Errorf("account %q", r.Header.Get(HeaderAccount))
		}
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	c, err := NewClient(srv.URL, "test", "secret", WithAccount("default"), WithMaxNetworkRetries(0))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.DoRaw(context.Background(), http.MethodPost, "/jinghui/api/health", []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	if _, err := c.DoRaw(context.Background(), http.MethodPost, "/jinghui/api/health", []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	if hits.Load() != 2 {
		t.Fatalf("hits %d", hits.Load())
	}
}

func TestDoRawUnauthorizedNoRetry(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
	}))
	defer srv.Close()

	c, err := NewClient(srv.URL, "test", "secret", WithMaxNetworkRetries(3))
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.DoRaw(context.Background(), http.MethodPost, "/jinghui/api/health", []byte(`{}`))
	apiErr, ok := err.(*APIError)
	if !ok || apiErr.StatusCode != http.StatusUnauthorized {
		t.Fatalf("err %v", err)
	}
	if hits.Load() != 1 {
		t.Fatalf("hits %d", hits.Load())
	}
}

func TestNewClientMissingCredential(t *testing.T) {
	if _, err := NewClient("", "id", "s"); err != ErrMissingCredential {
		t.Fatalf("got %v", err)
	}
}
