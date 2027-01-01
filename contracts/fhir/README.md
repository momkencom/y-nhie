# FHIR contracts

HL7 FHIR R4 is the approved interoperability baseline.

Current implementation:
- A minimal instance CapabilityStatement at /fhir/metadata.
- Read-only Patient resource projection over National MPI.
- Read by logical ID.
- Exact identifier search returning a searchset Bundle, including an empty Bundle for no match.
- OperationOutcome error responses.
- Synthetic-data handler and mapping tests.

The directory will contain:
- Complete CapabilityStatement and server interaction contracts.
- Versioned StructureDefinitions and profiles once authorized.
- ValueSet and CodeSystem bindings.
- Example Bundles and conformance fixtures using synthetic data only.
- Validation and compatibility test suites.

No Yemen national canonical base, profile set, identifier system, or mandatory terminology binding is defined here yet. Those require a formally approved National Implementation Guide. The current Patient API is an initial R4-compatible read surface, not a complete FHIR server or validated National Implementation Guide.
