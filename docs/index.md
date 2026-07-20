# Tiaki Documentation

Welcome to the documentation for **Tiaki** — a read-only AWS technical readiness scanner for
selected NZISM and PSR information-security controls.

> [!IMPORTANT]
> Tiaki produces a **readiness assessment, not a compliance certification**. Read
> [Interpreting reports](interpreting-reports.md) before you rely on any output.

## Start here

| If you want to… | Read |
|---|---|
| Install Tiaki and run your first scan | [Getting started](getting-started.md) |
| Understand every command, flag, and exit code | [Usage & CLI reference](usage.md) |
| Set up credentials, profiles, and regions | [Configuration](configuration.md) |
| Understand what a PASS / FAIL / ERROR actually means | [Interpreting reports](interpreting-reports.md) |
| Consume the JSON output programmatically | [Output schema](output-schema.md) |

## Reference

| Topic | Document |
|---|---|
| How Tiaki is built (design + diagram) | [Architecture](architecture.md) |
| Every check, its logic and its limitations | [Check reference](checks.md) |
| How checks map to NZISM/PSR controls, and versioning | [NZISM/PSR mapping](nzism-psr-mapping.md) |
| Least-privilege IAM permissions | [`iam-policy.json`](iam-policy.json) |
| What's planned and what's out of scope | [Roadmap](roadmap.md) |
| Frequently asked questions | [FAQ](faq.md) |

## Contributing & project

| Topic | Document |
|---|---|
| Local dev environment, adding a check, testing | [Development](development.md) |
| Contribution rules and PR checklist | [../CONTRIBUTING.md](../CONTRIBUTING.md) |
| Cutting a release | [Release process](release.md) |
| Reporting a vulnerability | [../SECURITY.md](../SECURITY.md) |
| Getting help | [../SUPPORT.md](../SUPPORT.md) |
| Who maintains Tiaki | [../MAINTAINERS.md](../MAINTAINERS.md) |
| Community standards | [../CODE_OF_CONDUCT.md](../CODE_OF_CONDUCT.md) |
| Changes over time | [../CHANGELOG.md](../CHANGELOG.md) |

## The one-paragraph summary

Tiaki connects to an AWS account using the standard AWS credential chain (it **stores no
credentials** and makes **only read-only** API calls), evaluates a curated set of technical controls
drawn from the NZISM and PSR, and emits a structured report in JSON, terminal, or HTML form. Every
finding states its evidence, remediation, mapped control, and — crucially — **what the automated
check cannot verify**. It is one input into a wider assurance process, to be interpreted alongside a
qualified assessor.
