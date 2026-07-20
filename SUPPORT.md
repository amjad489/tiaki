# Getting help

Thanks for using Tiaki! Here's how to get help and where to go for different needs.

## Documentation first

Most questions are answered in the docs:

- [Getting started](docs/getting-started.md) — install and run your first scan.
- [Usage & CLI reference](docs/usage.md) — every command, flag, and exit code.
- [Configuration](docs/configuration.md) — credentials, profiles, regions.
- [Interpreting reports](docs/interpreting-reports.md) — what PASS / FAIL / ERROR mean.
- [FAQ](docs/faq.md) — common questions, including false positives and coverage.

## Questions and discussion

For "how do I…?" and general questions, open a **GitHub Discussion** (if enabled) or a GitHub issue
using the question templates. Please search existing issues first.

## Reporting a bug

Open an issue with the **Bug report** template. Include:

- The command you ran (redact real account IDs, ARNs, and resource names).
- Tiaki version (`tiaki version`) and your OS/architecture.
- What you expected versus what happened.

> [!WARNING]
> Do **not** paste real account identifiers, ARNs, or credentials into public issues. Reports may
> contain sensitive details about your environment — redact them.

## Requesting a check or feature

Use the **New check proposal** or feature templates. For a check, describe the AWS setting, the
NZISM/PSR control it relates to, the pass/fail logic, the read-only APIs required, and the
limitation.

## Security issues

**Never** report security vulnerabilities in a public issue. Follow the private disclosure process in
[SECURITY.md](SECURITY.md).

## Response expectations

Tiaki is an open-source project maintained on a best-effort basis. There is no guaranteed response
time for general issues; security reports are prioritised per the timelines in
[SECURITY.md](SECURITY.md).
