# FHIR R4 Patient API

The API exposes a read-only FHIR R4 Patient view over the National MPI. It is a compatibility representation of identity data, not a national clinical record. Requests use the same temporary MPI bootstrap bearer token and are disabled when MPI_API_TOKEN is unset.

## Capability statement
GET /fhir/metadata

Returns a CapabilityStatement identifying FHIR version 4.0.1 and advertising only the implemented Patient read and search-type interactions and the identifier token search parameter.

## Read
GET /fhir/Patient/{id}

Returns a FHIR Patient resource with:
- Logical id from the platform MPI UUID.
- active derived from the MPI lifecycle status.
- name from the MPI given, middle and family name fields.
- birthDate as the FHIR date-only value.
- gender only when the stored administrative code is one of male, female, other or unknown.
- identifier entries with system, value, use, period and assigning Organization reference where present.
- deceasedBoolean for records whose MPI status is deceased.

## Search by identifier
GET /fhir/Patient?identifier={system}|{value}

Returns a Bundle of type searchset with one matching Patient entry, or an empty searchset Bundle with total=0 when there is no match. Both namespace and value are required. Search delegates to the MPI exact, date-valid resolver; no demographic matching is performed.

## Error responses
Errors are returned as FHIR OperationOutcome resources with the corresponding HTTP status and issue severity/code/diagnostics.

## Scope and conformance limits
This initial endpoint is read-only. Patient create/update, conditional create, history, paging, includes, terminology validation, full CapabilityStatement conformance, and national profiles are not implemented. No national canonical URL or Yemen Implementation Guide is asserted. The API uses the approved FHIR R4 baseline but must pass formal R4 conformance validation before being described as a complete FHIR server.

Use synthetic data only. Replace bootstrap authentication with national IAM and purpose-/organization-scoped authorization before production exposure.
