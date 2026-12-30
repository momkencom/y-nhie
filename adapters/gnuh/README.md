# GNU Health compatibility adapter

This adapter is an integration boundary for GNU Health Federation / Thalamus compatibility. It is not the national HIE core and does not define Y-NHIE's canonical domain model.

Before implementation:
1. Inspect the exact GNU Health Federation source and supported versions.
2. Document message envelope, node identity, queue persistence, retry, ordering, acknowledgement, and replay semantics from source evidence.
3. Build versioned protocol fixtures and compatibility tests.
4. Map external identities and resources through explicit adapter contracts.
5. Preserve upstream licensing and file-level provenance; do not copy upstream implementation code without legal review.

The Thalamus REST API audit has identified endpoint and access-control behavior that must be covered by compatibility tests. The federation queue/relay protocol audit remains outstanding.
