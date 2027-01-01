# PostgreSQL migrations

Migrations are applied in ascending, immutable versions with goose. CI applies the complete migration chain against PostgreSQL 17 before running Go tests.

Current schema:
- 000002_registry.sql: Organizations and Facilities.
- 000003_mpi.sql: Patient identities, issuer-scoped identifiers, match candidates and merge history.
- 000004_mpi_operations.sql: Versioned identifier profiles, non-overlapping identifier validity, append-only MPI audit events and transactional outbox.

Rules:
- Never edit a migration after it has been applied to a shared environment.
- Include rollback behavior where safe; document irreversible transformations.
- Prefer additive expand/contract changes for rolling deployments.
- Add foreign keys, uniqueness and exclusion/overlap guarantees deliberately.
- Do not add national patient identifiers, consent defaults, retention rules or clinical data categories until approved by governance.
- Integration tests use synthetic records only and must run against the supported PostgreSQL major version.
- Audit events are append-only at the database layer. Outbox delivery is asynchronous and must be idempotent.
