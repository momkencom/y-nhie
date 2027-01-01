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

func (s *stubStore) ListPatientIdentifiers(context.Context, string) ([]Identifier, error) {
	return nil, nil
}

func (s *stubStore) RetireIdentifier(context.Context, string, string) (Identifier, error) {
	return Identifier{}, ErrNotFound
}

func (s *stubStore) ResolveIdentifier(context.Context, string, string) (Patient, error) {
	return Patient{}, ErrNotFound
}

func newTestHandler(store *stubStore) *http.ServeMux {
	h := NewHandler(store, "secret")
	mux := http.NewServeMux()
	h.Register(mux)
	return mux
}

func TestCreatePatientRequiresMPIAuthentication(t *testing.T) {
	store := &stubStore{}
	mux := newTestHandler(store)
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
	mux := newTestHandler(store)
	req := httptest.NewRequest(http.MethodPost, "/mpi/patients", strings.NewReader(`{"givenName":"Amina","familyName":"Saleh","birthDate":"1992-04-17"}`))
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

func TestCreatePatientRejectsTimestampBirthDate(t *testing.T) {
	store := &stubStore{}
	mux := newTestHandler(store)
	req := httptest.NewRequest(http.MethodPost, "/mpi/patients", strings.NewReader(`{"givenName":"Amina","familyName":"Saleh","birthDate":"1992-04-17T00:00:00Z"}`))
	req.Header.Set("Authorization", "Bearer secret")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status=%d want=%d body=%s", rec.Code, http.StatusUnprocessableEntity, rec.Body.String())
	}
	if store.createCalls != 0 {
		t.Fatal("invalid date reached repository")
	}
}

func TestCreatePatientRejectsOversizedBody(t *testing.T) {
	store := &stubStore{}
	mux := newTestHandler(store)
	body := `{"givenName":"` + strings.Repeat("a", 1<<20) + `","familyName":"Saleh"}`
	req := httptest.NewRequest(http.MethodPost, "/mpi/patients", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer secret")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status=%d want=%d body=%s", rec.Code, http.StatusRequestEntityTooLarge, rec.Body.String())
	}
	if store.createCalls != 0 {
		t.Fatal("oversized request reached repository")
	}
}

func TestRetireIdentifierRejectsInvalidDate(t *testing.T) {
	store := &stubStore{}
	mux := newTestHandler(store)
	req := httptest.NewRequest(http.MethodPost, "/mpi/identifiers/8d6f2c5e-7f2d-4d18-8a6a-90f2e2e1c311/retire", strings.NewReader(`{"validTo":"not-a-date"}`))
	req.Header.Set("Authorization", "Bearer secret")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status=%d want=%d body=%s", rec.Code, http.StatusUnprocessableEntity, rec.Body.String())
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
