-- +goose Up
-- A lease and opaque claim token allow workers to release the database
-- transaction before calling an external consumer. A stale worker cannot ack
-- or reschedule an event after another worker has reclaimed it.
ALTER TABLE mpi_outbox_events
    ADD COLUMN claim_token UUID,
    ADD COLUMN claimed_until TIMESTAMPTZ,
    ADD COLUMN failed_at TIMESTAMPTZ;

CREATE INDEX mpi_outbox_claimed_idx
    ON mpi_outbox_events (claimed_until)
    WHERE published_at IS NULL AND failed_at IS NULL;

-- +goose Down
DROP INDEX IF EXISTS mpi_outbox_claimed_idx;
ALTER TABLE mpi_outbox_events
    DROP COLUMN IF EXISTS failed_at,
    DROP COLUMN IF EXISTS claimed_until,
    DROP COLUMN IF EXISTS claim_token;
