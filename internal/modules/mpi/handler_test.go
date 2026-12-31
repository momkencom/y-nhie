package mpi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type stubStore struct {
	createCalls int
}

func (s *stubStore) CreatePatient(_ context.Context, in CreatePatientInput) (Patient, error) {
	s.createCalls++
	return Patient{ID: "8d6f2c5e-7f2d-4d18-8a6a-90f2e2e1c311", Status: "active", GivenName: in.GivenName, FamilyName: in.FamilyName}, nil
}

func (s *stubStore) GetPatient(context.Context, string) (Patient, error) {
	return Patient{}, ErrNotFound
}

func (s *stubStore) AddIdentifier(context.Context, string, AddIdentifierInput) (Identifier, error) {
	return Identifier{}, ErrNotFound
}

func (s *stubStore) ResolveIdentifier(context.Context, string, string) (Patient, error) {
	return Patient{}, ErrNotFound
}

func TestCreatePatientRequiresMPIAuthentication(t *testing.T) {
	store := &stubStore{}
	h := NewHandler(store, "secret")
	mux := http.NewServeMux()
	h.Register(mux)
	req := httptest.NewRequest(http.MethodPost, "/mpi/patients", strings.NewReader(`{"givenName":"Amina","familyName":"Saleh"}`))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d want=%d", rec.Code, http.StatusUnauthorized)
	}
	if store.createCalls != 0 {
		t.Fatal("unauthenticated request reached repository")
	}
}

func TestCreatePatientWithToken(t *testing.T) {
	store := &stubStore{}
	h := NewHandler(store, "secret")
	mux := http.NewServeMux()
	h.Register(mux)
	req := httptest.NewRequest(http.MethodPost, "/mpi/patients", strings.NewReader(`{"givenName":"Amina","familyName":"Saleh"}`))
	req.Header.Set("Authorization", "Bearer secret")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if store.createCalls != 1 {
		t.Fatalf("repository calls=%d want=1", store.createCalls)
	}
}

func TestMPIHandlerDisabledWithoutToken(t *testing.T) {
	h := NewHandler(&stubStore{}, "")
	mux := http.NewServeMux()
	h.Register(mux)
	req := httptest.NewRequest(http.MethodGet, "/mpi/identifiers/resolve?system=urn:test&value=123", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status=%d want=%d", rec.Code, http.StatusServiceUnavailable)
	}
}
