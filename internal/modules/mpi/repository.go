package mpi

import (
	"context"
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
	const q = "INSERT INTO patients (given_name,middle_name,family_name,birth_date,administrative_gender_code) VALUES ($1,$2,$3,$4,$5) RETURNING id::text,status,given_name,middle_name,family_name,birth_date,administrative_gender_code,created_at"
	var p Patient
	err := r.db.QueryRow(ctx, q, strings.TrimSpace(in.GivenName), trimPtr(in.MiddleName), strings.TrimSpace(in.FamilyName), in.BirthDate, trimPtr(in.AdministrativeGenderCode)).Scan(&p.ID, &p.Status, &p.GivenName, &p.MiddleName, &p.FamilyName, &p.BirthDate, &p.AdministrativeGenderCode, &p.CreatedAt)
	if err != nil {
		return Patient{}, fmt.Errorf("create MPI patient: %w", err)
	}
	return p, nil
}

func (r *Repository) GetPatient(ctx context.Context, id string) (Patient, error) {
	const q = "SELECT id::text,status,given_name,middle_name,family_name,birth_date,administrative_gender_code,created_at FROM patients WHERE id=$1"
	var p Patient
	err := r.db.QueryRow(ctx, q, id).Scan(&p.ID, &p.Status, &p.GivenName, &p.MiddleName, &p.FamilyName, &p.BirthDate, &p.AdministrativeGenderCode, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Patient{}, ErrNotFound
	}
	if err != nil {
		return Patient{}, fmt.Errorf("get MPI patient: %w", err)
	}
	return p, nil
}

func (r *Repository) AddIdentifier(ctx context.Context, patientID string, in AddIdentifierInput) (Identifier, error) {
	use := in.Use
	if use == "" {
		use = "usual"
	}
	normalized := normalizeIdentifier(in.Value)
	const q = "INSERT INTO patient_identifiers (patient_id,identifier_system,identifier_value,normalized_value,identifier_use,assigning_organization_id,valid_from,valid_to) VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id::text,patient_id::text,identifier_system,identifier_value,identifier_use,assigning_organization_id,valid_from,valid_to,created_at"
	var out Identifier
	err := r.db.QueryRow(ctx, q, patientID, strings.TrimSpace(in.System), strings.TrimSpace(in.Value), normalized, use, in.AssigningOrganizationID, in.ValidFrom, in.ValidTo).Scan(&out.ID, &out.PatientID, &out.System, &out.Value, &out.Use, &out.AssigningOrganizationID, &out.ValidFrom, &out.ValidTo, &out.CreatedAt)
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
	return out, nil
}

func (r *Repository) ResolveIdentifier(ctx context.Context, system, value string) (Patient, error) {
	const q = "SELECT p.id::text,p.status,p.given_name,p.middle_name,p.family_name,p.birth_date,p.administrative_gender_code,p.created_at FROM patient_identifiers i JOIN patients p ON p.id=i.patient_id WHERE i.identifier_system=$1 AND i.normalized_value=$2 AND i.valid_to IS NULL AND p.status='active'"
	var p Patient
	err := r.db.QueryRow(ctx, q, strings.TrimSpace(system), normalizeIdentifier(value)).Scan(&p.ID, &p.Status, &p.GivenName, &p.MiddleName, &p.FamilyName, &p.BirthDate, &p.AdministrativeGenderCode, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Patient{}, ErrNotFound
	}
	if err != nil {
		return Patient{}, fmt.Errorf("resolve MPI identifier: %w", err)
	}
	return p, nil
}

func normalizeIdentifier(value string) string {
	return strings.ToUpper(strings.Join(strings.Fields(strings.TrimSpace(value)), ""))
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
