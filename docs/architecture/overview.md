# Y-NHIE Architecture Overview

## Context and boundary

Y-NHIE is a national exchange platform, not a national replacement HIS/EHR. Each participating institution remains the authoritative system for its full clinical record. The national platform coordinates identity, discovery, trust, policy, exchange, and a deliberately limited shared longitudinal record.

## Logical capabilities

- Identity and access management
- Organization, facility, practitioner, and practitioner-role registries
- Master Patient Index (MPI) and patient identity resolution
- Consent and policy decision services
- FHIR R4 API and national implementation-guide boundary
- Shared Health Record and document registry
- Terminology and code-system mappings
- Interoperability adapters (FHIR, HL7 v2, GNU Health Thalamus)
- Institution/node registry, trust, and federation
- Durable inbox/outbox, idempotency, delivery attempts, and audit
- Authorized aggregate analytics

These are logical modules inside a modular monolith initially. Extraction into independently deployed services requires measured scaling, isolation, or operational evidence.

## Hybrid data placement

| Data class | National platform | Source institution |
|---|---|---|
| Patient identity and matching references | MPI identifiers, links, candidate decisions and merge history | Local identifiers and source demographics |
| Organizations and providers | National registries and identifiers | Local rosters and operational records |
| Clinical records | Only approved shared resources and summaries | Full authoritative clinical record |
| Documents and imaging | Metadata, references, and explicitly approved shared objects | Original payloads by default |
| Consent, policy and audit | National decisions and exchange evidence | Local consent evidence and local access logs as required |
| Terminology | Nationally governed value sets and mappings | Local mappings pending harmonization |

The table describes the approved architectural direction, not a final national retention or legal policy.

## Request path (target)

1. Authenticate the requesting user, institution, and system node.
2. Resolve the patient through the MPI without treating a match score as a final identity decision.
3. Evaluate purpose, consent/legal basis, role, organization, emergency exception, and requested data scope.
4. Discover approved shared resources and source institutions.
5. Retrieve source records only from authorized institutions over authenticated channels.
6. Return a minimized, provenance-bearing FHIR response.
7. Record the decision and exchange evidence in tamper-evident audit storage.

This is a target flow, not an implemented feature in the current bootstrap.

## Technology direction

- Go modular monolith; standard HTTP server initially, explicit transport contracts.
- PostgreSQL as the primary relational store.
- HL7 FHIR R4 as the interoperability baseline.
- Versioned SQL migrations and repository-owned query contracts.
- Structured logs, correlation identifiers, metrics and traces.
- Object storage only for approved shared payloads; avoid copying source blobs by default.

## Security principles

- Deny by default; enforce authorization server-side for every request.
- No patient data in logs, traces, metrics labels, public issues, or fixtures.
- Minimize and purpose-limit data exchange.
- Encrypt transport and sensitive stored data; manage keys outside the repository.
- Separate user, organization, institution-node, and service identities.
- Require auditable emergency-access workflows.
- Apply bounded request sizes, timeouts, rate limits, and concurrency.
- Treat all external payloads as untrusted and validate against versioned contracts.
