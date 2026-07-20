# Configuration

Tiaki is intentionally almost configuration-free. It has no config file of its own and stores no
state. Everything it needs comes from **command-line flags** and the **standard AWS credential
chain**.

## Credentials

Tiaki never accepts a raw access key or secret as a flag, and never writes credentials to disk. It
resolves credentials exactly the way the AWS CLI and SDKs do, in this order:

1. Environment variables (`AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_SESSION_TOKEN`).
2. The shared credentials file (`~/.aws/credentials`).
3. The shared config file (`~/.aws/config`), including SSO / IAM Identity Center sessions.
4. Container credentials (ECS/EKS) and EC2 instance metadata (IMDS).

Select a profile with `--profile` (or `AWS_PROFILE`):

```bash
tiaki scan --profile audit --region ap-southeast-2
# or
AWS_PROFILE=audit tiaki scan --region ap-southeast-2
```

Before scanning, Tiaki calls `sts:GetCallerIdentity` to confirm the credentials work and to record
the account ID in the report. If that call fails you get a clear error and no partial report.

### Recommended: assume a dedicated read-only role

Best practice is to assume a purpose-made read-only role rather than use long-lived user keys. Define
a profile that assumes it:

```ini
# ~/.aws/config
[profile tiaki]
role_arn       = arn:aws:iam::123456789012:role/tiaki-readonly
source_profile = default
region         = ap-southeast-2
```

```bash
tiaki scan --profile tiaki
```

## Required permissions

Tiaki needs only read/describe/list permissions. Two options:

- **Easiest:** attach the AWS-managed **`SecurityAudit`** policy to the identity/role.
- **Least privilege:** use the exact policy in [`iam-policy.json`](iam-policy.json), which grants only
  the specific actions Tiaki calls:

  ```
  sts:GetCallerIdentity
  iam:GetAccountSummary, iam:GetAccountPasswordPolicy, iam:ListUsers, iam:ListAccessKeys
  s3:ListAllMyBuckets, s3:GetBucketPublicAccessBlock, s3:GetEncryptionConfiguration
  cloudtrail:DescribeTrails, cloudtrail:GetTrailStatus
  guardduty:ListDetectors
  ec2:DescribeSecurityGroups, ec2:GetEbsEncryptionByDefault
  ```

If a permission is missing, the affected check returns an **ERROR** finding (never a silent pass), so
gaps in the scanning role are always visible in the report.

## Regions

Several AWS services are **regional**. Tiaki assesses regional services in the single region you
pass via `--region` (or that your environment/config resolves to):

| Check | Regional? |
|---|---|
| `guardduty-enabled` | Yes — only the target region is assessed |
| `ec2-ebs-default-encryption` | Yes — per-region account setting |
| `ec2-sg-open-sensitive-ports` | Yes — groups in the target region |
| `cloudtrail-multi-region` | Effectively global (a multi-region trail covers all regions) |
| IAM and S3 bucket-listing checks | Global |

To cover multiple regions today, run Tiaki once per region:

```bash
for r in ap-southeast-2 us-east-1 eu-west-1; do
  tiaki scan --region "$r" -f json -o "report-$r.json"
done
```

Native multi-region scanning in a single run is on the [roadmap](roadmap.md).

## Thresholds

Some checks use fixed thresholds in this release:

| Check | Threshold |
|---|---|
| `iam-access-key-age` | Active access keys older than **90 days** fail. |
| `iam-password-policy` | Minimum password length **≥ 14** passes. |
| `ec2-sg-open-sensitive-ports` | Monitored ports: SSH 22, RDP 3389, MySQL 3306, PostgreSQL 5432, MSSQL 1433, MongoDB 27017, Redis 6379, Elasticsearch 9200. |

Making these configurable is on the [roadmap](roadmap.md). Until then, they reflect widely used,
defensible defaults.

## Output

- `--format` selects `terminal` (default), `json`, or `html`.
- `--output` writes to a file; otherwise the report goes to stdout.
- `NO_COLOR` disables terminal colour; colour is also auto-disabled when stdout is not a TTY (e.g.
  when piping to a file or another process).
