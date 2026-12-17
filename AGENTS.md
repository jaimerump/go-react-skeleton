# AGENTS.md

Entry point for coding agents (and humans) working in this repo. Read this, then the process docs
it links. This is a **skeleton**: no real features, just the structure and the processes for
building features on top of it.

## Where things go

- **Business logic → `api/internal/services/`.** Keep it out of HTTP handlers and the worker loop;
  routers and workers should be thin and call into services. Services carry thorough test coverage.
- **HTTP API → `api/cmd/api`**, **queue processor → `api/cmd/worker`**. Both import `internal/`.
- **DB migrations → `api/migrations/`** as sequential goose SQL files (`NNNNN_<slug>.sql`). Create
  them with `scripts/new_migration.sh` (wraps `goose -s create`). See
  [github-hygiene.md](./docs/processes/github-hygiene.md#database-migrations-goose).
- **Frontend → `web/`** (Vite + React + TypeScript).
- **Infra → `infra/`**, **dev scripts → `scripts/`**.
- See [README.md](./README.md) for the full layout map.

**Running locally:** `tilt up` (Docker Compose orchestrated by Tilt, with hot reload); multiple
isolated instances via `INSTANCE=N tilt up`. See
[docs/architecture/local-dev.md](./docs/architecture/local-dev.md).

## How work is tracked

Every feature starts from a **customer requirement** — the real-world need, not the implementation —
and becomes an **epic** broken into a standard issue series (Design → Core logic → Infra →
API/worker → Frontend). The full rules, the work-order dependency graph, and PR conventions are in
**[docs/processes/github-hygiene.md](./docs/processes/github-hygiene.md)**. Highlights:

- Describe features as customer requirements; one epic per requirement.
- In a PR, close each issue on its own line: `Closes #X` (one per issue, never a combined list).
- Several artifact types are **sequenced off `main`** (ADRs, postmortems, goose migrations). Pick
  the next number when you create the file and **re-check before merging** — if something landed on
  `main` first, renumber above it. Don't hard-code those numbers in issue text; use `#NNNN`.

## Significant decisions and bugs

- **Significant architectural change?** Write an ADR — see
  [architecture-decision-records.md](./docs/processes/architecture-decision-records.md).
- **Non-trivial bug?** Write a blameless postmortem and, crucially, **eliminate the whole class** of
  bug with the strongest practical guardrail — not just a regression test. See
  [postmortems.md](./docs/processes/postmortems.md) and its **guardrail ladder** (make-it-impossible →
  fail in CI → fail locally → checklist → doc).
- **Never change an ADR or postmortem status without explicit developer approval.** Agents may
  *propose* the change; the developer decides.

## Working style

- Prefer the highest guardrail rung that fits: a type or DB constraint beats a lint rule beats a
  test beats a doc. Make bad states unrepresentable where you can.
- Keep changes surgical and matched to the existing style. Every changed line should trace to the
  issue you're working.
