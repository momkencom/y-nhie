package httpserver

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/momkencom/y-nhie/internal/modules/health"
)

func TestRouterHealthRoutes(t *testing.T) {
	router := NewRouter(health.NewHandler())

	for _, path := range []string{"/healthz", "/readyz"} {
		t.Run(path, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, path, nil)
			router.ServeHTTP(recorder, request)

			if recorder.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
			}
			if recorder.Header().Get("X-Request-ID") == "" {
				t.Fatal("X-Request-ID header is missing")
			}
		})
	}
}

func TestRouterPreservesRequestID(t *testing.T) {
	router := NewRouter(health.NewHandler())
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	request.Header.Set("X-Request-ID", "request-from-gateway")

	router.ServeHTTP(recorder, request)

	if got := recorder.Header().Get("X-Request-ID"); got != "request-from-gateway" {
		t.Fatalf("X-Request-ID = %q", got)
	}
}
