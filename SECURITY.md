# Security Policy

## Scope

This repository is an early-stage software foundation and is not approved for production patient data.

## Reporting

Do not open public issues containing patient data, credentials, access tokens, private keys, or exploitable details. Report suspected vulnerabilities privately to repository maintainers through GitHub's private vulnerability reporting feature when enabled, or through the organization's designated security contact.

## Data handling

- Never commit real or synthetic-looking identifiable patient records.
- Do not include PHI/PII in logs, traces, metrics labels, crash reports, or CI artifacts.
- Use synthetic fixtures that cannot be confused with real persons.
- Revoke exposed credentials immediately and rotate dependent secrets.
- Treat integration endpoints and incoming payloads as untrusted.

## Deployment warning

Do not connect this bootstrap to live institutions or production health data. A formal threat model, penetration test, operational security controls, and governance approvals are required first.
