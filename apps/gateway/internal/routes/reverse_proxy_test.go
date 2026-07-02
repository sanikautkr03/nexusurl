package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewReverseProxy_RewritesAuthPath(t *testing.T) {
	targetServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/register" {
			t.Fatalf("expected proxied path /register, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer targetServer.Close()

	proxy, err := newReverseProxy(targetServer.URL)
	if err != nil {
		t.Fatalf("unexpected error creating proxy: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/auth/register", nil)
	w := httptest.NewRecorder()
	proxy.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200 from proxy, got %d", w.Code)
	}
}
