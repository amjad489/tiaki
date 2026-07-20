# Output schema (JSON)

The `--format json` output is Tiaki's canonical, machine-readable format. This page documents its
structure so you can consume it programmatically. The JSON mirrors the Go `report.Report` type
exactly; field names below are the JSON keys.

## Top-level object

```jsonc
{
  "tool": "tiaki",
  "version": "0.1.0",
  "assessment_type": "readiness assessment",   // always this exact string
  "catalog_version": "nzism-psr-map-0.1.0",     // NZISM/PSR mapping revision used
  "account_id": "123456789012",
  "region": "ap-southeast-2",
  "generated_at": "2026-07-19T09:00:00Z",       // RFC 3339 UTC
  "summary":   { /* see below */ },
  "findings":  [ /* array of finding objects */ ],
  "disclaimer": "This is an AUTOMATED TECHNICAL READINESS ASSESSMENT ..."
}
```

| Field | Type | Notes |
|---|---|---|
| `tool` | string | Always `"tiaki"`. |
| `version` | string | Build version (`dev` for local builds). |
| `assessment_type` | string | Fixed to `"readiness assessment"` — the scope is baked in. |
| `catalog_version` | string | The control-mapping revision (`nzism-psr-map-x.y.z`). |
| `account_id` | string | The assessed 12-digit AWS account. |
| `region` | string | Primary region scanned. |
| `generated_at` | string | RFC 3339 timestamp (UTC). |
| `summary` | object | Aggregate counts (below). |
| `findings` | array | Findings, pre-sorted: failures first, then by severity, then by check ID and resource. |
| `disclaimer` | string | The readiness-not-certification statement. |

## `summary` object

```jsonc
{
  "total": 12,
  "passed": 6,
  "failed": 4,
  "warnings": 0,
  "errors": 1,
  "info": 1,
  "critical_failures": 1,
  "high_failures": 2,
  "medium_failures": 1,
  "low_failures": 0
}
```

`total` equals `passed + failed + warnings + errors + info`. The `*_failures` fields break the
`failed` count down by severity.

## `finding` object

```jsonc
{
  "check_id": "iam-root-mfa",
  "title": "Root account has MFA enabled",
  "category": "Identity & Access Management",
  "severity": "CRITICAL",                 // CRITICAL | HIGH | MEDIUM | LOW | INFO
  "status": "FAIL",                       // PASS | FAIL | WARN | ERROR | INFO
  "resource": "account:123456789012",
  "region": "global",
  "evidence": "IAM account summary reports AccountMFAEnabled=0 ...",
  "remediation": "Sign in as root and register a hardware or virtual MFA device ...",
  "controls": [ /* array of control objects */ ],
  "limitation": "Detects only whether an MFA device is registered ...",
  "false_positive": "None expected; the account summary is authoritative ..."  // omitted when empty
}
```

| Field | Type | Notes |
|---|---|---|
| `check_id` | string | Stable check identifier. |
| `title` | string | Human-readable check name. |
| `category` | string | Grouping label. |
| `severity` | enum string | `CRITICAL`, `HIGH`, `MEDIUM`, `LOW`, `INFO`. |
| `status` | enum string | `PASS`, `FAIL`, `WARN`, `ERROR`, `INFO`. |
| `resource` | string | ARN/identifier, or an account-level pseudo-resource like `account:123456789012`. |
| `region` | string | Region or `global`. |
| `evidence` | string | Observed fact only. |
| `remediation` | string | How to reach a passing state. |
| `controls` | array | Mapped controls (below). |
| `limitation` | string | What the check cannot verify. Always present. |
| `false_positive` | string | Optional; omitted (`omitempty`) when there is none. |

## `control` object

```jsonc
{
  "framework": "NZISM",     // "NZISM" | "PSR"
  "id": "NZISM-16.6",
  "title": "Multi-factor Authentication",
  "section": "Chapter 16 — Access Control and Passwords",
  "url": "https://nzism.gcsb.govt.nz/ism-document/"
}
```

## Consuming the output

Fail a script if any critical failures exist:

```bash
tiaki scan --region ap-southeast-2 -f json \
  | jq -e '.summary.critical_failures == 0' > /dev/null \
  && echo "no critical failures" || echo "CRITICAL failures present"
```

List failing check IDs with their resources:

```bash
tiaki scan --region ap-southeast-2 -f json \
  | jq -r '.findings[] | select(.status=="FAIL") | "\(.check_id)\t\(.resource)"'
```

Extract every control referenced by failures (for evidence mapping):

```bash
tiaki scan --region ap-southeast-2 -f json \
  | jq -r '.findings[] | select(.status=="FAIL") | .controls[].id' | sort -u
```

## Stability

Within a given `catalog_version`, the schema and control mappings are stable. Additive changes
(new optional fields, new checks) may occur in minor releases; any change to a control mapping bumps
`catalog_version` and is recorded in the [changelog](../CHANGELOG.md). Pin to a released version if
you depend on exact output.
