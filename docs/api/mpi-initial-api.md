# MPI HTTP API (initial)

All routes are disabled with HTTP 503 until `MPI_API_TOKEN` is configured. When enabled, requests require `Authorization: Bearer <token>`. This is a temporary bootstrap gate, not the final national IAM/RBAC/ABAC model.

## Create patient identity
`POST /mpi/patients`

Request:
```json
{
  "givenName": "Amina",
  "middleName": "Hassan",
  "familyName": "Saleh",
  "birthDate": "1992-04-17T00:00:00Z",
  "administrativeGenderCode": "female"
}
```

Returns the platform patient UUID and minimal identity attributes. This operation does not create a clinical record.

## Retrieve patient identity
`GET /mpi/patients/{patientID}`

Returns the minimal identity record for an authorized caller.

## Add a scoped identifier
`POST /mpi/patients/{patientID}/identifiers`

Request:
```json
{
  "system": "urn:example:issuer:local",
  "value": "A-001928",
  "use": "official"
}
```

The system value is mandatory and scopes uniqueness. The example namespace is illustrative only, not a national identifier namespace.

## Resolve an exact identifier
`GET /mpi/identifiers/resolve?system=urn%3Aexample%3Aissuer%3Alocal&value=A-001928`

Returns an active patient identity only when an active, non-expired identifier matches exactly after conservative whitespace/case normalization. This is not demographic search and does not perform probabilistic matching.

## Status codes
- 201: created.
- 200: retrieved/resolved.
- 400: malformed request or identifier.
- 401: missing/invalid bearer token.
- 404: patient/identifier not found.
- 409: identifier already assigned in the namespace.
- 422: validation failure.
- 503: MPI token is not configured.

## Operational restrictions
Do not use real patient data in development or CI. Before production use, replace the bootstrap token with the platform IAM, enforce purpose and organization scopes, add audit events and rate limits, and complete privacy/legal review. Exact identifier resolution is sensitive and must not be exposed as an unrestricted public lookup.
