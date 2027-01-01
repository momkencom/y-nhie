-- +goose Up
-- Versioned issuer profiles. Exact matching is the only enabled rule until
-- an issuer-specific normalization policy is approved and tested.
CREATE TABLE identifier_system_profiles (
    identifier_system TEXT NOT NULL CHECK (length(btrim(identifier_system)) BETWEEN 1 AND 500),
    profile_version INTEGER NOT NULL CHECK (profile_version > 0),
    normalization_rule TEXT NOT NULL CHECK (normalization_rule IN ('exact')),
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (identifier_system, profile_version)
);

CREATE UNIQUE INDEX identifier_system_profiles_one_active_uq
    ON identifier_system_profiles (identifier_system) WHERE active = TRUE;

INSERT INTO identifier_system_profiles (identifier_system, profile_version, normalization_rule, active)
SELECT DISTINCT identifier_system, 1, 'exact', TRUE
FROM patient_identifiers
ON CONFLICT (identifier_system, profile_version) DO NOTHING;

ALTER TABLE patient_identifiers
    ADD COLUMN normalization_profile_version INTEGER NOT NULL DEFAULT 1;

ALTER TABLE patient_identifiers
    ADD CONSTRAINT patient_identifiers_profile_fk
    FOREIGN KEY (identifier_system, normalization_profile_version)
    REFERENCES identifier_system_profiles (identifier_system, profile_version)
    ON DELETE RESTRICT;

-- Refuse to install the overlap guard on legacy data that is already ambiguous.
-- +goose StatementBegin
DO $mpi$
BEGIN
    IF EXISTS (
        SELECT 1 FROM patient_identifiers
        WHERE valid_from IS NOT NULL AND valid_to IS NOT NULL AND valid_to < valid_from
    ) THEN
        RAISE EXCEPTION 'MPI migration blocked: identifier validity ranges contain invalid dates';
    END IF;
    IF EXISTS (
        SELECT 1
        FROM patient_identifiers a
        JOIN patient_identifiers b
          ON a.identifier_system = b.identifier_system
         AND a.normalized_value = b.normalized_value
         AND a.id < b.id
        WHERE daterange(COALESCE(a.valid_from, '-infinity'::date), COALESCE(a.valid_to, 'infinity'::date), '[]')
              && daterange(COALESCE(b.valid_from, '-infinity'::date), COALESCE(b.valid_to, 'infinity'::date), '[]')
    ) THEN
        RAISE EXCEPTION 'MPI migration blocked: duplicate issuer identifiers have overlapping validity; reconcile them before migration';
    END IF;
END;
$mpi$;
-- +goose StatementEnd

-- Prevent overlapping inclusive validity intervals for the same issuer/value.
-- Advisory locks serialize concurrent inserts/updates for a namespace/value pair.
-- +goose StatementBegin
CREATE FUNCTION prevent_overlapping_mpi_identifier() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    PERFORM pg_advisory_xact_lock(hashtext(NEW.identifier_system), hashtext(NEW.normalized_value));
    IF EXISTS (
        SELECT 1
        FROM patient_identifiers existing
        WHERE existing.identifier_system = NEW.identifier_system
          AND existing.normalized_value = NEW.normalized_value
          AND existing.id IS DISTINCT FROM NEW.id
          AND daterange(COALESCE(existing.valid_from, '-infinity'::date),
                        COALESCE(existing.valid_to, 'infinity'::date), '[]')
              && daterange(COALESCE(NEW.valid_from, '-infinity'::date),
                           COALESCE(NEW.valid_to, 'infinity'::date), '[]')
    ) THEN
        RAISE EXCEPTION 'identifier validity overlaps an existing assignment'
            USING ERRCODE = '23505', CONSTRAINT = 'patient_identifiers_validity_overlap';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER patient_identifiers_no_overlap
    BEFORE INSERT OR UPDATE OF identifier_system, normalized_value, valid_from, valid_to
    ON patient_identifiers
    FOR EACH ROW EXECUTE FUNCTION prevent_overlapping_mpi_identifier();

CREATE TABLE mpi_audit_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_type TEXT NOT NULL CHECK (length(btrim(event_type)) BETWEEN 1 AND 120),
    actor_type TEXT NOT NULL CHECK (length(btrim(actor_type)) BETWEEN 1 AND 40),
    actor_id TEXT NOT NULL CHECK (length(btrim(actor_id)) BETWEEN 1 AND 200),
    subject_type TEXT NOT NULL CHECK (length(btrim(subject_type)) BETWEEN 1 AND 80),
    subject_id TEXT NOT NULL CHECK (length(btrim(subject_id)) BETWEEN 1 AND 200),
    outcome TEXT NOT NULL CHECK (outcome IN ('success', 'not_found', 'conflict', 'failure')),
    details JSONB NOT NULL DEFAULT '{}'::jsonb,
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX mpi_audit_events_subject_idx ON mpi_audit_events (subject_type, subject_id, occurred_at DESC);
CREATE INDEX mpi_audit_events_occurred_idx ON mpi_audit_events (occurred_at DESC);

-- +goose StatementBegin
CREATE FUNCTION prevent_mpi_audit_mutation() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'MPI audit events are append-only';
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER mpi_audit_events_append_only
    BEFORE UPDATE OR DELETE ON mpi_audit_events
    FOR EACH ROW EXECUTE FUNCTION prevent_mpi_audit_mutation();

CREATE TABLE mpi_outbox_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    aggregate_type TEXT NOT NULL CHECK (length(btrim(aggregate_type)) BETWEEN 1 AND 80),
    aggregate_id UUID NOT NULL,
    event_type TEXT NOT NULL CHECK (length(btrim(event_type)) BETWEEN 1 AND 120),
    payload JSONB NOT NULL,
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    available_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    published_at TIMESTAMPTZ,
    attempts INTEGER NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    last_error TEXT
);
CREATE INDEX mpi_outbox_pending_idx
    ON mpi_outbox_events (available_at, occurred_at, id)
    WHERE published_at IS NULL;

-- +goose Down
DROP TABLE IF EXISTS mpi_outbox_events;
DROP TRIGGER IF EXISTS mpi_audit_events_append_only ON mpi_audit_events;
DROP FUNCTION IF EXISTS prevent_mpi_audit_mutation();
DROP TABLE IF EXISTS mpi_audit_events;
DROP TRIGGER IF EXISTS patient_identifiers_no_overlap ON patient_identifiers;
DROP FUNCTION IF EXISTS prevent_overlapping_mpi_identifier();
ALTER TABLE patient_identifiers DROP CONSTRAINT IF EXISTS patient_identifiers_profile_fk;
ALTER TABLE patient_identifiers DROP COLUMN IF EXISTS normalization_profile_version;
DROP TABLE IF EXISTS identifier_system_profiles;
