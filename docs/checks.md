# Check reference

Every Tiaki check is read-only and produces `finding.Finding` records. This page documents each
check's logic, the statuses it can emit, and — most importantly — what it **cannot** verify.

Statuses: **PASS** (setting observed), **FAIL** (setting absent/weak), **WARN** (defensible but
risky), **ERROR** (could not assess — never a pass), **INFO** (no judgement).

---

## Identity & Access Management

### `iam-root-mfa` — Root account has MFA enabled · Critical
Reads the IAM account summary; passes when `AccountMFAEnabled == 1`.
**Limitation:** detects MFA *registration* only — not whether the device is hardware-based, held
securely, or whether root login is genuinely avoided in day-to-day operations.

### `iam-root-access-keys` — No active root access keys · Critical
Reads the IAM account summary; passes when `AccountAccessKeysPresent == 0`.
**Limitation:** reports key *presence* only — not whether an existing key was used or leaked.

### `iam-access-key-age` — IAM keys rotated within policy · Medium
Lists users and their access keys; fails any **active** key older than **90 days** (by creation date).
**Limitation:** creation-date only — does not consider last-used time or whether the key is required.
**False positive:** a tightly-scoped, documented long-lived key may be an accepted exception.

### `iam-password-policy` — Password policy meets baseline · Medium
Passes when the IAM account password policy requires ≥ 14 characters.
**Limitation:** account-wide IAM policy only — federated/SSO identities are governed by the external IdP.
**False positive:** accounts using IAM Identity Center exclusively may legitimately have no IAM policy.

## Storage & Encryption

### `s3-public-access-block` — Buckets block public access · High
Per bucket, passes only when **all four** Block Public Access settings are enabled.
**Limitation:** bucket-level PAB only — does not resolve *effective* exposure across account settings,
bucket policies, ACLs, and Access Points combined.
**False positive:** a bucket intentionally serving public content will be flagged; treat as an exception.

### `s3-default-encryption` — Buckets encrypted at rest · Medium
Passes when a default server-side encryption rule exists on the bucket.
**Limitation:** presence only — does not assess key strength, SSE-KMS vs SSE-S3, or per-object overrides.
**False positive:** AWS applies SSE-S3 by default (since Jan 2023), so a bucket may pass even where
org policy prefers SSE-KMS.

### `ec2-ebs-default-encryption` — EBS encryption-by-default · Medium
Passes when EBS encryption-by-default is enabled in the target region.
**Limitation:** a **per-region** account setting — covers only the scanned region and does not
re-encrypt pre-existing unencrypted volumes.

## Network Security

### `ec2-sg-open-sensitive-ports` — No sensitive ports open to the internet · High
Fails any security group allowing `0.0.0.0/0` or `::/0` ingress to a monitored sensitive port
(SSH, RDP, MySQL, PostgreSQL, MSSQL, MongoDB, Redis, Elasticsearch).
**Limitation:** inspects SG rules only — NACLs, route tables, public-IP assignment, and proxy/WAF
layers are not evaluated, so a flagged group may not be genuinely reachable.
**False positive:** a bastion or load-balancer SG may intentionally allow a port from anywhere.

## Logging & Threat Detection

### `cloudtrail-multi-region` — A multi-region trail is logging · High
Passes when at least one multi-region trail exists **and** is actively logging.
**Limitation:** does not verify log-file integrity validation, delivery to a protected/central
account, or that both management and data events are captured.
**False positive:** an organisation trail managed in a delegated account may not be visible here.

### `guardduty-enabled` — GuardDuty threat detection on · Medium
Passes when at least one detector exists in the **target region**.
**Limitation:** GuardDuty is regional — only the scanned region is assessed; does not verify findings
are triaged or routed to a SIEM.
**False positive:** in a delegated-administrator setup, coverage may be managed centrally.

---

## Adding a check

See [CONTRIBUTING.md](../CONTRIBUTING.md). In short: create `internal/checks/<area>.go`, implement the
`check.Check` interface, call `check.Register` in `init`, map to a control ID that exists in the
catalog (CI enforces this via `tiaki controls --validate`), and add a table-driven test with a fake.
