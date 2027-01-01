package fhir

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/momkencom/y-nhie/internal/modules/mpi"
)

type testStore struct {
	patient     mpi.Patient
	identifiers []mpi.Identifier
	resolveErr  error
	getErr      error
}

func (s testStore) GetPatient(context.Context, string) (mpi.Patient, error) {
	return s.patient, s.getErr
}

func (s testStore) ListPatientIdentifiers(context.Context, string) ([]mpi.Identifier, error) {
	return s.identifiers, nil
}

func (s testStore) ResolveIdentifier(context.Context, string, string) (mpi.Patient, error) {
	return s.patient, s.resolveErr
}

func testPatient() mpi.Patient {
	middle := "Hassan"
	birthDate := "1992-04-17"
	gender := "female"
	return mpi.Patient{
		ID:                       "8d6f2c5e-7f2d-4d18-8a6a-90f2e2e1c311",
		Status:                   "active",
		GivenName:                "Amina",
		MiddleName:               &middle,
		FamilyName:               "Saleh",
		BirthDate:                &birthDate,
		AdministrativeGenderCode: &gender,
	}
}

func TestToPatientResourceMapsIdentityAndIssuerData(t *testing.T) {
	organizationID := "00000000-0000-4000-8000-000000000001"
	start := "2024-01-01"
	end := "2026-12-31"
	resource := toPatientResource(testPatient(), []mpi.Identifier{{
		ID:                      "00000000-0000-4000-8000-000000000002",
		PatientID:               "8d6f2c5e-7f2d-4d18-8a6a-90f2e2e1c311",
		System:                  "urn:example:issuer",
		Value:                   "A-001",
		Use:                     "official",
		AssigningOrganizationID: &organizationID,
		ValidFrom:               &start,
		ValidTo:                 &end,
	}})
	if resource.ResourceType != "Patient" || !resource.Active || resource.Gender != "female" {
		t.Fatalf("resource core fields=%+v", resource)
	}
	if resource.BirthDate == nil || *resource.BirthDate != "1992-04-17" {
		t.Fatalf("birthDate=%v", resource.BirthDate)
	}
	if len(resource.Name) != 1 || resource.Name[0].Family != "Saleh" || len(resource.Name[0].Given) != 2 {
		t.Fatalf("name=%+v", resource.Name)
	}
	if len(resource.Identifier) != 1 || resource.Identifier[0].Assigner == nil || resource.Identifier[0].Assigner.Reference != "Organization/"+organizationID {
		t.Fatalf("identifiers=%+v", resource.Identifier)
	}
	if resource.Identifier[0].Period == nil || *resource.Identifier[0].Period.End != end {
		t.Fatalf("identifier period=%+v", resource.Identifier[0].Period)
	}
}

func TestFHIRReadPatientRequiresAuthentication(t *testing.T) {
	handler := NewHandler(testStore{patient: testPatient()}, "secret")
	mux := http.NewServeMux()
	handler.Register(mux)
	request := httptest.NewRequest(http.MethodGet, "/fhir/Patient/8d6f2c5e-7f2d-4d18-8a6a-90f2e2e1c311", nil)
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d want=%d", recorder.Code, http.StatusUnauthorized)
	}
	if !strings.HasPrefix(recorder.Header().Get("Content-Type"), "application/fhir+json") {
		t.Fatalf("content type=%q", recorder.Header().Get("Content-Type"))
	}
	var outcome OperationOutcome
	if err := json.Unmarshal(recorder.Body.Bytes(), &outcome); err != nil {
		t.Fatalf("decode OperationOutcome: %v", err)
	}
	if outcome.ResourceType != "OperationOutcome" || len(outcome.Issue) != 1 || outcome.Issue[0].Code != "security" {
		t.Fatalf("outcome=%+v", outcome)
	}
}

func TestFHIRReadPatientReturnsR4Resource(t *testing.T) {
	store := testStore{patient: testPatient()}
	handler := NewHandler(store, "secret")
	mux := http.NewServeMux()
	handler.Register(mux)
	request := httptest.NewRequest(http.MethodGet, "/fhir/Patient/8d6f2c5e-7f2d-4d18-8a6a-90f2e2e1c311", nil)
	request.Header.Set("Authorization", "Bearer secret")
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var resource PatientResource
	if err := json.Unmarshal(recorder.Body.Bytes(), &resource); err != nil {
		t.Fatalf("decode Patient: %v", err)
	}
	if resource.ResourceType != "Patient" || resource.ID != testPatient().ID {
		t.Fatalf("resource=%+v", resource)
	}
}

func TestFHIRIdentifierSearchReturnsSearchsetBundle(t *testing.T) {
	store := testStore{patient: testPatient()}
	handler := NewHandler(store, "secret")
	mux := http.NewServeMux()
	handler.Register(mux)
	request := httptest.NewRequest(http.MethodGet, "/fhir/Patient?identifier=urn%3Atest%3Aissuer%7CA-001", nil)
	request.Header.Set("Authorization", "Bearer secret")
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var bundle Bundle
	if err := json.Unmarshal(recorder.Body.Bytes(), &bundle); err != nil {
		t.Fatalf("decode Bundle: %v", err)
	}
	if bundle.ResourceType != "Bundle" || bundle.Type != "searchset" || bundle.Total != 1 || len(bundle.Entry) != 1 {
		t.Fatalf("bundle=%+v", bundle)
	}
	if bundle.Entry[0].Resource.ResourceType != "Patient" || bundle.Entry[0].Search.Mode != "match" {
		t.Fatalf("entry=%+v", bundle.Entry[0])
	}
}

func TestFHIRIdentifierSearchReturnsEmptySearchset(t *testing.T) {
	handler := NewHandler(testStore{resolveErr: mpi.ErrNotFound}, "secret")
	mux := http.NewServeMux()
	handler.Register(mux)
	request := httptest.NewRequest(http.MethodGet, "/fhir/Patient?identifier=urn%3Atest%3Aissuer%7Cunknown", nil)
	request.Header.Set("Authorization", "Bearer secret")
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d want=%d body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	var bundle Bundle
	if err := json.Unmarshal(recorder.Body.Bytes(), &bundle); err != nil {
		t.Fatalf("decode empty Bundle: %v", err)
	}
	if bundle.ResourceType != "Bundle" || bundle.Type != "searchset" || bundle.Total != 0 || len(bundle.Entry) != 0 {
		t.Fatalf("empty searchset=%+v", bundle)
	}
}

func TestFHIRIdentifierSearchRejectsUnscopedQuery(t *testing.T) {
	handler := NewHandler(testStore{}, "secret")
	mux := http.NewServeMux()
	handler.Register(mux)
	request := httptest.NewRequest(http.MethodGet, "/fhir/Patient?identifier=A-001", nil)
	request.Header.Set("Authorization", "Bearer secret")
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status=%d want=%d", recorder.Code, http.StatusBadRequest)
	}
}
