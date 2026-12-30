## Summary

Describe the complete behavior delivered.

## Architecture and data boundary

- [ ] Module ownership and contracts are clear.
- [ ] Source-of-truth and data-sharing implications are documented.
- [ ] No pending national policy has been assumed as approved.

## Security and privacy

- [ ] No real patient data, secrets, or credentials are included.
- [ ] Authorization and audit implications are addressed.
- [ ] Logs and errors do not expose sensitive data.

## Verification

- [ ] `gofmt` applied.
- [ ] `go vet ./...` passed.
- [ ] `go test -race ./...` passed.
- [ ] Migration and integration tests added where relevant.

## Operational impact

Describe configuration, migrations, observability, rollout, and rollback considerations.
