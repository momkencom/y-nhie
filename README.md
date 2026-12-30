# Yemen National Health Information Exchange (Y-NHIE)

**Y-NHIE** is an independently governed national Health Information Exchange for Yemen. It is designed to enable secure, policy-governed discovery and exchange of approved health information across autonomous healthcare institutions.

> **Project status:** foundation / pre-pilot. This repository is not a production health service. National governance, legal authority, implementation guides, security assurance, and institutional onboarding remain prerequisites for real patient data.

## Approved technical direction

- **Architecture:** hybrid HIE; source institutions remain authoritative for their complete clinical records.
- **Backend:** Go, modular monolith first.
- **Database:** PostgreSQL.
- **Interoperability baseline:** HL7 FHIR R4.
- **GNU Health:** separate compatibility adapter; not a core dependency.
- **National MPI:** a core capability, with identifier policy and matching thresholds subject to national governance.
- **Delivery:** GitHub-first, automated CI, testable vertical slices.

## Hybrid data boundary

The national platform is intended to maintain shared national services and explicitly approved shared data: identity resolution, organization/facility/provider registries, consent and policy decisions, audit evidence, terminology, metadata, document references, and selected longitudinal health information.

Participating institutions retain authoritative full records. Detailed source records are retrieved from their institution only when the requesting party, purpose, consent/legal basis, and policy permit it. Original imaging and large document payloads remain at source or approved storage unless national policy explicitly authorizes another arrangement.

## Repository layout

```text
cmd/                 executable entrypoints
internal/platform/   configuration, HTTP server, shared infrastructure
internal/modules/    cohesive business modules
adapters/            external-system compatibility adapters
contracts/           API and interoperability contracts
migrations/          versioned PostgreSQL migrations
docs/                architecture, ADRs, governance, security
deployments/         local and deployment packaging
```

The initial commit establishes the Go API bootstrap and engineering guardrails. Additional modules are introduced as independently testable vertical slices.

## Local development

Requirements: Go 1.27+, Docker Compose.

```bash
cp .env.example .env
set -a && . ./.env && set +a
docker compose up -d postgres
go test ./...
go vet ./...
go run ./cmd/api
```

The API listens on `:8080` by default. The initial endpoints are:
- `GET /healthz` — process liveness.
- `GET /readyz` — bootstrap readiness only; it does **not** assert database, FHIR, or institutional integration readiness.

## Engineering standards

- Idiomatic Go; explicit error handling and context propagation.
- Bounded concurrency, owned goroutine lifetimes, and graceful shutdown.
- No secrets in source control; configuration through environment variables.
- Table-driven tests for behavior and failure paths.
- `gofmt`, `go vet`, unit tests, race detector, and CI on pull requests.
- No real patient data in development fixtures, issues, logs, or test artifacts.

## Governance status

Architecture decisions already approved are recorded in [ADRs](docs/architecture/decisions/README.md). Decisions requiring a national owner, legal mandate, or policy authority are explicitly marked **pending** in [governance decisions](docs/governance/pending-decisions.md). Repository code must not silently turn pending policy into national policy.

## Security

See [SECURITY.md](SECURITY.md). Do not report patient data, credentials, or exploitable details in public issues.

## License

A repository license has not yet been selected. No GNU Health source code is copied into this project. Compatibility work must preserve upstream protocol behavior and licensing provenance; obtain a legal review before incorporating third-party code or assets.
