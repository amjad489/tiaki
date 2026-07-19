# Architecture

Tiaki is a small, layered Go CLI. Each layer has one responsibility and depends only
on the layers beneath it, which keeps checks trivial to add and the whole tool easy to test.

## Design goals

1. **Read-only and credential-free.** No mutating AWS calls; credentials come only from the
   standard AWS chain and are never persisted.
2. **Honest reporting.** An errored check is never a pass. Every finding states its limitation.
3. **Mockable everywhere.** AWS access sits behind narrow interfaces so checks are unit-tested
   with canned responses — no network, no live account.
4. **Extensible by addition.** A new check is one new file that self-registers; no central list.

## Component diagram

```mermaid
flowchart TD
    subgraph CLI["cmd/tiaki (Cobra CLI)"]
        SCAN["scan"] --> ORCH
        CTRL["controls / version"]
    end

    subgraph CORE["Core"]
        ORCH["scanner\n(bounded concurrent runner)"]
        REG["check.Registry\n(self-registering checks)"]
        ORCH -->|selects| REG
        REG --> C1["checks/iam"]
        REG --> C2["checks/s3"]
        REG --> C3["checks/logging"]
        REG --> C4["checks/ec2"]
    end

    subgraph AWSX["awsx (narrow interfaces)"]
        PROV["Provider\nIAM · S3 · CloudTrail · GuardDuty · EC2"]
    end

    C1 & C2 & C3 & C4 -->|read-only calls| PROV
    PROV -->|AWS SDK for Go v2| AWS[("AWS APIs")]

    subgraph OUT["Output"]
        FIND["finding.Finding\n+ controls mapping"]
        RPT["report.Report"]
        FIND --> RPT
        RPT --> JSON["JSON"]
        RPT --> TERM["Terminal"]
        RPT --> HTML["HTML"]
    end

    C1 & C2 & C3 & C4 --> FIND
    CTRL --> CAT["controls\n(versioned NZISM/PSR catalog)"]
    FIND --> CAT
```

## Data flow (a `scan`)

1. **`cmd/tiaki`** parses flags and calls `awsx.NewProvider`, which resolves credentials via the
   AWS chain, verifies identity with `sts:GetCallerIdentity`, and constructs the service clients.
2. **`scanner.Run`** fans the registered checks out across a bounded worker pool (default 8).
3. Each **check** makes read-only calls through its `awsx` interface and returns
   `finding.Finding` values, attaching versioned control mappings from the **`controls`** catalog.
4. **`report.Build`** aggregates findings into a summary, sorts them (failures first, by severity),
   and stamps the assessment type, catalog version, and disclaimer.
5. A **renderer** (`WriteJSON` / `WriteTerminal` / `WriteHTML`) emits the report. The process exit
   code reflects the `--fail-on` policy so CI can gate on results.

## Package layout

| Package | Responsibility |
|---|---|
| `cmd/tiaki` | CLI wiring (Cobra): `scan`, `controls`, `version` |
| `internal/awsx` | Narrow per-service interfaces + production `Provider` factory |
| `internal/check` | `Check` contract and self-registration registry |
| `internal/checks` | Individual read-only checks (one concern per file) |
| `internal/controls` | Versioned NZISM/PSR control catalog and resolver |
| `internal/finding` | `Finding`, `Severity`, `Status`, sorting |
| `internal/report` | Report model + JSON / terminal / HTML renderers |
| `internal/scanner` | Concurrent orchestrator |

## Why interfaces over the concrete SDK

Each `awsx` interface (e.g. `IAMAPI`) declares only the methods Tiaki calls, with signatures
identical to the SDK client. The concrete `*iam.Client` satisfies it for free in production; in
tests, a hand-written fake returns canned SDK responses. This gives deterministic "mocked AWS"
unit tests with **no external mock-library dependency** and no risk of a test touching a real account.

## Concurrency & rate limits

Checks are independent and side-effect-free, so `scanner.Run` executes them concurrently behind a
semaphore (`maxConcurrency = 8`) to stay comfortably under AWS API rate limits. Results are merged
under a mutex and sorted deterministically before rendering, so identical inputs produce identical
reports.
