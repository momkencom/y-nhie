-- +goose Up
CREATE TABLE organizations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL CHECK (length(btrim(name)) BETWEEN 2 AND 200),
    organization_type TEXT NOT NULL CHECK (organization_type IN (
        'government', 'healthcare_provider', 'payer', 'public_health',
        'laboratory', 'pharmacy', 'other'
    )),
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX organizations_active_name_idx
    ON organizations (lower(name), id)
    WHERE active = TRUE;

CREATE TABLE facilities (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE RESTRICT,
    name TEXT NOT NULL CHECK (length(btrim(name)) BETWEEN 2 AND 200),
    facility_type TEXT NOT NULL CHECK (facility_type IN (
        'hospital', 'clinic', 'laboratory', 'pharmacy',
        'imaging_center', 'public_health_center', 'other'
    )),
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX facilities_org_active_name_idx
    ON facilities (organization_id, lower(name), id)
    WHERE active = TRUE;

-- +goose Down
DROP TABLE IF EXISTS facilities;
DROP TABLE IF EXISTS organizations;
