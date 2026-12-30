# PostgreSQL migrations

Database migrations are applied in ascending, immutable versions. The project will use a reviewed migration runner (planned: goose) once the database module is introduced.

Rules:
- Never edit a migration after it has been applied to a shared environment.
- Include both forward and rollback behavior where rollback is safe; document irreversible data transformations.
- Prefer additive expand/contract changes for rolling deployments.
- Add foreign keys, uniqueness constraints, and indexes deliberately.
- Do not add national patient identifiers, consent defaults, retention rules, or clinical data categories until approved by governance.
- CI and integration tests must validate migrations against the supported PostgreSQL major version.

No schema is initialized by this bootstrap yet.
