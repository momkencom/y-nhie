package mpi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound = errors.New("MPI record not found")
	ErrConflict = errors.New("MPI identifier conflict")
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreatePatient(ctx context.Context, in CreatePatientInput) (Patient, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Patient{}, fmt.Errorf("begin create MPI patient: %w", err)
	}
	defer tx.Rollback(ctx)

	const q = `INSERT INTO patients (given_name,middle_name,family_name,birth_date,administrative_gender_code)
		VALUES ($1,$2,$3,$4,$5)
		RETURNING id::text,status,given_name,middle_name,family_name,birth_date::text,administrative_gender_code,created_at`
	var p Patient
	err = tx.QueryRow(ctx, q, strings.TrimSpace(in.GivenName), trimPtr(in.MiddleName), strings.TrimSpace(in.FamilyName), in.BirthDate, trimPtr(in.AdministrativeGenderCode)).
		Scan(&p.ID, &p.Status, &p.GivenName, &p.MiddleName, &p.FamilyName, &p.BirthDate, &p.AdministrativeGenderCode, &p.CreatedAt)
	if err != nil {
		return Patient{}, fmt.Errorf("create MPI patient: %w", err)
	}
	if err := insertAudit(ctx, tx, "mpi.patient.created", "patient", p.ID, "success", nil); err != nil {
		return Patient{}, err
	}
	if err := insertOutbox(ctx, tx, "patient", p.ID, "mpi.patient.created", map[string]string{"patientId": p.ID}); err != nil {
		return Patient{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Patient{}, fmt.Errorf("commit MPI patient: %w", err)
	}
	return p, nil
}

func (r *Repository) GetPatient(ctx context.Context, id string) (Patient, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Patient{}, fmt.Errorf("begin MPI patient read: %w", err)
	}
	defer tx.Rollback(ctx)

	const q = `SELECT id::text,status,given_name,middle_name,family_name,birth_date::text,administrative_gender_code,created_at
		FROM patients WHERE id=$1`
	var p Patient
	err = tx.QueryRow(ctx, q, id).Scan(&p.ID, &p.Status, &p.GivenName, &p.MiddleName, &p.FamilyName, &p.BirthDate, &p.AdministrativeGenderCode, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		if auditErr := insertAudit(ctx, tx, "mpi.patient.read", "patient", id, "not_found", nil); auditErr != nil {
			return Patient{}, auditErr
		}
		if commitErr := tx.Commit(ctx); commitErr != nil {
			return Patient{}, fmt.Errorf("commit MPI not-found audit: %w", commitErr)
		}
		return Patient{}, ErrNotFound
	}
	if err != nil {
		return Patient{}, fmt.Errorf("get MPI patient: %w", err)
	}
	if err := insertAudit(ctx, tx, "mpi.patient.read", "patient", id, "success", nil); err != nil {
		return Patient{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Patient{}, fmt.Errorf("commit MPI patient read: %w", err)
	}
	return p, nil
}

func (r *Repository) AddIdentifier(ctx context.Context, patientID string, in AddIdentifierInput) (Identifier, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Identifier{}, fmt.Errorf("begin MPI identifier: %w", err)
	}
	defer tx.Rollback(ctx)

	system := strings.TrimSpace(in.System)
	value := strings.TrimSpace(in.Value)
	_, err = tx.Exec(ctx, `INSERT INTO identifier_system_profiles
		(identifier_system,profile_version,normalization_rule,active)
		VALUES ($1,1,'exact',TRUE) ON CONFLICT (identifier_system,profile_version) DO NOTHING`, system)
	if err != nil {
		return Identifier{}, fmt.Errorf("ensure identifier profile: %w", err)
	}
	var version int
	var rule string
	if err := tx.QueryRow(ctx, `SELECT profile_version,normalization_rule FROM identifier_system_profiles
		WHERE identifier_system=$1 AND active=TRUE`, system).Scan(&version, &rule); err != nil {
		return Identifier{}, fmt.Errorf("load active identifier profile: %w", err)
	}
	normalized, err := normalizeIdentifier(value, rule)
	if err != nil {
		return Identifier{}, err
	}
	use := in.Use
	if use == "" {
		use = "usual"
	}
	const q = `INSERT INTO patient_identifiers
		(patient_id,identifier_system,identifier_value,normalized_value,identifier_use,assigning_organization_id,valid_from,valid_to,normalization_profile_version)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		RETURNING id::text,patient_id::text,identifier_system,identifier_value,identifier_use,assigning_organization_id::text,
		normalization_profile_version,valid_from::text,valid_to::text,created_at`
	var out Identifier
	err = tx.QueryRow(ctx, q, patientID, system, value, normalized, use, in.AssigningOrganizationID, in.ValidFrom, in.ValidTo, version).
		Scan(&out.ID, &out.PatientID, &out.System, &out.Value, &out.Use, &out.AssigningOrganizationID, &out.NormalizationProfileVersion, &out.ValidFrom, &out.ValidTo, &out.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return Identifier{}, ErrConflict
		}
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return Identifier{}, ErrNotFound
		}
		return Identifier{}, fmt.Errorf("add MPI identifier: %w", err)
	}
	details := map[string]any{"identifierSystem": system, "normalizationProfileVersion": version}
	if err := insertAudit(ctx, tx, "mpi.identifier.created", "patient", patientID, "success", details); err != nil {
		return Identifier{}, err
	}
	if err := insertOutbox(ctx, tx, "patient", patientID, "mpi.identifier.created", map[string]string{"patientId": patientID, "identifierId": out.ID, "system": system}); err != nil {
		return Identifier{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Identifier{}, fmt.Errorf("commit MPI identifier: %w", err)
	}
	return out, nil
}

