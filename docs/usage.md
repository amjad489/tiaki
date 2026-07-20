# Usage & CLI reference

Tiaki is a single binary with three commands: `scan`, `controls`, and `version`.

```
tiaki [command] [flags]
```

Global behaviour: Tiaki never mutates AWS resources, never stores credentials, and makes no outbound
network calls other than to AWS API endpoints.

---

## `tiaki scan`

Scan an AWS account and produce a readiness report.

```bash
tiaki scan [flags]
```

### Flags

| Flag | Default | Description |
|---|---|---|
| `--profile` | *(none)* | AWS shared-config profile name. Empty uses the standard credential chain. |
| `--region` | *(from env/config)* | AWS region to target. Regional services (e.g. GuardDuty, EBS default encryption, security groups) are assessed in this region. |
| `-f, --format` | `terminal` | Output format: `terminal`, `json`, or `html`. |
| `-o, --output` | *(stdout)* | Write the report to a file instead of standard output. |
| `--only` | *(all checks)* | Comma-separated list of check IDs to run (e.g. `iam-root-mfa,s3-default-encryption`). |
| `--fail-on` | `fail` | Exit-code policy: `none`, `error`, or `fail`. See [Exit codes](#exit-codes). |

### Examples

```bash
# Terminal summary for the Sydney region
tiaki scan --region ap-southeast-2

# JSON report to a file, using a named profile
tiaki scan --profile audit --region ap-southeast-2 -f json -o report.json

# HTML report
tiaki scan --region ap-southeast-2 -f html -o report.html

# Run only the IAM checks
tiaki scan --region ap-southeast-2 --only iam-root-mfa,iam-root-access-keys,iam-access-key-age,iam-password-policy

# Pipe JSON into jq to list only failures
tiaki scan --region ap-southeast-2 -f json | jq '.findings[] | select(.status=="FAIL") | .check_id'
```

### Exit codes

The process exit code is governed by `--fail-on` so you can gate CI on results:

| `--fail-on` | Exit `2` | Exit `1` | Exit `0` |
|---|---|---|---|
| `fail` *(default)* | any FAIL finding | — | otherwise (ERRORs do **not** fail the run) |
| `error` | any FAIL finding | no FAIL but ≥1 ERROR | otherwise |
| `none` | — | — | always |

> [!TIP]
> Use `--fail-on error` in CI if you want a run to fail when a check could not be evaluated (for
> example, a missing read permission) rather than silently passing over it.

A non-scan error (bad credentials, invalid flag) always exits `1` and prints `error: …` to stderr.

---

## `tiaki controls`

Inspect the versioned NZISM/PSR control catalog, or validate that every check maps to a known control.

```bash
tiaki controls              # print the full catalog
tiaki controls --validate   # verify all check → control mappings resolve
```

`--validate` is used in CI: it fails the build if any registered check references a control ID that
is not present in the catalog, so a typo can never silently drop a mapping from a report.

---

## `tiaki version`

Print the build version, commit, and the control-catalog version embedded in the binary.

```bash
$ tiaki version
tiaki 0.1.0 (commit a1b2c3d)
control catalog: nzism-psr-map-0.1.0
```

The **control-catalog version** is also stamped into every report, so results are reproducible and a
reader always knows which mapping revision produced them.

---

## Using Tiaki in CI

Because Tiaki is a single static binary with meaningful exit codes, it drops into any pipeline. A
GitHub Actions example that fails the job on any FAIL or ERROR and uploads the JSON report:

```yaml
jobs:
  aws-readiness:
    runs-on: ubuntu-latest
    permissions:
      id-token: write     # for OIDC role assumption
      contents: read
    steps:
      - name: Configure read-only AWS credentials
        uses: aws-actions/configure-aws-credentials@v4
        with:
          role-to-assume: arn:aws:iam::123456789012:role/tiaki-readonly
          aws-region: ap-southeast-2

      - name: Install Tiaki
        run: go install github.com/amjad489/tiaki/cmd/tiaki@latest

      - name: Run readiness scan
        run: tiaki scan --region ap-southeast-2 --fail-on error -f json -o report.json

      - name: Upload report
        if: always()
        uses: actions/upload-artifact@v4
        with:
          name: tiaki-readiness-report
          path: report.json
```

> [!IMPORTANT]
> Reports can contain resource identifiers and configuration details about your environment. Treat
> uploaded artifacts as **sensitive** and restrict access accordingly.

---

## Environment variables

Tiaki itself defines no configuration environment variables; it honours the standard AWS SDK
variables (`AWS_PROFILE`, `AWS_REGION`, `AWS_ACCESS_KEY_ID`, …) and:

| Variable | Effect |
|---|---|
| `NO_COLOR` | If set (to anything), disables ANSI colour in terminal output ([no-color.org](https://no-color.org)). Colour is also disabled automatically when output is not a terminal. |

See [Configuration](configuration.md) for the full credential story.
