# ADR: Monorepo layout and the service-layer convention

**Status**: Accepted
**Date**: 2026-12-17
**Author**: Jaime Rump

## Context
A developer who clones this skeleton (epic #1) must be able to start building features without
inventing the project structure or deciding where business logic goes. Two things need to be settled
before any backend code lands (issues #3, #5): the **repository layout** and the **shape of the
business-logic layer** that handlers and the worker call into.

The repo docs currently disagree on the frontend directory name — the README and issues #2/#6 say
`web/`, while `docs/architecture/local-dev.md` and issue #4 say `ui/`. That inconsistency has to be
resolved here so every downstream issue builds against one name.

## Decision

### Monorepo layout
A single repository with two top-level projects:

```
api/                     # Go module (one go.mod)
  cmd/api/               # HTTP server entrypoint (thin)
  cmd/worker/            # queue-processor entrypoint (thin)
  internal/services/     # business logic — one package per domain
  internal/config/       # env → typed config struct
  migrations/            # goose SQL migrations (see ADR 0002)
web/                     # Vite + React + TypeScript app (see ADR 0004)
scripts/                 # dev/ops helper scripts (see ADR 0005)
```

The frontend directory is **`web/`** (canonical). `ui/` is retired; `local-dev.md` is reconciled to
`web/` as part of this issue.

### Service-layer convention
- Business logic lives in `api/internal/services/`, **one package per domain** (e.g.
  `services/greeting`). Services are plain structs constructed by `NewXService(deps…)` with their
  dependencies injected explicitly — a DB handle, a `*slog.Logger`, and config.
- Services contain **pure business logic with no transport awareness** — no `http.Request`, no SQS
  types. Methods take domain inputs and return `(result, error)`.
- `cmd/api` handlers and `cmd/worker` jobs are **thin adapters**: decode the request/message, call a
  service method, translate the result/error back to the transport. No business logic in either.
- **Config** is loaded once from environment variables into a typed struct in `internal/config` and
  passed to services at construction (12-factor; the skeleton runs in containers per ADR 0005).
- **Logging** is structured, via the standard library `log/slog`. A logger is injected into services
  and handlers; log at boundaries, not deep inside pure logic.
- **Errors** are wrapped with `%w` to preserve the chain. Services expose **sentinel or typed errors**
  for conditions callers must distinguish, so the API layer can map them to HTTP status codes and the
  worker can decide ack / retry / send-to-DLQ (see ADR 0003). Services never set HTTP status or call
  `os.Exit`.

## Alternatives considered
- **Fat handlers / worker loops (logic inline).** Rejected — untestable without spinning up HTTP/SQS,
  and it couples business rules to transport.
- **A full repository/hexagonal architecture (ports, adapters, use-case layer).** Deferred — too much
  indirection for a skeleton. The service seam gives 90% of the benefit; a repository layer can be
  introduced per-domain later without reshaping the tree.
- **Third-party loggers (zap, zerolog).** Rejected for now — `log/slog` is in the standard library,
  structured, and dependency-free. Revisit only if a concrete need (sampling, high-throughput perf)
  appears.
- **`ui/` as the frontend directory.** Rejected in favor of `web/` to match the README (which issue #2
  asks us to confirm) and the frontend issue #6.

## Consequences
### Positive
- One obvious home for feature logic, and one obvious shape to copy (the example `greeting` service
  from issue #3).
- Pure services are unit-testable without transport, setting the coverage bar for real features.
- A single Go module keeps imports and tooling simple across `cmd/api` and `cmd/worker`.
- One canonical frontend name removes the `web/` vs `ui/` ambiguity for every later issue.

### Negative / limitations
- Some constructor/wiring boilerplate (dependencies passed explicitly, no DI container).
- "One package per domain" needs discipline to avoid a `services/util` dumping ground.
- `log/slog` is less featureful than zap/zerolog (no built-in sampling).

## Revisit when
- A domain genuinely needs a persistence-abstraction (repository) layer, or shared cross-service
  transaction orchestration appears.
- Constructor wiring becomes unwieldy enough to justify a DI framework (e.g. `wire`).
- `api/` needs to split into separately deployed modules (multi-module workspace).

## Sources
- README.md, `docs/architecture/local-dev.md`, and epic #1 issue series (#2–#6, #10).
