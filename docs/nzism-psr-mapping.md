# NZISM & PSR control mapping

Tiaki maps each technical check to one or more controls from:

- the **New Zealand Information Security Manual (NZISM)** — the technical standard for protecting
  New Zealand government information, published by the GCSB; and
- the **Protective Security Requirements (PSR)** — the broader governance and protective-security
  framework.

## These mappings are *indicative*

> [!IMPORTANT]
> The mappings express which control a technical check is **relevant to**, to help you assemble
> evidence. They are **not** an authoritative legal interpretation, and a PASS does not certify that
> the mapped control's objective is fully met. Interpret mappings alongside a qualified assessor.

A single automated check usually touches only *part* of a control's intent. For example,
`iam-root-mfa` is relevant to NZISM's multi-factor authentication guidance, but the control's full
intent (device type, secure custody, avoidance of root login in practice) extends well beyond what
any API call can observe.

## Versioning

The whole mapping set is versioned by the `CatalogVersion` constant, currently:

```
nzism-psr-map-0.1.0
```

- The version is embedded in the binary (`tiaki version`) and stamped into **every report**
  (`catalog_version`), so results are reproducible and a reader always knows which revision produced
  them.
- **Any** change to a mapping — adding a control, changing which control a check points to, editing a
  title/section/URL — bumps this version and is recorded in the [changelog](../CHANGELOG.md).
- Because mappings are versioned separately from the tool, a historic report remains interpretable
  even after the catalog evolves.

## Current catalog

Run `tiaki controls` for the live list. As of `nzism-psr-map-0.1.0`:

### NZISM

| ID | Title | Section |
|---|---|---|
| `NZISM-6.4` | Business Continuity and Backups | Ch. 6 — Information Security Monitoring |
| `NZISM-16.1` | Identification, Authentication and Passwords | Ch. 16 — Access Control and Passwords |
| `NZISM-16.3` | Privileged Access Management | Ch. 16 — Access Control and Passwords |
| `NZISM-16.6` | Multi-factor Authentication | Ch. 16 — Access Control and Passwords |
| `NZISM-17.1` | Cryptographic Fundamentals | Ch. 17 — Cryptography |
| `NZISM-17.9` | Cryptographic Key Management | Ch. 17 — Cryptography |
| `NZISM-18.1` | Network Security and Segmentation | Ch. 18 — Network Security |
| `NZISM-18.4` | Network Perimeter and Gateway Controls | Ch. 18 — Network Security |
| `NZISM-23.1` | Event Logging and Auditing | Ch. 23 — Monitoring and Audit |
| `NZISM-23.5` | Log Retention and Protection | Ch. 23 — Monitoring and Audit |

### PSR

| ID | Title | Section |
|---|---|---|
| `PSR-INFOSEC-1` | Understand what you need to protect | INFOSEC |
| `PSR-INFOSEC-2` | Design your information security | INFOSEC |
| `PSR-INFOSEC-4` | Manage access to information and systems | INFOSEC |
| `PSR-GOV-5` | Assurance and continuous improvement | GOVSEC |

> The `NZISM-*` IDs are **section/chapter references** to orient a reader toward the relevant
> guidance — they are not verbatim NZISM control (CID) numbers. Always consult the published NZISM
> and PSR for authoritative control text.

## Check → control mapping

| Check | Controls |
|---|---|
| `iam-root-mfa` | NZISM-16.6, PSR-INFOSEC-4 |
| `iam-root-access-keys` | NZISM-16.3, PSR-INFOSEC-4 |
| `iam-access-key-age` | NZISM-16.1, PSR-INFOSEC-4 |
| `iam-password-policy` | NZISM-16.1, PSR-INFOSEC-4 |
| `s3-public-access-block` | NZISM-18.1, PSR-INFOSEC-1 |
| `s3-default-encryption` | NZISM-17.1, PSR-INFOSEC-2 |
| `ec2-ebs-default-encryption` | NZISM-17.1, PSR-INFOSEC-2 |
| `ec2-sg-open-sensitive-ports` | NZISM-18.4, PSR-INFOSEC-2 |
| `cloudtrail-multi-region` | NZISM-23.1, PSR-INFOSEC-2 |
| `guardduty-enabled` | NZISM-23.1, PSR-GOV-5 |

## Integrity guard

CI runs `tiaki controls --validate`, which fails the build if any check references a control ID that
is not in the catalog. This guarantees a typo can never silently drop a mapping from a report — a
check either maps to a real, catalogued control or the build goes red.

## Sources

- NZISM: <https://nzism.gcsb.govt.nz/>
- PSR — Information security: <https://www.protectivesecurity.govt.nz/policy/information-security>
- PSR — Framework: <https://www.protectivesecurity.govt.nz/about/framework>

## Disclaimer

Tiaki is an independent open-source project and is **not affiliated with, endorsed by, or an
official product of** the New Zealand Government, the GCSB, or the PSR programme. "NZISM" and "PSR"
refer to publicly published frameworks and are used here descriptively.