func (r *Repository) ListPatientIdentifiers(ctx context.Context, patientID string) ([]Identifier, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin MPI identifier list: %w", err)
	}
	defer tx.Rollback(ctx)

	var exists bool
	if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM patients WHERE id=$1)", patientID).Scan(&exists); err != nil {
		return nil, fmt.Errorf("check MPI patient: %w", err)
	}
	if !exists {
		if err := insertAudit(ctx, tx, "mpi.patient.identifiers.listed", "patient", patientID, "not_found", nil); err != nil {
			return nil, err
		}
		if err := tx.Commit(ctx); err != nil {
			return nil, fmt.Errorf("commit MPI identifier list audit: %w", err)
		}
		return nil, ErrNotFound
	}
	const q = `SELECT id::text,patient_id::text,identifier_system,identifier_value,identifier_use,
		assigning_organization_id::text,normalization_profile_version,valid_from::text,valid_to::text,created_at
		FROM patient_identifiers WHERE patient_id=$1 ORDER BY identifier_system,created_at,id`
	rows, err := tx.Query(ctx, q, patientID)
	if err != nil {
		return nil, fmt.Errorf("list MPI identifiers: %w", err)
	}
	items := make([]Identifier, 0)
	for rows.Next() {
		var item Identifier
		if err := rows.Scan(&item.ID, &item.PatientID, &item.System, &item.Value, &item.Use, &item.AssigningOrganizationID, &item.NormalizationProfileVersion, &item.ValidFrom, &item.ValidTo, &item.CreatedAt); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan MPI identifier: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("iterate MPI identifiers: %w", err)
	}
	rows.Close()
	if err := insertAudit(ctx, tx, "mpi.patient.identifiers.listed", "patient", patientID, "success", map[string]any{"count": len(items)}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit MPI identifier list: %w", err)
	}
	return items, nil
}

func (r *Repository) RetireIdentifier(ctx context.Context, identifierID, validTo string) (Identifier, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Identifier{}, fmt.Errorf("begin MPI identifier retirement: %w", err)
	}
	defer tx.Rollback(ctx)

	const q = `UPDATE patient_identifiers SET valid_to=$2
		WHERE id=$1 AND valid_to IS NULL AND (valid_from IS NULL OR valid_from <= $2)
		RETURNING id::text,patient_id::text,identifier_system,identifier_value,identifier_use,
		assigning_organization_id::text,normalization_profile_version,valid_from::text,valid_to::text,created_at`
	var out Identifier
	err = tx.QueryRow(ctx, q, identifierID, validTo).Scan(&out.ID, &out.PatientID, &out.System, &out.Value, &out.Use, &out.AssigningOrganizationID, &out.NormalizationProfileVersion, &out.ValidFrom, &out.ValidTo, &out.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		var exists bool
		if checkErr := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM patient_identifiers WHERE id=$1)", identifierID).Scan(&exists); checkErr != nil {
			return Identifier{}, fmt.Errorf("check MPI identifier: %w", checkErr)
		}
		if exists {
			return Identifier{}, ErrConflict
		}
		return Identifier{}, ErrNotFound
	}
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return Identifier{}, ErrConflict
		}
		return Identifier{}, fmt.Errorf("retire MPI identifier: %w", err)
	}
	if err := insertAudit(ctx, tx, "mpi.identifier.retired", "patient", out.PatientID, "success", map[string]any{"identifierSystem": out.System, "identifierId": out.ID, "validTo": validTo}); err != nil {
		return Identifier{}, err
	}
	if err := insertOutbox(ctx, tx, "patient", out.PatientID, "mpi.identifier.retired", map[string]string{"patientId": out.PatientID, "identifierId": out.ID, "system": out.System}); err != nil {
		return Identifier{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Identifier{}, fmt.Errorf("commit MPI identifier retirement: %w", err)
	}
	return out, nil
}

