# National Master Patient Index (MPI)

## Purpose and boundaries
The National MPI assigns a platform-internal patient UUID and resolves identity references across participating institutions. It is an identity service, not a national clinical record. Institutions remain authoritative for their local patient records. The platform UUID is a technical identifier, not a public or civil identifier.

The MPI stores minimum demographics and identifier references needed for identity resolution. Every identifier is scoped by an identifier-system URI or namespace. The design does not assume a Yemeni civil number, health number, or any universal national identifier exists.

## Core entities
- Patient: minimal demographic identity and lifecycle status.
- PatientIdentifier: namespace-scoped identifier, issuer/assigner, use and validity.
- PatientMatchCandidate: candidate pair, method, optional score, evidence and review state.
- PatientMergeHistory: append-only record of approved identity consolidation.

## Matching pipeline
1. Normalize incoming values using a versioned, locale-aware profile.
2. Resolve exact identifiers only within the same namespace and validity rules.
3. Generate candidates using configurable blocking keys.
4. Calculate explainable comparison features; persist method/version and evidence without exposing sensitive values in logs.
5. Send candidates to authorized human review.
6. Record confirm/reject decisions and reviewer attribution.
7. Execute merges only through a separately authorized transactional workflow preserving identifiers, provenance and audit trail.

No match threshold, identifier format, demographic weighting, or automatic merge behavior is established here.

## Lifecycle and merge safety
Lifecycle states are active, inactive, deceased and merged. A merged patient points to a surviving patient; source records are retained. Merge operations must prevent cycles, serialize conflicting merges, preserve identifiers and references, and emit audit/outbox events transactionally. Merges must not silently rewrite source clinical records. A governed compensating workflow must support correction/unmerge.

## Privacy and security
Demographics and identifiers are sensitive personal data. Access must be purpose-bound, least-privilege, institution-scoped where applicable, and audited. Search must minimize disclosure and prevent bulk enumeration. Logs and telemetry must never contain raw identifiers, names, dates of birth, or match evidence. Encryption, lawful basis, retention, data residency, patient rights and emergency access require national policy before real patient data is used.

## Planned API
Register identity; add namespace-scoped identifier; resolve by authorized identifier or limited demographic query; review candidates; confirm/reject; and merge through an audited command. The initial migration does not expose public MPI endpoints. Authorization, audit, concurrency controls and conformance tests are prerequisites.

## Pending governance
National identity authority and namespaces; Arabic/Latin name normalization; matching algorithm and validation corpus; thresholds and human review; create/correct/link/merge/unmerge authority; legal basis and retention; and issuer trust. Until approved, matching remains review-only.
