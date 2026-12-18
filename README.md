# go-react-skeleton

A **cloneable skeleton** for building products as a monorepo of a **Go API + queue
processor (worker)** and a **TypeScript / React frontend**. It ships no real features — clone it,
then build features on top following the processes below.

## What's in the box

| Area | Stack | Lives in |
|---|---|---|
| HTTP API | Go | `api/` (`cmd/api`) |
| Queue processor / worker | Go | `api/` (`cmd/worker`) |
| Business logic | Go | `api/internal/services/` |
| Database migrations | [goose](https://github.com/pressly/goose) (sequential SQL) | `api/migrations/` |
| Frontend | TypeScript + React (Vite) | `web/` |
| Infrastructure | Docker / compose (+ optional Terraform) | `infra/` |
| Dev scripts | shell | `scripts/` |
| Docs & processes | Markdown | `docs/` |

> The `api/`, `web/`, `infra/`, and `scripts/` directories are created as the skeleton is built
> out (see the GitHub issues). This README is the map they fill in.

## Repository layout

```
.
├── api/                      # Go module: API + worker + business logic
│   ├── cmd/
│   │   ├── api/              # HTTP API entrypoint
│   │   └── worker/           # queue processor entrypoint
│   ├── internal/
│   │   └── services/         # business logic (thoroughly tested)
│   └── migrations/           # goose SQL migrations (NNNNN_<slug>.sql)
├── web/                      # Vite + React + TypeScript frontend
├── infra/                    # Dockerfiles, docker-compose, (optional) terraform
├── scripts/                  # dev tooling, e.g. new_migration.sh
└── docs/
    ├── processes/            # how we work (read these)
    ├── architecture/         # how the system is built (e.g. local-dev.md)
    ├── decisions/            # Architecture Decision Records (NNNN-<slug>.md)
    └── postmortems/          # incident postmortems (NNNN-<slug>.md)
```

## Local development

`tilt up` brings up the whole stack (`db → migrations → seeding → api → web`, plus the worker) with
hot reload; `INSTANCE=2 tilt up` runs an isolated second stack in parallel. See
**[docs/architecture/local-dev.md](./docs/architecture/local-dev.md)**.

## How we work

Agents and humans both follow the same processes. Start with **[AGENTS.md](./AGENTS.md)**, then:

- **[docs/processes/github-hygiene.md](./docs/processes/github-hygiene.md)** — how a customer
  requirement becomes an epic, the standard issue series, the work order, and PR rules.
- **[docs/processes/architecture-decision-records.md](./docs/processes/architecture-decision-records.md)**
  — record significant decisions and *why*.
- **[docs/processes/postmortems.md](./docs/processes/postmortems.md)** — learn from every bug by
  eliminating its whole class, not just patching the instance.
