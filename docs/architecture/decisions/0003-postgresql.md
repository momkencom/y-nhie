# ADR-0003: PostgreSQL Primary Database

- Status: Accepted

## Decision

Use PostgreSQL as the primary relational database for national registries, exchange metadata, policy evidence, audit references, and durable messaging.

## Consequences

- Schema changes must be versioned and reviewed.
- Enforce constraints and indexes at the database boundary.
- JSONB may be used for selected FHIR payload storage only with explicit indexing, versioning, and validation strategy.
- Database access must use parameterized queries and bounded connection pools.
