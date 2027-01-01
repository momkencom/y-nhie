# National Master Patient Index (MPI)

## Purpose and boundaries
The National MPI assigns a platform-internal patient UUID and resolves identity references across participating institutions. It is an identity service, not a national clinical record. Institutions remain authoritative for their local patient records. The platform UUID is a technical identifier, not a public or civil identifier.

The MPI stores minimum demographics and identifier references. Every identifier is scoped by an issuer namespace. The design does not assume a Yemeni civil number, health number, or universal national identifier.

## Identity and issuer profiles
Each issuer namespace has a versioned normalization profile. The initial profile is immutable version 1 with the conservative exact rule: preserve case and internal characters, trimming boundary whitespace only. New rules require issuer-specific evidence, compatibility analysis, collision review, migration/reindex planning and governance approval. No global uppercase, punctuation stripping or Arabic/Latin transliteration is applied.

An identifier carries the profile version used when it was stored. Resolution only compares against the active profile version. A profile change therefore requires a controlled migration before activation; simply switching the active version would make older identifiers temporarily unresolvable.

## Core entities
- Patient: minimum demographics and lifecycle status.
- PatientIdentifier: namespace-scoped identifier, issuer/assigner, use, validity and normalization profile version.
- PatientMatchCandidate: candidate pair, method, optional score, evidence and review state.
- PatientMergeHistory: append-only record of approved identity consolidation.

## Matching pipeline
1. Resolve exact identifiers only within the same namespace and validity dates.
2. Generate candidates using governed, configurable blocking keys.
3. Calculate explainable comparison features; persist method/version and evidence without exposing sensitive values in logs.
4. Send candidates to authorized human review.
5. Record confirm/reject decisions and reviewer attribution.
6. Execute merges only through a separately authorized transactional workflow preserving identifiers, provenance and audit trail.

No match threshold, identifier format, demographic weighting, or automatic merge behavior is established. No probabilistic matching or automatic merge endpoint is exposed.

## Registry integration
Assigning organizations are foreign-key constrained to the national Organization Registry. The API returns not-found for an unknown assigning organization and never creates registry entries implicitly. Facilities remain children of their registered organizations.

## Audit and event delivery
Patient create/read, identifier create/list/resolve/retire operations create audit events. Mutation audit rows are committed in the same transaction as the change. Audit metadata excludes patient names, birth dates and raw identifier values. The bootstrap actor is explicitly marked as such and is not a substitute for attributable national IAM identities.

Patient and identifier mutations also create transactional outbox rows. The outbox is durable and contains only resource IDs and issuer namespace metadata; no delivery worker is active yet. Consumers must be idempotent and use the outbox event ID as their deduplication key.

## Lifecycle and merge safety
Lifecycle states are active, inactive, deceased and merged. A merged patient points to a surviving patient; source records are retained. Merge operations must prevent cycles, serialize conflicting merges, preserve identifiers and references, and emit audit/outbox events transactionally. Merges must not silently rewrite source clinical records. A governed compensating workflow must support correction/unmerge.

## Privacy and security
Demographics and identifiers are sensitive personal data. Access must be purpose-bound, least-privilege, institution-scoped where applicable, and audited. Search must minimize disclosure and prevent bulk enumeration. Logs and telemetry must never contain raw identifiers, names, dates of birth or match evidence. Encryption, lawful basis, retention, data residency, patient rights and emergency access require national policy before real patient data is used.

## Pending governance
National identity authority and namespaces; Arabic/Latin name normalization; matching algorithm and validation corpus; thresholds and human review; create/correct/link/merge/unmerge authority; legal basis and retention; and issuer trust. Until approved, matching remains review-only.
