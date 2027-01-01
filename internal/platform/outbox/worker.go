package outbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Event struct {
	ID            string          `json:"id"`
	AggregateType string          `json:"aggregateType"`
	AggregateID   string          `json:"aggregateId"`
	EventType     string          `json:"eventType"`
	Payload       json.RawMessage `json:"payload"`
	OccurredAt    time.Time       `json:"occurredAt"`
	Attempts      int             `json:"attempts"`
	ClaimToken    string          `json:"-"`
}

type Handler interface {
	Handle(context.Context, Event) error
}

type HandlerFunc func(context.Context, Event) error

func (f HandlerFunc) Handle(ctx context.Context, event Event) error {
	return f(ctx, event)
}

type Config struct {
	BatchSize    int
	Lease        time.Duration
	BaseBackoff  time.Duration
	MaxBackoff   time.Duration
	MaxAttempts  int
}

func (c Config) validate() error {
	if c.BatchSize <= 0 || c.Lease <= 0 || c.BaseBackoff <= 0 || c.MaxBackoff < c.BaseBackoff || c.MaxAttempts <= 0 {
		return errors.New("invalid outbox worker configuration")
	}
	return nil
}

type Worker struct {
	db      *pgxpool.Pool
	handler Handler
	config  Config
}

func New(db *pgxpool.Pool, handler Handler, config Config) (*Worker, error) {
	if db == nil || handler == nil {
		return nil, errors.New("outbox database and handler are required")
	}
	if err := config.validate(); err != nil {
		return nil, err
	}
	return &Worker{db: db, handler: handler, config: config}, nil
}

// RunOnce claims a bounded batch, commits the claim, and then calls handlers
// outside the transaction. Delivery is at-least-once; consumers must dedupe by
// Event.ID because a process may fail after delivery but before acknowledgement.
func (w *Worker) RunOnce(ctx context.Context) (int, error) {
	events, err := w.claim(ctx)
	if err != nil {
		return 0, err
	}
	processed := 0
	for _, event := range events {
		if err := w.handler.Handle(ctx, event); err != nil {
			if releaseErr := w.release(ctx, event); releaseErr != nil {
				return processed, fmt.Errorf("release failed outbox event: %w", releaseErr)
			}
			processed++
			continue
		}
		if err := w.acknowledge(ctx, event); err != nil {
			return processed, fmt.Errorf("acknowledge outbox event: %w", err)
		}
		processed++
	}
	return processed, nil
}

func (w *Worker) claim(ctx context.Context) ([]Event, error) {
	tx, err := w.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin outbox claim: %w", err)
	}
	defer tx.Rollback(ctx)

	const query = `WITH candidates AS (
		SELECT id FROM mpi_outbox_events
		WHERE published_at IS NULL AND failed_at IS NULL
		  AND available_at <= now()
		  AND (claimed_until IS NULL OR claimed_until < now())
		ORDER BY available_at, occurred_at, id
		FOR UPDATE SKIP LOCKED
		LIMIT $1
	)
	UPDATE mpi_outbox_events AS event
	SET claim_token = gen_random_uuid(),
	    claimed_until = now() + ($2 * interval '1 second'),
	    attempts = event.attempts + 1
	FROM candidates
	WHERE event.id = candidates.id
	RETURNING event.id::text, event.aggregate_type, event.aggregate_id::text,
	          event.event_type, event.payload, event.occurred_at,
	          event.attempts, event.claim_token::text`
	rows, err := tx.Query(ctx, query, w.config.BatchSize, w.config.Lease.Seconds())
	if err != nil {
		return nil, fmt.Errorf("claim outbox events: %w", err)
	}
	events := make([]Event, 0, w.config.BatchSize)
	for rows.Next() {
		var event Event
		if err := rows.Scan(&event.ID, &event.AggregateType, &event.AggregateID,
			&event.EventType, &event.Payload, &event.OccurredAt,
			&event.Attempts, &event.ClaimToken); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan outbox event: %w", err)
		}
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("iterate outbox events: %w", err)
	}
	rows.Close()
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit outbox claim: %w", err)
	}
	return events, nil
}

func (w *Worker) acknowledge(ctx context.Context, event Event) error {
	tag, err := w.db.Exec(ctx, `UPDATE mpi_outbox_events
		SET published_at = now(), claim_token = NULL, claimed_until = NULL, last_error = NULL
		WHERE id = $1 AND claim_token = $2 AND published_at IS NULL`, event.ID, event.ClaimToken)
	if err != nil {
		return fmt.Errorf("mark outbox event published: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return errors.New("outbox claim expired before acknowledgement")
	}
	return nil
}

func (w *Worker) release(ctx context.Context, event Event) error {
	backoff := RetryDelay(event.Attempts, w.config.BaseBackoff, w.config.MaxBackoff)
	_, err := w.db.Exec(ctx, `UPDATE mpi_outbox_events
		SET available_at = now() + ($3 * interval '1 microsecond'),
		    claim_token = NULL, claimed_until = NULL,
		    last_error = 'delivery failed',
		    failed_at = CASE WHEN attempts >= $4 THEN now() ELSE NULL END
		WHERE id = $1 AND claim_token = $2 AND published_at IS NULL`,
		event.ID, event.ClaimToken, backoff.Microseconds(), w.config.MaxAttempts)
	if err != nil {
		return fmt.Errorf("reschedule outbox event: %w", err)
	}
	return nil
}

func RetryDelay(attempt int, base, maximum time.Duration) time.Duration {
	if attempt <= 1 {
		return base
	}
	if base <= 0 || maximum < base {
		return 0
	}
	factor := math.Pow(2, float64(attempt-1))
	if factor >= float64(maximum)/float64(base) {
		return maximum
	}
	delay := time.Duration(float64(base) * factor)
	if delay > maximum {
		return maximum
	}
	return delay
}
