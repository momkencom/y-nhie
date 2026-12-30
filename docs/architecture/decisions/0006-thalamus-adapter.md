# ADR-0006: GNU Health Thalamus Compatibility Adapter

- Status: Accepted

## Decision

Implement GNU Health Thalamus compatibility as an isolated adapter. It must not become the HIE core or dictate the national data model.

## Consequences

- Audit the actual GNU Health Federation queue and message protocol before implementing relay behavior.
- Maintain protocol fixtures and compatibility tests.
- Preserve upstream licensing and file-level provenance; do not copy source code without legal review.
