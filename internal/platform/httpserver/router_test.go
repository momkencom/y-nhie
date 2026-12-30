package httpserver

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/momkencom/y-nhie/internal/modules/health"
	"github.com/momkencom/y-nhie/internal/modules/registry"
)

type readyChecker struct{}

func (readyChecker) Check(context.Context) error {
	return nil
}

type registryStub struct{}

func (registryStub) CreateOrganization(context.Context, registry.Organization) (registry.Organization, error) {
	return registry.Organization{}, nil
}

func (registryStub) ListOrganizations(context.Context, int, int) ([]registry.Organization, error) {
	return nil, nil
}

func (registryStub) GetOrganization(_ context.Context, id string) (registry.Organization, error) {
	return registry.Organization{ID: id}, nil
}

func (registryStub) CreateFacility(context.Context, string, registry.Facility) (registry.Facility, error) {
	return registry.Facility{}, nil
}

func (registryStub) ListFacilities(context.Context, string, int, int) ([]registry.Facility, error) {
	return nil, nil
}

func newTestRouter() http.Handler {
	return NewRouter(health.NewHandler(readyChecker{}), registry.NewHandler(registryStub{}, "test-token"))
}

func TestRouterHealthRoutes(t *testing.T) {
	router := newTestRouter()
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
	router := newTestRouter()
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	request.Header.Set("X-Request-ID", "request-from-gateway")
	router.ServeHTTP(recorder, request)
	if got := recorder.Header().Get("X-Request-ID"); got != "request-from-gateway" {
		t.Fatalf("X-Request-ID = %q", got)
	}
}
