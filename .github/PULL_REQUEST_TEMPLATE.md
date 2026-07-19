## What this changes

<!-- A short description of the change and why. -->

## Checklist

- [ ] The change is **read-only** — no mutating AWS calls were added.
- [ ] Any new check returns `StatusError` (never a silent pass) when it cannot complete.
- [ ] Every new finding carries a `Limitation` note and a control mapping to an ID in the catalog.
- [ ] `make check` passes (fmt, vet, lint, test).
- [ ] `go run ./cmd/tiaki controls --validate` passes.
- [ ] Tests use mocked AWS responses (no live account required).
- [ ] Docs updated (`docs/checks.md` / `README.md` table) if a check was added.
- [ ] `CHANGELOG.md` updated; `CatalogVersion` bumped if a mapping changed.

## Notes for reviewers

<!-- Control intent, limitations, false-positive considerations, anything non-obvious. -->
