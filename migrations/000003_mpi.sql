-- +goose Up
-- MPI identity schema; national identifier and matching policies remain pending governance.
CREATE TABLE patients (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active','inactive','deceased','merged')),
 given_name TEXT NOT NULL CHECK (length(btrim(given_name)) BETWEEN 1 AND 200),
 middle_name TEXT CHECK (middle_name IS NULL OR length(btrim(middle_name)) <= 200),
 family_name TEXT NOT NULL CHECK (length(btrim(family_name)) BETWEEN 1 AND 200),
 birth_date DATE,
 administrative_gender_code TEXT CHECK (administrative_gender_code IS NULL OR length(btrim(administrative_gender_code)) BETWEEN 1 AND 64),
 deceased_at DATE,
 merged_into UUID REFERENCES patients(id) ON DELETE RESTRICT,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 CHECK ((status = 'merged' AND merged_into IS NOT NULL) OR (status <> 'merged' AND merged_into IS NULL)),
 CHECK (status <> 'deceased' OR deceased_at IS NOT NULL),
 CHECK (merged_into IS NULL OR merged_into <> id)
);
CREATE INDEX patients_name_birth_idx ON patients (lower(family_name), lower(given_name), birth_date) WHERE status = 'active';

CREATE TABLE patient_identifiers (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 patient_id UUID NOT NULL REFERENCES patients(id) ON DELETE RESTRICT,
 identifier_system TEXT NOT NULL CHECK (length(btrim(identifier_system)) BETWEEN 1 AND 500),
 identifier_value TEXT NOT NULL CHECK (length(btrim(identifier_value)) BETWEEN 1 AND 200),
 normalized_value TEXT NOT NULL CHECK (length(btrim(normalized_value)) BETWEEN 1 AND 200),
 identifier_use TEXT NOT NULL DEFAULT 'usual' CHECK (identifier_use IN ('usual','official','temp','secondary','old')),
 assigning_organization_id UUID REFERENCES organizations(id) ON DELETE RESTRICT,
 valid_from DATE,
 valid_to DATE,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 CHECK (valid_to IS NULL OR valid_from IS NULL OR valid_to >= valid_from)
);
CREATE UNIQUE INDEX patient_identifiers_system_value_uq ON patient_identifiers (identifier_system, normalized_value) WHERE valid_to IS NULL;
CREATE INDEX patient_identifiers_patient_idx ON patient_identifiers (patient_id, identifier_system);

CREATE TABLE patient_match_candidates (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 left_patient_id UUID NOT NULL REFERENCES patients(id) ON DELETE RESTRICT,
 right_patient_id UUID NOT NULL REFERENCES patients(id) ON DELETE RESTRICT,
 match_score NUMERIC(7,6) CHECK (match_score IS NULL OR match_score BETWEEN 0 AND 1),
 match_method TEXT NOT NULL CHECK (length(btrim(match_method)) BETWEEN 1 AND 100),
 status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','confirmed','rejected','expired')),
 evidence JSONB NOT NULL DEFAULT '{}'::jsonb,
 reviewed_by TEXT,
 reviewed_at TIMESTAMPTZ,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 CHECK (left_patient_id <> right_patient_id),
 CHECK ((status = 'pending' AND reviewed_at IS NULL) OR (status <> 'pending' AND reviewed_at IS NOT NULL))
);
CREATE UNIQUE INDEX patient_match_candidates_pair_uq ON patient_match_candidates (LEAST(left_patient_id,right_patient_id), GREATEST(left_patient_id,right_patient_id)) WHERE status = 'pending';
CREATE INDEX patient_match_candidates_review_idx ON patient_match_candidates (created_at,id) WHERE status = 'pending';

CREATE TABLE patient_merge_history (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 source_patient_id UUID NOT NULL REFERENCES patients(id) ON DELETE RESTRICT,
 target_patient_id UUID NOT NULL REFERENCES patients(id) ON DELETE RESTRICT,
 reason_code TEXT NOT NULL CHECK (length(btrim(reason_code)) BETWEEN 1 AND 100),
 rationale TEXT,
 performed_by TEXT NOT NULL CHECK (length(btrim(performed_by)) BETWEEN 1 AND 200),
 performed_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 CHECK (source_patient_id <> target_patient_id)
);
CREATE INDEX patient_merge_history_source_idx ON patient_merge_history (source_patient_id,performed_at DESC);

-- +goose Down
DROP TABLE IF EXISTS patient_merge_history;
DROP TABLE IF EXISTS patient_match_candidates;
DROP TABLE IF EXISTS patient_identifiers;
DROP TABLE IF EXISTS patients;
