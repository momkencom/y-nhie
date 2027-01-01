package mpi

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestRepositoryMPIWorkflowPostgres(t *testing.T) {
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

	var organizationID string
	if err := db.QueryRow(ctx, "INSERT INTO organizations (name,organization_type) VALUES ('MPI integration test','healthcare_provider') RETURNING id::text").Scan(&organizationID); err != nil {
		t.Fatalf("create organization: %v", err)
	}
	patientID, system := "", ""
	defer func() {
		_, _ = db.Exec(context.Background(), "DELETE FROM mpi_outbox_events WHERE aggregate_id=$1", patientID)
		if patientID != "" {
			_, _ = db.Exec(context.Background(), "DELETE FROM patient_identifiers WHERE patient_id=$1", patientID)
			_, _ = db.Exec(context.Background(), "DELETE FROM patients WHERE id=$1", patientID)
		}
		if system != "" {
			_, _ = db.Exec(context.Background(), "DELETE FROM identifier_system_profiles WHERE identifier_system=$1", system)
		}
		_, _ = db.Exec(context.Background(), "DELETE FROM organizations WHERE id=$1", organizationID)
	}()

	repo := NewRepository(db)
	p, err := repo.CreatePatient(ctx, CreatePatientInput{GivenName: "Integration", FamilyName: "Test", BirthDate: stringPointer("1990-01-02")})
	if err != nil {
		t.Fatalf("create identity: %v", err)
	}
	patientID = p.ID
	system = "urn:test:mpi:" + p.ID
	value := "Case-Sensitive-" + p.ID
	identifier, err := repo.AddIdentifier(ctx, p.ID, AddIdentifierInput{System: system, Value: value, AssigningOrganizationID: &organizationID})
	if err != nil {
		t.Fatalf("add identifier: %v", err)
	}
	if identifier.NormalizationProfileVersion != 1 {
		t.Fatalf("profile version=%d want=1", identifier.NormalizationProfileVersion)
	}
	if _, err := repo.AddIdentifier(ctx, p.ID, AddIdentifierInput{System: system, Value: value}); err != ErrConflict {
		t.Fatalf("duplicate open identifier error=%v want ErrConflict", err)
	}
	missingOrganization := "00000000-0000-4000-8000-000000000099"
	if _, err := repo.AddIdentifier(ctx, p.ID, AddIdentifierInput{System: system, Value: "missing-issuer", AssigningOrganizationID: &missingOrganization}); err != ErrNotFound {
		t.Fatalf("missing assigning organization error=%v want ErrNotFound", err)
	}

	got, err := repo.GetPatient(ctx, p.ID)
	if err != nil || got.ID != p.ID {
		t.Fatalf("get patient: id=%s error=%v", got.ID, err)
	}
	resolved, err := repo.ResolveIdentifier(ctx, system, value)
	if err != nil || resolved.ID != p.ID {
		t.Fatalf("resolve exact identifier: patient=%s error=%v", resolved.ID, err)
	}
	if _, err := repo.ResolveIdentifier(ctx, system, strings.ToLower(value)); err != ErrNotFound {
		t.Fatalf("case-changed lookup error=%v want ErrNotFound", err)
	}
	items, err := repo.ListPatientIdentifiers(ctx, p.ID)
	if err != nil || len(items) != 1 || items[0].ID != identifier.ID {
		t.Fatalf("list identifiers: items=%+v error=%v", items, err)
	}
	retired, err := repo.RetireIdentifier(ctx, identifier.ID, "2000-01-01")
	if err != nil || retired.ValidTo == nil || *retired.ValidTo != "2000-01-01" {
		t.Fatalf("retire identifier: result=%+v error=%v", retired, err)
	}
	if _, err := repo.ResolveIdentifier(ctx, system, value); err != ErrNotFound {
		t.Fatalf("retired identifier lookup error=%v want ErrNotFound", err)
	}
	if _, err := repo.RetireIdentifier(ctx, identifier.ID, "2000-01-01"); err != ErrConflict {
		t.Fatalf("second retirement error=%v want ErrConflict", err)
	}
	if _, err := repo.AddIdentifier(ctx, p.ID, AddIdentifierInput{
		System: system, Value: value, AssigningOrganizationID: &organizationID,
		ValidFrom: stringPointer("1999-12-31"), ValidTo: stringPointer("2000-01-02"),
	}); err != ErrConflict {
		t.Fatalf("overlapping validity error=%v want ErrConflict", err)
	}
	if _, err := repo.AddIdentifier(ctx, p.ID, AddIdentifierInput{
		System: system, Value: value, AssigningOrganizationID: &organizationID,
		ValidFrom: stringPointer("2000-01-02"), ValidTo: stringPointer("2001-01-01"),
	}); err != nil {
		t.Fatalf("non-overlapping historical identifier rejected: %v", err)
	}

	if _, err := db.Exec(ctx, "UPDATE mpi_audit_events SET details='{}'::jsonb WHERE subject_id=$1", p.ID); err == nil {
		t.Fatal("audit event update was not blocked")
	}
	var auditCount, outboxCount, leakedPayloads int
	if err := db.QueryRow(ctx, "SELECT count(*) FROM mpi_audit_events WHERE subject_id IN ($1,$2)", p.ID, system).Scan(&auditCount); err != nil {
		t.Fatalf("count audit events: %v", err)
	}
	if err := db.QueryRow(ctx, "SELECT count(*) FROM mpi_outbox_events WHERE aggregate_id=$1", p.ID).Scan(&outboxCount); err != nil {
		t.Fatalf("count outbox events: %v", err)
	}
	if err := db.QueryRow(ctx, "SELECT count(*) FROM mpi_outbox_events WHERE aggregate_id=$1 AND (payload::text LIKE '%Case-Sensitive-%' OR payload::text LIKE '%Integration%')", p.ID).Scan(&leakedPayloads); err != nil {
		t.Fatalf("check outbox payload privacy: %v", err)
	}
	if auditCount < 8 || outboxCount != 4 || leakedPayloads != 0 {
		t.Fatalf("audit=%d outbox=%d leaked_payloads=%d; want audit>=8 outbox=4 leaked=0", auditCount, outboxCount, leakedPayloads)
	}
}
