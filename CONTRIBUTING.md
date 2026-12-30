# Contributing

## Before opening a pull request

- Read the [architecture overview](docs/architecture/overview.md) and accepted ADRs.
- Keep changes inside the owning module and expose narrow interfaces.
- Add table-driven tests for success, validation, authorization, and failure paths as applicable.
- Run `make check`.
- Do not add real patient data, credentials, private keys, or production configuration.
- Update documentation and ADRs when changing an architectural boundary.

## Go standards

- Run `gofmt` on all Go files.
- Propagate `context.Context` through request-scoped work.
- Wrap errors with context and preserve classification with `errors.Is` / `errors.As`.
- Bound goroutine pools and queues; define cancellation and backpressure.
- Use explicit timeouts and graceful shutdown.
- Benchmark before optimizing.

## Pull request scope

Prefer a complete, testable vertical slice over disconnected scaffolding. A PR must state the behavior, data boundary, security implications, migration impact, and how it was tested.

## Governance boundary

Engineering changes cannot approve national policy. If a feature depends on a pending governance decision, document the options and block production activation until the competent authority approves it.
