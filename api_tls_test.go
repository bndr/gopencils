package gopencils

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDefaultClientVerifiesTLS(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("request should fail certificate verification")
	}))
	defer server.Close()

	_, err := Api(server.URL).Res("resource").Get()
	if err == nil {
		t.Fatal("expected TLS certificate verification error, got nil")
	}
}

func TestCustomTLSClientStillWorks(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	var response struct {
		OK bool `json:"ok"`
	}
	_, err := Api(server.URL, server.Client()).Res("resource", &response).Get()
	if err != nil {
		t.Fatalf("custom trusted client returned error: %v", err)
	}
	if !response.OK {
		t.Fatal("unexpected response")
	}
}
