# Interpreting reports

This is the most important page in the documentation. Tiaki is designed to be **honest about its own
limits**, and reading its output correctly matters.

> [!IMPORTANT]
> A Tiaki report is a **technical readiness assessment**, not a compliance certification. A clean
> report does **not** mean you are "NZISM compliant" or "PSR compliant". It means a specific set of
> technical settings were observed to be in a particular state at scan time.

## What Tiaki can and cannot tell you

**It can** tell you whether specific, observable AWS configuration settings match a control
expectation — e.g. "the root user has an MFA device registered" or "this bucket has default
encryption enabled".

**It cannot** tell you about anything that isn't an automatable AWS setting, including:

- Written policies, procedures, and staff security practices
- Data classification and handling decisions
- Physical and personnel security (PSR PERSEC / PHYSEC domains)
- Legal or regulatory compliance (e.g. the Privacy Act 2020)
- Whether an architecture is *appropriate* for its risk and classification context

Every finding therefore carries a **Limitation** line stating, in plain language, what that
particular check could not verify. Read it.

## Statuses

| Status | Meaning | Treat as |
|---|---|---|
| **PASS** | The expected technical setting was observed. | Evidence the setting exists — *not* proof the control objective is fully met. |
| **FAIL** | The expected setting was absent or weaker than the baseline. | A gap to review and, usually, to remediate. |
| **WARN** | A defensible but risky condition. | Worth a human decision. |
| **ERROR** | The check could not be evaluated (often a missing read permission or a transient API error). | **Unknown** — never a pass. Fix the cause and re-run. |
| **INFO** | Informational; no pass/fail judgement (e.g. "no IAM user access keys found"). | Context. |

Crucially, an **ERROR is never counted as a PASS**. If Tiaki cannot see something, it says so.

## Severities

Severity reflects the risk of a *failed* check, independent of the current status:

| Severity | Rough meaning |
|---|---|
| **CRITICAL** | Direct, high-impact exposure of the account itself (e.g. root without MFA). |
| **HIGH** | Serious exposure of data or infrastructure (e.g. sensitive port open to the internet). |
| **MEDIUM** | Meaningful weakness that should be addressed (e.g. missing default encryption). |
| **LOW** | Minor or defence-in-depth improvement. |
| **INFO** | No risk weighting. |

The report summary counts failures by severity so you can triage: address CRITICAL and HIGH failures
first.

## Anatomy of a finding

Every finding reports exactly these fields (the JSON field names are in brackets):

| Field | JSON | What it is |
|---|---|---|
| Finding | `title` | Short name of the check. |
| Check ID | `check_id` | Stable identifier (e.g. `iam-root-mfa`). |
| Category | `category` | Grouping (IAM, Storage & Encryption, …). |
| Severity | `severity` | Risk weight if failed. |
| Status | `status` | PASS / FAIL / WARN / ERROR / INFO. |
| Affected resource | `resource` | ARN or identifier; may be an account-level pseudo-resource. |
| Region | `region` | Region, or `global`. |
| Observed evidence | `evidence` | The fact that drove the status — only what was seen, never a recommendation. |
| Recommended remediation | `remediation` | Concrete steps to reach a passing state. |
| Relevant control | `controls[]` | Mapped NZISM/PSR control(s). |
| Automated-check limitation | `limitation` | What this check could **not** verify. |
| False positive | `false_positive` | Conditions under which the finding may be acceptable (optional). |

## False positives are expected — and documented

Some checks will legitimately flag a resource that is fine in context. Examples:

- A bucket intentionally serving public static content will fail `s3-public-access-block`.
- A bastion or load-balancer security group may intentionally allow a port from anywhere.
- An organisation-wide CloudTrail managed in a delegated account may not be visible, so
  `cloudtrail-multi-region` could report a FAIL even though logging is in place centrally.

Where a check has known false-positive conditions, they are stated in the finding's `false_positive`
field and in the [check reference](checks.md). Treat these as **documented exceptions** to record in
your own risk register, not as bugs.

## How to use a report

1. **Triage failures by severity** — CRITICAL and HIGH first.
2. **Read the evidence and limitation** for each — confirm it's a real gap in your context.
3. **Record accepted exceptions** (documented false positives) with a rationale.
4. **Investigate every ERROR** — an unassessed control is a blind spot, not a pass. Consider
   `--fail-on error` in CI.
5. **Feed results into your wider assurance process** — Tiaki output is evidence for a qualified
   assessor, never sign-off on its own.

## What a "good" report looks like

There is no score and no certificate by design. A healthy result is: zero unexplained FAILs, zero
ERRORs, and a documented rationale for every accepted false-positive exception — reviewed by a person
who understands the system's risk context.
