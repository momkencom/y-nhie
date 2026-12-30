package registry

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type stubStore struct{}

func (stubStore) CreateOrganization(context.Context, Organization) (Organization, error) {
	return Organization{}, nil
}

func (stubStore) ListOrganizations(context.Context, int, int) ([]Organization, error) {
	return nil, nil
}

func (stubStore) CreateFacility(context.Context, string, Facility) (Facility, error) {
	return Facility{}, nil
}

func (stubStore) ListFacilities(context.Context, string, int, int) ([]Facility, error) {
	return nil, nil
}

func TestDecodeJSONRejectsUnknownFields(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/organizations", strings.NewReader(`{"name":"Clinic","type":"hospital","admin":true}`))
	rec := httptest.NewRecorder()
	var got Organization
	if err := decodeJSON(rec, req, &got); err == nil {
		t.Fatal("decodeJSON() error = nil, want unknown-field error")
	}
}

func TestDecodeJSONRejectsMultipleValues(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/organizations", strings.NewReader(`{"name":"Clinic","type":"hospital"} {}`))
	rec := httptest.NewRecorder()
	var got Organization
	if err := decodeJSON(rec, req, &got); err == nil {
		t.Fatal("decodeJSON() error = nil, want trailing-value error")
	}
}

func TestRegistryRequiresBearerToken(t *testing.T) {
	mux := http.NewServeMux()
	NewHandler(stubStore{}, "test-token").Register(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/organizations", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestRegistryRejectsRequestsWhenAuthenticationIsUnconfigured(t *testing.T) {
	mux := http.NewServeMux()
	NewHandler(stubStore{}, "").Register(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/organizations", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
}
