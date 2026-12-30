# ADR-0004: Modular Monolith First

- Status: Accepted

## Decision

Begin with a modular monolith. Define explicit module ownership and internal contracts; deploy separate API and worker processes from the same codebase when needed. Do not split into network microservices without evidence.

## Consequences

- Domain boundaries must remain visible in package layout.
- Cross-module access should use narrow interfaces or application services.
- A future service extraction must preserve contracts and data ownership.
