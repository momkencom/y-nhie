# ADR-0001: Hybrid HIE Data Architecture

- Status: Accepted
- Scope: project architecture
- Authority note: does not define national legal authority or retention policy.

## Decision

Participating institutions retain their complete authoritative clinical records. The national platform maintains shared national services and only the clinical data categories explicitly approved for national sharing. It maintains the MPI, registries, consent and policy services, audit, terminology, shared-resource metadata, document references, and an approved shared longitudinal record. Detailed source records are retrieved from the institution when authorized and needed.

## Consequences

- The platform is not a centralized replacement EHR.
- Source availability and authenticated retrieval become explicit operational dependencies.
- Shared data must carry provenance, source, version, and policy context.
- National retention, hosting, and legal basis remain governance decisions.
