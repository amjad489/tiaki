# Frequently asked questions

### Does Tiaki change anything in my AWS account?

No. Tiaki makes **only read-only** API calls (list / describe / get). It never creates, modifies, or
deletes resources. See the [architecture](architecture.md) and [`iam-policy.json`](iam-policy.json).

### Does Tiaki store my credentials?

No. Tiaki holds credentials only in memory for the duration of a scan and relies entirely on the
standard AWS credential chain. Nothing is written to disk. See [Configuration](configuration.md).

### Does a clean report mean I'm "NZISM compliant" or "PSR compliant"?

**No.** Tiaki produces a technical *readiness assessment*, not a compliance certification. A PASS
means a specific technical setting was observed — it is not proof the control objective is met, and
Tiaki cannot assess policies, staff practices, data classification, physical security, or legal
compliance. Read [Interpreting reports](interpreting-reports.md).

### Why is a check reporting ERROR?

An ERROR means the check could not be evaluated — most often because the scanning identity lacks a
required read permission, or an AWS API call failed transiently. It is **never** treated as a pass.
Grant the permissions in [`iam-policy.json`](iam-policy.json) (or attach `SecurityAudit`) and re-run.
Use `--fail-on error` if you want CI to fail on unassessed checks.

### Tiaki flagged something that's fine in our setup. Is that a bug?

Probably a documented **false positive**. Some checks legitimately flag intentional configurations —
a public static-content bucket, a bastion security group, a centrally-managed org CloudTrail. The
finding's `false_positive` field and the [check reference](checks.md) describe these. Record them as
accepted exceptions in your risk register rather than treating them as defects.

### Does Tiaki scan all regions at once?

Not yet. Regional services (GuardDuty, EBS default encryption, security groups) are assessed in the
single `--region` you pass. Run Tiaki once per region for now; native multi-region scanning is on the
[roadmap](roadmap.md).

### Which AWS services does it cover?

The current MVP covers IAM, S3, EBS, EC2 networking, CloudTrail, and GuardDuty across 10 checks. See
the [check reference](checks.md). Planned coverage (AWS Config, Security Hub, RDS/backups, VPC Flow
Logs, KMS rotation, CloudWatch retention, Secrets Manager, multi-account) is tracked in the
[roadmap](roadmap.md) — Tiaki does not claim coverage it doesn't have.

### Can I run only some checks?

Yes: `tiaki scan --only iam-root-mfa,s3-default-encryption`. List all IDs with `tiaki controls` and
the [check reference](checks.md).

### Can I change the thresholds (e.g. 90-day key age)?

Not in this release — thresholds are fixed, defensible defaults documented in
[Configuration](configuration.md). Making them configurable is on the [roadmap](roadmap.md).

### What do the exit codes mean?

Governed by `--fail-on`: with the default `fail`, exit `2` if there are any FAIL findings, else `0`.
With `error`, exit `2` on FAIL, `1` on ERROR-but-no-FAIL, else `0`. With `none`, always `0`. Full
table in [Usage](usage.md#exit-codes).

### Is the report safe to share?

Reports can contain resource identifiers and configuration details about your environment. Treat them
as **sensitive** — store and share them the way you would any other security artefact. The committed
sample reports use entirely fictional data (account `000000000000`).

### What language is it written in, and why?

Go — for a single portable static binary that drops into any shell or CI pipeline with no runtime,
and for a strongly-typed, easily-mockable AWS integration. See [architecture](architecture.md).

### How do I add a new check?

It's a single self-registering file. See [Development](development.md) and
[CONTRIBUTING.md](../CONTRIBUTING.md).

### How do I report a security vulnerability?

Privately, via a GitHub Security Advisory — never in a public issue. See [SECURITY.md](../SECURITY.md).

### What licence is Tiaki under?

[Apache-2.0](../LICENSE).
