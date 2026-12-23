package apis

import "testing"

func TestSignPayloadAndSignature(t *testing.T) {
	body := []byte(`{"page_num":"1"}`)
	payload := SignPayload("1700000000", "abcd1234", "post", "/jinghui/api/getOrderList", BodySHA256(body))
	wantPayload := "1700000000\nabcd1234\nPOST\n/jinghui/api/getOrderList\n" + BodySHA256(body)
	if payload != wantPayload {
		t.Fatalf("payload %q", payload)
	}
	sig := ComputeSignature("secret", payload)
	if len(sig) != 64 {
		t.Fatalf("sig %s", sig)
	}
	if ComputeSignature("secret", payload) != sig {
		t.Fatal("signature not stable")
	}
}

func TestEmptyBodySHA256(t *testing.T) {
	if BodySHA256(nil) != BodySHA256([]byte{}) {
		t.Fatal("nil and empty body hash should match")
	}
}

func TestResolvePathWithQuery(t *testing.T) {
	c, err := NewClient("http://127.0.0.1:8080", "test", "secret")
	if err != nil {
		t.Fatal(err)
	}
	signPath, reqURL, err := c.resolvePath("/jinghui/api/getOrderList?x=1")
	if err != nil {
		t.Fatal(err)
	}
	if signPath != "/jinghui/api/getOrderList?x=1" {
		t.Fatalf("signPath %s", signPath)
	}
	if reqURL != "http://127.0.0.1:8080/jinghui/api/getOrderList?x=1" {
		t.Fatalf("reqURL %s", reqURL)
	}
}
