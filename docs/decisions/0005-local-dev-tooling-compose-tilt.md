# ADR: Local-dev tooling — Docker Compose + Tilt overlay

**Status**: Accepted
**Date**: 2026-12-17
**Author**: Jaime Rump

## Context
Epic #1's core promise is that a developer can **clone the repo and run one command** to get the whole
stack — database, migrations, seeding, API, frontend, and the SQS worker — up with **hot reload**, and
can run **several isolated instances in parallel** (multiple branches/agents at once) without real
AWS. That environment is designed in detail in `docs/architecture/local-dev.md`; this ADR ratifies the
tooling choices in that blueprint so issues #4 and #10 build against a settled decision.

## Decision
Adopt the model in `docs/architecture/local-dev.md` as the local-dev standard (that document is the
authoritative blueprint; this ADR records *why* and points to it rather than duplicating it):

- **Docker Compose describes the services; [Tilt](https://tilt.dev) orchestrates them for dev.**
  `tilt up` is the one command.
- **Base + overlay compose, not forks.** `docker-compose.yaml` defines `db → migrations → seeding →
  api → web`, ordered by **`depends_on` conditions** (`service_healthy` / `service_completed_successfully`),
  with named volumes and `${PORT}` interpolation. A thin `docker-compose.localstack.yaml` overlay adds
  `localstack`, `localstack-init`, and the `worker` (ADR 0003).
- **Hot reload:** the Go image's `dev` target runs **[air](https://github.com/air-verse/air)**;
  the frontend runs **Vite**. Source is bind-mounted and Tilt `live_update` syncs it in, re-running
  `go mod download` / `npm install` only when manifests change.
- **Tilt re-declares boot order** via `resource_deps` because Tilt ignores Compose `depends_on`
  conditions — the order is intentionally kept in **both** places (conditions for plain
  `docker compose up`, `resource_deps` for `tilt up`).
- **Multi-instance** via a single **port-offset formula** as the source of truth (never hardcode
  per-instance ports), plus a per-instance `COMPOSE_PROJECT_NAME` and image suffix for container/
  volume/image isolation. Two regimes: sparse (`increment=100`, instances 1–5, default) and dense
  (`increment=1`, used by `tilt-auto.sh`).
- **Frontend dev-proxy contract:** `VITE_API_URL` is intentionally **empty** so the browser calls a
  relative `/api` and Vite's dev proxy forwards to the API — host-agnostic and CORS-free across every
  instance/port.
- **Env generation is a manual step** (`scripts/generate-env.sh`): copy `~/.<app>/.env` if present,
  else render `.env.template` (`{{PLACEHOLDER}}` → shell env), **warning, never failing**. Tilt loads
  the existing `.env` via `dotenv()` but does **not** regenerate it (regenerating on every `tilt up`
  risks clobbering hand edits).

## Alternatives considered
- **Plain `docker compose up` only (no Tilt).** Rejected — no live-update hot reload, weaker
  multi-instance ergonomics, and no unified dev UI/log view.
- **Skaffold / a local Kubernetes (kind/minikube).** Rejected — heavier than a skeleton needs; Compose
  + Tilt matches the "laptop, one command" target without a cluster.
- **Devcontainers.** Rejected as the primary model — editor-centric and doesn't orchestrate the
  multi-service, multi-instance stack the same way; not precluded as a personal add-on.
- **Forked, full compose files per mode** (e.g. a separate "with localstack" file). Rejected in favor
  of one base + a thin single-purpose overlay that only overrides what changes.
- **Auto-regenerating `.env` on `tilt up`.** Rejected — a footgun that can clobber a hand-edited
  `.env` or write unexported secrets back as literal placeholders.

## Consequences
### Positive
- Real "clone and `tilt up`" experience with hot reload on both Go and the frontend.
- Several isolated stacks run in parallel (branches/agents) via the port formula + project names.
- No real AWS needed locally (LocalStack); the overlay keeps the base file clean.

### Negative / limitations
- **Host prerequisites:** Docker, Tilt, and (for some scripts) ngrok, AWS CLI v2, `jq`, `lsof`.
- **Boot order is duplicated** in two places (Compose conditions + Tilt `resource_deps`) and must be
  kept in sync.
- **LocalStack fidelity** is imperfect (see ADR 0003).
- Tilt is another tool for contributors to learn.

## Revisit when
- The stack outgrows Compose (many services, cross-service networking needs) → consider a local
  Kubernetes workflow.
- The team wants cloud/remote dev environments instead of (or alongside) laptop-local.
- Port-offset collisions or instance management become painful at the team's scale.

## Sources
- `docs/architecture/local-dev.md` (the full blueprint this ADR ratifies).
- Epic #1 issues #2, #4, #10; ADR 0002 (migrations), ADR 0003 (SQS/LocalStack), ADR 0004 (Vite proxy).
