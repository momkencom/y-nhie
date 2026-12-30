package registry

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("registry record not found")

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateOrganization(ctx context.Context, input Organization) (Organization, error) {
	const query = `INSERT INTO organizations (name, organization_type)
		VALUES ($1, $2)
		RETURNING id::text, name, organization_type, active, created_at::text`
	var out Organization
	err := r.db.QueryRow(ctx, query, input.Name, input.Type).Scan(
		&out.ID, &out.Name, &out.Type, &out.Active, &out.CreatedAt,
	)
	if err != nil {
		return Organization{}, fmt.Errorf("create organization: %w", err)
	}
	return out, nil
}

func (r *Repository) GetOrganization(ctx context.Context, id string) (Organization, error) {
	const query = `SELECT id::text, name, organization_type, active, created_at::text
		FROM organizations WHERE id = $1`
	var out Organization
	err := r.db.QueryRow(ctx, query, id).Scan(
		&out.ID, &out.Name, &out.Type, &out.Active, &out.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Organization{}, ErrNotFound
	}
	if err != nil {
		return Organization{}, fmt.Errorf("get organization: %w", err)
	}
	return out, nil
}

func (r *Repository) ListOrganizations(ctx context.Context, limit, offset int) ([]Organization, error) {
	const query = `SELECT id::text, name, organization_type, active, created_at::text
		FROM organizations ORDER BY lower(name), id LIMIT $1 OFFSET $2`
	rows, err := r.db.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list organizations: %w", err)
	}
	defer rows.Close()

	items := make([]Organization, 0)
	for rows.Next() {
		var item Organization
		if err := rows.Scan(&item.ID, &item.Name, &item.Type, &item.Active, &item.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan organization: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate organizations: %w", err)
	}
	return items, nil
}

func (r *Repository) CreateFacility(ctx context.Context, organizationID string, input Facility) (Facility, error) {
	const query = `INSERT INTO facilities (organization_id, name, facility_type)
		VALUES ($1, $2, $3)
		RETURNING id::text, organization_id::text, name, facility_type, active, created_at::text`
	var out Facility
	err := r.db.QueryRow(ctx, query, organizationID, input.Name, input.Type).Scan(
		&out.ID, &out.OrganizationID, &out.Name, &out.Type, &out.Active, &out.CreatedAt,
	)
	if err != nil {
		return Facility{}, fmt.Errorf("create facility: %w", err)
	}
	return out, nil
}

func (r *Repository) ListFacilities(ctx context.Context, organizationID string, limit, offset int) ([]Facility, error) {
	const query = `SELECT id::text, organization_id::text, name, facility_type, active, created_at::text
		FROM facilities WHERE organization_id = $1 ORDER BY lower(name), id LIMIT $2 OFFSET $3`
	rows, err := r.db.Query(ctx, query, organizationID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list facilities: %w", err)
	}
	defer rows.Close()

	items := make([]Facility, 0)
	for rows.Next() {
		var item Facility
		if err := rows.Scan(&item.ID, &item.OrganizationID, &item.Name, &item.Type, &item.Active, &item.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan facility: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate facilities: %w", err)
	}
	return items, nil
}
