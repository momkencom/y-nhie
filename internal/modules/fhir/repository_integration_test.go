package fhir

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/momkencom/y-nhie/internal/modules/mpi"
)

func TestFHIRPatientReadAndSearchPostgres(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL is not configured")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	db, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatalf("open PostgreSQL: %v", err)
	}
	defer db.Close()
	if err := db.Ping(ctx); err != nil {
		t.Fatalf("ping PostgreSQL: %v", err)
	}

	repo := mpi.NewRepository(db)
	birthDate := "1988-03-12"
	patient, err := repo.CreatePatient(ctx, mpi.CreatePatientInput{
		GivenName: "FHIR", FamilyName: "Integration", BirthDate: &birthDate,
	})
	if err != nil {
		t.Fatalf("create MPI identity: %v", err)
	}
	system := "urn:test:fhir:" + patient.ID
	value := "FHIR-" + patient.ID
	defer func() {
		_, _ = db.Exec(context.Background(), "DELETE FROM mpi_outbox_events WHERE aggregate_id=$1", patient.ID)
		_, _ = db.Exec(context.Background(), "DELETE FROM patient_identifiers WHERE patient_id=$1", patient.ID)
		_, _ = db.Exec(context.Background(), "DELETE FROM patients WHERE id=$1", patient.ID)
		_, _ = db.Exec(context.Background(), "DELETE FROM identifier_system_profiles WHERE identifier_system=$1", system)
	}()
	if _, err := repo.AddIdentifier(ctx, patient.ID, mpi.AddIdentifierInput{System: system, Value: value}); err != nil {
		t.Fatalf("add MPI identifier: %v", err)
	}

	handler := NewHandler(repo, "test-token")
	mux := http.NewServeMux()
	handler.Register(mux)

	readRequest := httptest.NewRequest(http.MethodGet, "/fhir/Patient/"+patient.ID, nil)
	readRequest.Header.Set("Authorization", "Bearer test-token")
	readResponse := httptest.NewRecorder()
	mux.ServeHTTP(readResponse, readRequest)
	if readResponse.Code != http.StatusOK {
		t.Fatalf("FHIR read status=%d body=%s", readResponse.Code, readResponse.Body.String())
	}
	var resource PatientResource
	if err := json.Unmarshal(readResponse.Body.Bytes(), &resource); err != nil {
		t.Fatalf("decode FHIR Patient: %v", err)
	}
	if resource.ID != patient.ID || resource.ResourceType != "Patient" || len(resource.Identifier) != 1 {
		t.Fatalf("FHIR Patient resource=%+v", resource)
	}

	searchPath := "/fhir/Patient?identifier=" + url.QueryEscape(system+"|"+value)
	searchRequest := httptest.NewRequest(http.MethodGet, searchPath, nil)
	searchRequest.Header.Set("Authorization", "Bearer test-token")
	searchResponse := httptest.NewRecorder()
	mux.ServeHTTP(searchResponse, searchRequest)
	if searchResponse.Code != http.StatusOK {
		t.Fatalf("FHIR search status=%d body=%s", searchResponse.Code, searchResponse.Body.String())
	}
	var bundle Bundle
	if err := json.Unmarshal(searchResponse.Body.Bytes(), &bundle); err != nil {
		t.Fatalf("decode FHIR search Bundle: %v", err)
	}
	if bundle.Type != "searchset" || bundle.Total != 1 || len(bundle.Entry) != 1 || bundle.Entry[0].Resource.ID != patient.ID {
		t.Fatalf("FHIR search Bundle=%+v", bundle)
	}
}
