<div align="center">

# Tiaki

**Read-only AWS technical readiness scanner for selected NZISM & PSR information-security controls**

*Tiaki* — Māori: *to guard, protect, watch over.*

[![CI](https://github.com/amjad489/tiaki/actions/workflows/ci.yml/badge.svg)](https://github.com/amjad489/tiaki/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/amjad489/tiaki)](https://goreportcard.com/report/github.com/amjad489/tiaki)
[![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/go-1.24%2B-00ADD8.svg)](go.mod)

</div>

---

> [!IMPORTANT]
> **Tiaki produces a _readiness assessment_, not a _compliance certification._**
> Automated AWS checks cannot verify policies, staff practices, data classification,
> physical security, or legal compliance. Tiaki tells you whether specific **technical**
> controls are configured — it is one input into a wider assurance process, interpreted
> alongside a qualified assessor. See [Scope & limitations](#-scope--limitations).

## What it does

Tiaki connects to an AWS account using **read-only** credentials and evaluates a curated set
of technical controls drawn from the **New Zealand Information Security Manual (NZISM)** and the
**Protective Security Requirements (PSR)**. It produces a structured report in **JSON, terminal,
or HTML** form. Every finding states its evidence, remediation, mapped control, and — crucially —
**what the automated check cannot verify**.

- 🔒 **Read-only, credential-free.** No mutating API calls; no credentials are ever stored. Tiaki
  uses the standard AWS credential chain (env / shared config / SSO / IMDS).
- 📦 **Single static binary.** No runtime to install — drop it into any shell or CI pipeline.
- 🧾 **Versioned control mappings.** Each report records the exact NZISM/PSR mapping revision used.
- 🧪 **Honest by design.** Errored checks are never counted as passes; every finding carries an
  explicit limitation and false-positive note.

## Quick start

```bash
# Build from source (Go 1.24+)
git clone https://github.com/amjad489/tiaki.git
cd tiaki
make build            # produces ./bin/tiaki

# Configure read-only AWS credentials the usual way, then:
./bin/tiaki scan --region ap-southeast-2 --format terminal
./bin/tiaki scan --region ap-southeast-2 --format json  --output report.json
./bin/tiaki scan --region ap-southeast-2 --format html  --output report.html

# Inspect the control catalog / mappings
./bin/tiaki controls
./bin/tiaki controls --validate    # CI guard: every check maps to a known control
```

See a fully rendered example without touching AWS: [`examples/sample-report.json`](examples/sample-report.json)
and [`examples/sample-report.html`](examples/sample-report.html) (synthetic data — account `000000000000`).

## Least-privilege IAM

Tiaki needs only read/describe/list permissions. Attach the AWS-managed **`SecurityAudit`** policy,
or the tighter custom policy in [`docs/iam-policy.json`](docs/iam-policy.json). Nothing Tiaki calls
can modify your account.

## What it checks (MVP)

| Check ID | Area | Severity | Maps to |
|---|---|---|---|
| `iam-root-mfa` | Root account MFA enabled | Critical | NZISM-16.6, PSR-INFOSEC-4 |
| `iam-root-access-keys` | No root access keys | Critical | NZISM-16.3, PSR-INFOSEC-4 |
| `iam-access-key-age` | IAM keys rotated ≤ 90 days | Medium | NZISM-16.1, PSR-INFOSEC-4 |
| `iam-password-policy` | Password policy ≥ 14 chars | Medium | NZISM-16.1, PSR-INFOSEC-4 |
| `s3-public-access-block` | Buckets block public access | High | NZISM-18.1, PSR-INFOSEC-1 |
| `s3-default-encryption` | Buckets encrypted at rest | Medium | NZISM-17.1, PSR-INFOSEC-2 |
| `ec2-ebs-default-encryption` | EBS encryption-by-default | Medium | NZISM-17.1, PSR-INFOSEC-2 |
| `ec2-sg-open-sensitive-ports` | No sensitive ports open to `0.0.0.0/0` | High | NZISM-18.4, PSR-INFOSEC-2 |
| `cloudtrail-multi-region` | Multi-region trail logging | High | NZISM-23.1, PSR-INFOSEC-2 |
| `guardduty-enabled` | GuardDuty threat detection on | Medium | NZISM-23.1, PSR-GOV-5 |

The full check reference lives in [`docs/checks.md`](docs/checks.md). Planned checks (AWS Config,
Security Hub, RDS/backups, VPC Flow Logs, KMS rotation, CloudWatch retention, Secrets Manager,
multi-account governance) are tracked in [`docs/roadmap.md`](docs/roadmap.md) — Tiaki does **not**
silently claim coverage it does not have.

## Finding anatomy

Every finding reports exactly these fields:

```
Finding            Root account has MFA enabled
Severity           CRITICAL
Status             FAIL
Affected resource  account:123456789012
Observed evidence  IAM account summary reports AccountMFAEnabled=0
Recommended fix    Register a hardware/virtual MFA device on the root user
Relevant control   NZISM-16.6, PSR-INFOSEC-4
Automated limit    Detects MFA registration only; cannot verify the device is
                   held securely or that root login is genuinely avoided
```

## 🧭 Scope & limitations

Tiaki assesses **technical AWS configuration only**. It **cannot** assess:

- Written policies, procedures, or staff security practices
- Data classification and handling decisions
- Physical and personnel security (PSR PERSEC/PHYSEC domains)
- Legal or regulatory compliance (e.g. the Privacy Act 2020)
- The *correctness* of an architecture for its risk context

Control mappings are **indicative**, not authoritative legal interpretations, and are **versioned**
(`nzism-psr-map-x.y.z`) so historic reports remain reproducible. A `PASS` means a specific technical
setting was observed — not that the underlying control objective is fully met. Treat Tiaki output as
**evidence to review**, never as sign-off.

## Documentation

Full documentation lives in [`docs/`](docs/index.md). Highlights:

**Guides**
- [Documentation index](docs/index.md) — start here
- [Getting started](docs/getting-started.md) — install and run your first scan
- [Usage & CLI reference](docs/usage.md) — every command, flag, exit code, and CI integration
- [Configuration](docs/configuration.md) — credentials, profiles, regions, thresholds
- [Interpreting reports](docs/interpreting-reports.md) — what PASS / FAIL / ERROR really mean

**Reference**
- [Architecture](docs/architecture.md) — design, data flow, and diagram
- [Check reference](docs/checks.md) — every check, its logic, and its limitations
- [Output schema](docs/output-schema.md) — the JSON report, field by field
- [NZISM/PSR mapping](docs/nzism-psr-mapping.md) — control mappings and versioning
- [IAM policy](docs/iam-policy.json) — least-privilege read-only permissions
- [FAQ](docs/faq.md) · [Roadmap](docs/roadmap.md)

**Project**
- [Development](docs/development.md) · [Release process](docs/release.md)
- [Contributing](CONTRIBUTING.md) — how to add a check
- [Security policy](SECURITY.md) — responsible disclosure · [Support](SUPPORT.md) · [Maintainers](MAINTAINERS.md)

## Contributing

New checks are welcome — each is a single self-registering file. See [CONTRIBUTING.md](CONTRIBUTING.md).

## Licence

Licensed under the [Apache License 2.0](LICENSE). Tiaki is an independent open-source project and is
**not affiliated with, endorsed by, or an official product of** the New Zealand Government, the GCSB,
or the PSR. "NZISM" and "PSR" refer to publicly published frameworks and are used here descriptively.
