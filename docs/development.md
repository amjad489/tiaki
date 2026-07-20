# Development

This guide covers the local development workflow. For contribution rules and the PR checklist, see
[CONTRIBUTING.md](../CONTRIBUTING.md).

## Prerequisites

- **Go 1.24+** (the project builds with newer toolchains too; CI uses 1.26).
- `make`.
- Optional tooling: `golangci-lint` (v2) and `govulncheck`, installable via `make install-tools`.

No AWS account or credentials are needed to build or test — the entire test suite runs against
mocked AWS responses.

## Common tasks

```bash
make deps      # download and verify modules
make build     # compile to ./bin/tiaki
make test      # unit tests with the race detector and coverage
make lint      # golangci-lint (config in .golangci.yml)
make vet       # go vet
make fmt       # gofmt -s -w .
make check     # vet + test + gofmt check (what CI runs)
make samples   # regenerate examples/sample-report.{json,html}
make run ARGS="--region ap-southeast-2 -f json"
make clean
```

Run a subset of tests:

```bash
go test ./internal/checks/ -run TestRootMFACheck -v
```

## Project layout

| Package | Responsibility |
|---|---|
| `cmd/tiaki` | Cobra CLI: `scan`, `controls`, `version`. |
| `internal/awsx` | Narrow per-service AWS interfaces + the production `Provider` factory. |
| `internal/check` | The `Check` contract and the self-registration registry. |
| `internal/checks` | Individual read-only checks (one concern per file) + test fakes. |
| `internal/controls` | The versioned NZISM/PSR catalog and resolver. |
| `internal/finding` | `Finding`, `Severity`, `Status`, and sorting. |
| `internal/report` | Report model + JSON / terminal / HTML renderers. |
| `internal/scanner` | The bounded-concurrency orchestrator. |
| `examples/gen` | Generator for the committed synthetic sample reports. |

See [architecture](architecture.md) for the design and data-flow diagram.

## Design invariants

Any change must preserve these:

1. **Read-only.** Checks may only call list / describe / get APIs. Never mutate AWS state.
2. **Honest.** A check that cannot complete returns a finding with `StatusError` — never a silent
   pass. Every finding carries a non-empty `Limitation`.
3. **Mapped.** Every check maps to at least one control ID that exists in the catalog; CI enforces
   this via `tiaki controls --validate`.
4. **Mockable.** AWS access goes through the narrow `awsx` interfaces so checks are unit-tested with
   canned responses and no live account.

## Adding a check (summary)

1. Add the AWS call to the relevant interface in `internal/awsx/iface.go` if needed (signature must
   match the SDK client method so the real client still satisfies it). Add a `Provider` field and
   wire the factory if it's a new service.
2. Implement `check.Check` in `internal/checks/<area>.go` and call `check.Register` in `init`.
3. Map to a real control (add it to `internal/controls/controls.go` and bump `CatalogVersion` +
   `CHANGELOG.md` if it's new).
4. Add a table-driven test in `internal/checks/*_test.go` using a fake from `fakes_test.go`, covering
   at least the pass, fail, and error paths.
5. Document it in [`docs/checks.md`](checks.md), update the README table and
   [`docs/nzism-psr-mapping.md`](nzism-psr-mapping.md).

The full walkthrough with a code template is in [CONTRIBUTING.md](../CONTRIBUTING.md).

## Testing philosophy

- **No live AWS in tests.** Each `awsx` interface has a hand-written fake in
  `internal/checks/fakes_test.go` that returns canned SDK response structs (and, where relevant,
  errors carrying real AWS API error codes via `smithy.GenericAPIError`).
- **Cover the three outcomes** every check can produce: pass, fail, and the error path.
- **Assert the invariants**, not just the status: tests check that findings carry a limitation and a
  control mapping, and `TestAllChecksMapToKnownControls` guards the catalog.
- **Determinism:** the scanner sorts findings and stamps time from the caller, so identical inputs
  produce identical reports. Tests pass a fixed timestamp.

## CI

`.github/workflows/ci.yml` runs three jobs on every push and PR:

- **Test & vet** — `go mod verify`, `go vet`, gofmt check, `go test -race -cover`, `controls
  --validate`, and a build.
- **Lint** — `golangci-lint` with the config in `.golangci.yml`.
- **Security scan** — `govulncheck` for known vulnerabilities and `gosec` static analysis.

Run the equivalent locally before pushing:

```bash
make check && make lint && govulncheck ./...
```
