# Contributing to Tiaki

Thanks for your interest in improving Tiaki! Contributions of checks, docs, and bug fixes are all welcome.

## Ground rules

Tiaki has two non-negotiable principles. Any PR that violates them will be asked to change:

1. **Read-only.** A check may only call list / describe / get style APIs. It must never mutate AWS state.
2. **Honest.** A check that cannot complete returns a finding with `StatusError` — never a silent pass.
   Every finding must carry a `Limitation` note, and a control mapping to an ID that exists in the catalog.

## Development setup

```bash
git clone https://github.com/amjad489/tiaki.git
cd tiaki
make deps      # download modules
make test      # run unit tests (no AWS account needed)
make lint      # golangci-lint (see .golangci.yml)
make build     # build ./bin/tiaki
```

All tests run against **mocked AWS responses** — you never need real credentials to develop or test.

## Adding a new check

A check is a single self-registering file. To add one:

1. **Pick the package** — reuse `internal/checks/<area>.go` or add a new area file.
2. **Extend the interface** if you need a new AWS call: add the method to the relevant interface in
   `internal/awsx/iface.go` (signature identical to the SDK client method) so the real client still
   satisfies it, and add a field to `Provider` + the factory if it's a new service.
3. **Implement `check.Check`:**

   ```go
   type myCheck struct{}

   func (myCheck) ID() string           { return "area-thing" }
   func (myCheck) Title() string        { return "Thing is configured safely" }
   func (myCheck) Category() string     { return "Some Category" }
   func (myCheck) ControlIDs() []string { return []string{"NZISM-XX.Y", "PSR-INFOSEC-Z"} }

   func (c myCheck) Run(ctx context.Context, p *awsx.Provider) []finding.Finding {
       f := result(c.ID(), c.Title(), c.Category(), finding.SeverityHigh, c.ControlIDs())
       f.Limitation = "State exactly what this automated check cannot verify."
       // ... make read-only calls, set Status/Evidence/Remediation ...
       return []finding.Finding{f}
   }

   func init() { check.Register(myCheck{}) }
   ```

4. **Map to a real control.** If your control ID isn't in `internal/controls/controls.go`, add it there
   and bump `CatalogVersion` + `CHANGELOG.md`. CI runs `tiaki controls --validate` and will fail the
   build on an unknown ID.
5. **Write a test** in `internal/checks/*_test.go` using a fake from `fakes_test.go`. Cover at least the
   pass, fail, and error paths.
6. **Document it** in `docs/checks.md`, including its limitation and any false-positive note, and add it
   to the table in `README.md`.

## Commit & PR conventions

- Keep PRs focused; one check or one concern per PR where practical.
- Run `make check` (fmt + vet + lint + test) before pushing.
- Describe the control intent and the limitation in the PR body.
- By contributing you agree your work is licensed under the project's [Apache-2.0](LICENSE) licence.

## Reporting bugs & requesting checks

Use the issue templates under **New issue**. For security issues, follow [SECURITY.md](SECURITY.md)
instead of opening a public issue.
