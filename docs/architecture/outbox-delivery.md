# Transactional Outbox Delivery

## Scope

MPI writes persist an outbox row in the same PostgreSQL transaction as the
identity mutation. This worker supplies delivery mechanics only. It does not
select RabbitMQ, Kafka, a national transport, or a consumer contract.

## Claiming and leases

Workers claim bounded batches in a short transaction using
`FOR UPDATE SKIP LOCKED`. Each claimed row receives a random claim token and
lease deadline. The transaction commits before a handler is invoked, so slow
network delivery does not hold database row locks. Expired leases can be
reclaimed after a process crash. A worker can acknowledge or reschedule only
while its claim token remains current.

## Delivery semantics

Delivery is at-least-once, not exactly-once. A process can deliver an event and
crash before acknowledging it. Every consumer must therefore deduplicate using
the stable outbox event UUID and make its side effects idempotent.

Successful handling sets `published_at`. Failed handling clears the lease and
schedules exponential retry with a configured cap. After the configured
attempt limit, `failed_at` is set and the row is retained for operator review;
it is not silently deleted. The stored error is a fixed generic marker to
avoid persisting exception text that could contain patient data.

## Privacy and integration boundary

Current MPI event payloads contain internal resource IDs and issuer namespace
metadata, not names, dates of birth, or raw identifiers. Handlers must not
log payloads or identifiers. Before enabling an external adapter, define its
authentication, acknowledgement, idempotency, ordering, retention, retry,
dead-letter/replay and data-minimization contract. Per-aggregate ordering is
not guaranteed by this generic worker.
