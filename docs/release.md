# Release process

Tiaki follows [Semantic Versioning](https://semver.org/). Until `1.0.0`, minor versions may include
additive changes (new checks, new optional output fields); breaking changes to the CLI or JSON schema
will be called out explicitly.

## Versioning rules

- **MAJOR** — breaking change to the CLI interface or JSON schema.
- **MINOR** — new checks, new commands/flags, additive schema fields.
- **PATCH** — bug fixes and documentation.
- **Control catalog** — versioned independently via `CatalogVersion`
  (`nzism-psr-map-x.y.z`). Any mapping change bumps it and is noted in the changelog. See
  [NZISM/PSR mapping](nzism-psr-mapping.md).

## Pre-release checklist

1. `make check` — vet, tests (race + coverage), and gofmt all clean.
2. `make lint` — no lint issues.
3. `govulncheck ./...` — no known vulnerabilities.
4. `tiaki controls --validate` — all mappings resolve.
5. `make samples` — regenerate sample reports if the output format changed; commit any diff.
6. Update [`CHANGELOG.md`](../CHANGELOG.md): move items from *Unreleased* into a dated version
   section, and bump `CatalogVersion` in the changelog if a mapping changed.
7. Ensure the docs reflect any new checks/flags (README table,
   [`docs/checks.md`](checks.md), [`docs/usage.md`](usage.md)).

## Cutting the release

Version and commit metadata are injected at build time via `-ldflags` (see the `Makefile`):

```
-X main.version=<tag> -X main.commit=<short-sha>
```

Tag and push:

```bash
git tag -a v0.1.0 -m "Tiaki v0.1.0"
git push origin v0.1.0
```

## Building release binaries

Produce static binaries for the common platforms:

```bash
VERSION=v0.1.0
COMMIT=$(git rev-parse --short HEAD)
LDFLAGS="-s -w -X main.version=${VERSION} -X main.commit=${COMMIT}"

for platform in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64; do
  GOOS=${platform%/*} GOARCH=${platform#*/} \
    go build -trimpath -ldflags "$LDFLAGS" \
    -o "dist/tiaki_${VERSION}_${platform%/*}_${platform#*/}$( [ "${platform%/*}" = windows ] && echo .exe )" \
    ./cmd/tiaki
done
```

Attach the `dist/` archives (with checksums) to the GitHub release. `CGO_ENABLED=0` is the default
here, so the binaries are fully static and portable.

## After release

- Verify `go install github.com/amjad489/tiaki/cmd/tiaki@<tag>` works.
- Open a new *Unreleased* section in the changelog.

> Automating cross-compilation and signed releases (e.g. via GoReleaser) is on the
> [roadmap](roadmap.md).