func (r *Repository) ResolveIdentifier(ctx context.Context, system, value string) (Patient, error) {
	system = strings.TrimSpace(system)
	value = strings.TrimSpace(value)
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Patient{}, fmt.Errorf("begin MPI identifier resolution: %w", err)
	}
	defer tx.Rollback(ctx)

	var rule string
	err = tx.QueryRow(ctx, `SELECT normalization_rule FROM identifier_system_profiles
		WHERE identifier_system=$1 AND active=TRUE`, system).Scan(&rule)
	if errors.Is(err, pgx.ErrNoRows) {
		if auditErr := insertAudit(ctx, tx, "mpi.identifier.resolved", "identifier-system", system, "not_found", map[string]any{"matched": false}); auditErr != nil {
			return Patient{}, auditErr
		}
		if commitErr := tx.Commit(ctx); commitErr != nil {
			return Patient{}, fmt.Errorf("commit MPI resolution audit: %w", commitErr)
		}
		return Patient{}, ErrNotFound
	}
	if err != nil {
		return Patient{}, fmt.Errorf("load MPI identifier profile: %w", err)
	}
	normalized, err := normalizeIdentifier(value, rule)
	if err != nil {
		return Patient{}, err
	}
	const q = `SELECT p.id::text,p.status,p.given_name,p.middle_name,p.family_name,p.birth_date::text,p.administrative_gender_code,p.created_at
		FROM patient_identifiers i JOIN identifier_system_profiles s
		ON s.identifier_system=i.identifier_system AND s.profile_version=i.normalization_profile_version AND s.active=TRUE
		JOIN patients p ON p.id=i.patient_id
		WHERE i.identifier_system=$1 AND i.normalized_value=$2
		AND (i.valid_from IS NULL OR i.valid_from <= CURRENT_DATE)
		AND (i.valid_to IS NULL OR i.valid_to >= CURRENT_DATE)
		AND p.status='active'`
	var p Patient
	err = tx.QueryRow(ctx, q, system, normalized).Scan(&p.ID, &p.Status, &p.GivenName, &p.MiddleName, &p.FamilyName, &p.BirthDate, &p.AdministrativeGenderCode, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		if auditErr := insertAudit(ctx, tx, "mpi.identifier.resolved", "identifier-system", system, "not_found", map[string]any{"matched": false}); auditErr != nil {
			return Patient{}, auditErr
		}
		if commitErr := tx.Commit(ctx); commitErr != nil {
			return Patient{}, fmt.Errorf("commit MPI resolution audit: %w", commitErr)
		}
		return Patient{}, ErrNotFound
	}
	if err != nil {
		return Patient{}, fmt.Errorf("resolve MPI identifier: %w", err)
	}
	if err := insertAudit(ctx, tx, "mpi.identifier.resolved", "patient", p.ID, "success", map[string]any{"identifierSystem": system, "matched": true}); err != nil {
		return Patient{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Patient{}, fmt.Errorf("commit MPI resolution: %w", err)
	}
	return p, nil
}

func insertAudit(ctx context.Context, tx pgx.Tx, eventType, subjectType, subjectID, outcome string, details map[string]any) error {
	if details == nil {
		details = map[string]any{}
	}
	encoded, err := json.Marshal(details)
	if err != nil {
		return fmt.Errorf("encode MPI audit details: %w", err)
	}
	_, err = tx.Exec(ctx, `INSERT INTO mpi_audit_events
		(event_type,actor_type,actor_id,subject_type,subject_id,outcome,details)
		VALUES ($1,'bootstrap','mpi-api-bootstrap',$2,$3,$4,$5::jsonb)`, eventType, subjectType, subjectID, outcome, encoded)
	if err != nil {
		return fmt.Errorf("write MPI audit event: %w", err)
	}
	return nil
}

func insertOutbox(ctx context.Context, tx pgx.Tx, aggregateType, aggregateID, eventType string, payload map[string]string) error {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode MPI outbox payload: %w", err)
	}
	_, err = tx.Exec(ctx, `INSERT INTO mpi_outbox_events (aggregate_type,aggregate_id,event_type,payload)
		VALUES ($1,$2,$3,$4::jsonb)`, aggregateType, aggregateID, eventType, encoded)
	if err != nil {
		return fmt.Errorf("write MPI outbox event: %w", err)
	}
	return nil
}

func trimPtr(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
