# MPI HTTP API (initial)

All routes are disabled with HTTP 503 until MPI_API_TOKEN is configured. When enabled, requests require Authorization: Bearer <token>. This is a temporary bootstrap gate, not the final national IAM/RBAC/ABAC model. It does not provide institution- or purpose-scoped access and must not be exposed as a production national identity API.

## Create patient identity
POST /mpi/patients

Accepts minimum identity demographics. birthDate uses YYYY-MM-DD (FHIR date semantics); timestamps are rejected. Returns a platform-internal patient UUID, not a national civil identifier.

## Retrieve patient identity
GET /mpi/patients/{patientID}

Returns the minimum identity record and writes an audit event.

## List patient identifiers
GET /mpi/patients/{patientID}/identifiers

Returns identifier references, issuer namespace, validity dates and normalization profile version. Access is audited.

## Add a scoped identifier
POST /mpi/patients/{patientID}/identifiers

Example request:

~~~json
{
  "system": "urn:example:issuer:local",
  "value": "A-001928",
  "use": "official",
  "assigningOrganizationId": "00000000-0000-4000-8000-000000000001",
  "validFrom": "2024-01-01",
  "validTo": "2025-12-31"
}
~~~

The issuer namespace is mandatory. An optional assigning organization must exist in the Organization Registry. A new namespace receives immutable version-1 exact normalization by default. Exact matching preserves case and internal characters and trims boundary whitespace only. No national identifier format or universal case folding is assumed.

Identifier validity ranges are inclusive. PostgreSQL serializes concurrent writes for the same namespace/value and rejects overlapping validity periods.

## Retire an identifier
POST /mpi/identifiers/{identifierID}/retire

Example request:

~~~json
{ "validTo": "2026-12-31" }
~~~

The end date is inclusive. A retired identifier cannot be retired again. A date before validFrom is rejected.

## Resolve an exact identifier
GET /mpi/identifiers/resolve?system=urn%3Aexample%3Aissuer%3Alocal&value=A-001928

Resolution is exact, namespace-scoped and date-valid. It is not demographic search and does not perform probabilistic matching. Success and not-found outcomes are audited without storing the raw identifier value.

## Persistence guarantees
Patient creation and identifier add/retire operations write audit and outbox events in the same PostgreSQL transaction as the identity change. Patient reads, identifier listing and resolution attempts are also audited. Audit rows are append-only at the database layer.

Outbox payloads contain resource IDs and issuer namespace only, never patient names, birth dates or raw identifier values. The outbox is durable; delivery/consumer processing is not yet enabled.

## Status codes
- 200: retrieved, listed, resolved or retired.
- 201: created.
- 400: malformed request.
- 401: missing/invalid bootstrap bearer token.
- 404: patient or identifier not found.
- 409: identifier conflict, overlapping validity or already retired.
- 413: request body exceeds 1 MiB.
- 422: validation failure.
- 503: MPI token is not configured.

## Operational restrictions
Use synthetic data only. Before production, replace the bootstrap token with national IAM, enforce actor identity, institution and purpose-of-use scopes, add rate limits and operational controls, review retention and privacy policy, and restrict identifier resolution to authorized workflows. Do not enable automated matching or merging before national governance approval.
