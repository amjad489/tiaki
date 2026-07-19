# Roadmap

Tiaki deliberately ships a focused MVP and is explicit about what it does **not** yet cover, so a
report is never mistaken for exhaustive. This page tracks planned work.

## Planned checks

These appear in the project brief and are intended additions. Each will follow the same pattern:
narrow `awsx` interface, self-registering check, versioned control mapping, mocked test.

| Area | Planned check(s) | Likely controls |
|---|---|---|
| Governance | AWS Config recorder enabled & recording | NZISM-6.4, PSR-GOV-5 |
| Governance | Security Hub enabled with standards | NZISM-6.4, PSR-GOV-5 |
| Databases | RDS encryption at rest | NZISM-17.1 |
| Databases | Publicly accessible RDS/Redshift instances | NZISM-18.4 |
| Resilience | Backup plans & retention (AWS Backup / RDS snapshots) | NZISM-6.4 |
| Network | VPC Flow Logs enabled per VPC | NZISM-23.1 |
| Cryptography | KMS customer-managed key rotation | NZISM-17.9 |
| Logging | CloudWatch Logs group retention configured | NZISM-23.5 |
| Secrets | Secrets Manager in use / no plaintext secrets in env | NZISM-17.1 |
| Multi-account | Organizations, delegated admin, SCP guardrails | PSR-GOV-5 |

## Planned capabilities

- **Multi-region scanning** in one run (regional services currently assessed per configured region).
- **Configurable thresholds** (e.g. access-key max age) via a config file / flags.
- **Baseline diffing** — compare two reports to show drift over time.
- **Signed release binaries** and Homebrew tap.
- **SARIF output** for code-scanning-style ingestion.

## Explicitly out of scope (for now)

The following require substantial **non-technical** evidence and careful interpretation, and would be
misleading to automate as pass/fail:

- **Privacy Act 2020** obligations.
- **Health-sector** (HISO) requirements.
- Full PSR **PERSEC / PHYSEC / GOVSEC** domains beyond what a technical control can evidence.

Future *profiles* may add relevant technical sub-checks for these, always framed as readiness inputs —
never as certification.
