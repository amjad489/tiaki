# Getting started

This guide takes you from nothing to your first readiness report.

## 1. Prerequisites

- An AWS account you are **authorised to assess**, and read-only credentials for it
  (see [Configuration](configuration.md) and [`iam-policy.json`](iam-policy.json)).
- One of:
  - **Go 1.24 or newer** to build from source, or
  - a prebuilt `tiaki` binary for your platform.

Tiaki makes **only read-only** AWS API calls and stores no credentials, so it is safe to run against
an account without risk of changing anything.

## 2. Install

### Option A — build from source

```bash
git clone https://github.com/amjad489/tiaki.git
cd tiaki
make build            # produces ./bin/tiaki
./bin/tiaki version
```

### Option B — `go install`

```bash
go install github.com/amjad489/tiaki/cmd/tiaki@latest
# the binary lands in $(go env GOPATH)/bin — ensure that's on your PATH
tiaki version
```

### Option C — prebuilt binary

Download the archive for your OS/architecture from the project's Releases page, extract it, and put
`tiaki` somewhere on your `PATH`. Verify with `tiaki version`.

## 3. Provide read-only credentials

Tiaki uses the **standard AWS credential chain** — the same one the AWS CLI and SDKs use. Any of
these work; pick whichever your environment already uses:

```bash
# A named profile from ~/.aws/config or ~/.aws/credentials
export AWS_PROFILE=my-readonly-profile

# ...or explicit environment variables
export AWS_ACCESS_KEY_ID=...
export AWS_SECRET_ACCESS_KEY=...
export AWS_SESSION_TOKEN=...        # if using temporary credentials

# ...or AWS IAM Identity Center (SSO)
aws sso login --profile my-sso-profile
export AWS_PROFILE=my-sso-profile
```

The identity you use needs only read/describe/list permissions. The AWS-managed **`SecurityAudit`**
policy is sufficient; a tighter least-privilege policy is provided in
[`iam-policy.json`](iam-policy.json).

## 4. Run your first scan

```bash
# Human-readable output to the terminal
tiaki scan --region ap-southeast-2

# Machine-readable JSON to a file
tiaki scan --region ap-southeast-2 --format json --output report.json

# A shareable HTML report
tiaki scan --region ap-southeast-2 --format html --output report.html
```

Tiaki verifies your identity with `sts:GetCallerIdentity` before scanning, so if your credentials
are missing or wrong you'll get a clear error rather than a partial report.

## 5. Read the results

Start with [Interpreting reports](interpreting-reports.md). In short:

- **PASS** — a specific technical setting was observed. It is *not* proof the control objective is met.
- **FAIL** — the expected setting was absent or weak.
- **ERROR** — the check could not run (often a missing read permission). **Never treated as a pass.**
- **WARN / INFO** — attention-worthy or informational, no pass/fail judgement.

Every finding includes a **Limitation** line telling you what the automated check could not verify.

## 6. Try it without an AWS account

Two synthetic sample reports (fictional account `000000000000`) ship in the repo so you can see the
output format immediately:

- [`examples/sample-report.json`](../examples/sample-report.json)
- [`examples/sample-report.html`](../examples/sample-report.html)

You can also explore the control catalog offline:

```bash
tiaki controls              # list the versioned NZISM/PSR catalog
tiaki controls --validate   # confirm every check maps to a known control
```

## Next steps

- [Usage & CLI reference](usage.md) — every command and flag, plus CI integration.
- [Configuration](configuration.md) — profiles, regions, and credential details.
- [Check reference](checks.md) — what each check evaluates and cannot verify.
