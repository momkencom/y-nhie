package fhir

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFHIRMetadataAdvertisesImplementedInteractions(t *testing.T) {
	handler := NewHandler(testStore{}, "secret")
	mux := http.NewServeMux()
	handler.Register(mux)
	request := httptest.NewRequest(http.MethodGet, "/fhir/metadata", nil)
	request.Header.Set("Authorization", "Bearer secret")
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d want=%d body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	var statement CapabilityStatement
	if err := json.Unmarshal(recorder.Body.Bytes(), &statement); err != nil {
		t.Fatalf("decode CapabilityStatement: %v", err)
	}
	if statement.ResourceType != "CapabilityStatement" || statement.Kind != "instance" || statement.FHIRVersion != "4.0.1" {
		t.Fatalf("statement=%+v", statement)
	}
	if len(statement.Rest) != 1 || statement.Rest[0].Mode != "server" || len(statement.Rest[0].Resource) != 1 {
		t.Fatalf("rest capability=%+v", statement.Rest)
	}
	resource := statement.Rest[0].Resource[0]
	if resource.Type != "Patient" || len(resource.Interaction) != 2 || len(resource.SearchParam) != 1 {
		t.Fatalf("Patient capability=%+v", resource)
	}
	if resource.SearchParam[0].Name != "identifier" || resource.SearchParam[0].Type != "token" || resource.SearchParam[0].Definition != "http://hl7.org/fhir/SearchParameter/Patient-identifier" {
		t.Fatalf("search parameter=%+v", resource.SearchParam)
	}
}
