# Security Policy

## Tiaki's own security posture

Tiaki is intentionally low-risk to run:

- It performs **only read-only** AWS API calls (list / describe / get). It never creates, modifies,
  or deletes resources.
- It **stores no credentials**. It relies entirely on the standard AWS credential chain and holds
  credentials only in memory for the duration of a scan.
- It makes **no outbound network calls** other than to AWS API endpoints.
- Report artifacts (JSON/HTML) may contain resource identifiers and configuration details about your
  environment — **treat generated reports as sensitive** and store/share them accordingly.

## Supported versions

Until a `1.0.0` release, only the latest tagged release and `main` receive security fixes.

| Version | Supported |
|---|---|
| latest release / `main` | ✅ |
| older tags | ❌ |

## Reporting a vulnerability (responsible disclosure)

If you discover a security vulnerability in Tiaki, please report it privately. **Do not open a public
issue for security problems.**

1. Use **GitHub Security Advisories**: go to the repository's **Security → Advisories → Report a
   vulnerability** ([private advisory form](https://github.com/amjad489/tiaki/security/advisories/new)).
2. If you cannot use advisories, open a minimal public issue titled *"Security contact request"*
   (no details) asking a maintainer to reach out, and we will establish a private channel.

Please include, where possible:

- A description of the issue and its impact.
- Steps to reproduce or a proof of concept.
- Affected version / commit.
- Any suggested remediation.

### Our commitment

- We will acknowledge your report within **5 business days**.
- We will provide an assessment and expected timeline within **10 business days**.
- We will keep you informed as we work on a fix and will credit you in the advisory unless you prefer
  to remain anonymous.
- We ask that you give us a reasonable opportunity to remediate before any public disclosure
  (**coordinated disclosure**, typically up to 90 days).

### Safe harbour

We will not pursue or support legal action against researchers who:

- Make a good-faith effort to comply with this policy;
- Only test against accounts and resources they own or are explicitly authorised to test;
- Avoid privacy violations, data destruction, and service degradation;
- Do not exploit an issue beyond what is necessary to demonstrate it.

Thank you for helping keep Tiaki and its users safe.
