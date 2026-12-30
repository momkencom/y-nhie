# ADR-0002: Go Backend

- Status: Accepted

## Decision

Use Go for the backend and integration services. Prefer explicit interfaces, context propagation, bounded concurrency, structured errors, graceful shutdown, and table-driven tests. Apply the Ant-Golang Pro engineering workflow.

## Consequences

- Keep domain modules cohesive and avoid premature abstraction.
- Benchmark before performance tuning.
- Run formatting, vet, unit tests, and race-sensitive tests in CI.
