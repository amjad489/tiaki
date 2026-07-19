# Changelog

All notable changes to this project are documented here. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

Control-mapping revisions are tracked separately via the `CatalogVersion` constant
(`internal/controls`); a change to any mapping bumps that version and is noted here.

## [Unreleased]

### Added
- Initial MVP scanner with 10 read-only checks across IAM, S3/EBS, EC2 networking,
  CloudTrail, and GuardDuty.
- JSON, terminal, and self-contained HTML report renderers.
- Versioned NZISM/PSR control catalog (`nzism-psr-map-0.1.0`) with `tiaki controls`
  and `tiaki controls --validate`.
- Bounded-concurrency scan orchestrator.
- Unit tests against mocked AWS responses (no live account required).
- Least-privilege IAM policy, architecture diagram, sample synthetic reports, security
  policy with responsible disclosure, and CI (lint + test + vulnerability scan).

[Unreleased]: https://github.com/amjad489/tiaki/commits/main
