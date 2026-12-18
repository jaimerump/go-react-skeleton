# Local development environment

How this repo runs locally: **Docker Compose describes the services; a [Tilt](https://tilt.dev)
`Tiltfile` orchestrates them for dev** (live reload, resource ordering, per-instance ports). An
**overlay** compose file layers in LocalStack (mock SQS + S3) and the worker; **helper scripts**
generate `.env`, run isolated instances, tunnel the app for webhooks, and tear everything down.

This document is the blueprint the local-dev issues under Epic #1 build toward. The concrete tools
below are the chosen defaults, but the *patterns* are what matter — see
[Extension points](#extension-points).

## What you get

- `tilt up` → the whole stack (`db → migrations → seeding → api → web`, plus the SQS worker under the
  LocalStack overlay) with **hot reload** on the Go backend (via [air](https://github.com/air-verse/air))
  and the React frontend (Vite).
- **Multiple isolated environments in parallel** — `INSTANCE=2 tilt up` gives its own ports,
  containers, and volumes, so several branches/agents can run at once.
- **No real AWS** — SQS + S3 run in LocalStack; the worker consumes the mocked queue.
- **Webhook/callback testing** — `./scripts/tilt-ngrok.sh` brings the stack up and exposes it via a
  public ngrok URL.

## Prerequisites (host tooling)

Only the tools that *drive* the containers are installed on the host; everything else (Postgres, the
Go/Node runtimes, LocalStack) runs in Docker.

- **Docker + Docker Compose** — the runtime for every service.
- **Tilt** — the orchestrator (`tilt up`).
- **ngrok** — only for `tilt-ngrok.sh` (webhook/callback testing).
- **AWS CLI v2** — the LocalStack init container uses it to create the queue/bucket; also handy from
  the host.
- Usually already present and assumed by the scripts: **`jq`**, **`lsof`**.

Secrets/vendor env vars are out of scope here — they live in `~/.<app>/.env` or `.env.template`
(see [Env generation](#env-generation)). Go and Node toolchains are only needed on the host for
non-Docker work; the image builds handle them otherwise.

## File inventory

```
Tiltfile                           # dev orchestrator (the brain)
docker-compose.yaml                # base: db, migrations, seeding, api, web
docker-compose.localstack.yaml     # + localstack (sqs,s3), localstack-init, worker
Dockerfile                         # Go API/worker image (multi-stage; dev target runs air)
web/Dockerfile                     # web image (deps → dev → build → production/nginx)
.env.template                      # env with {{PLACEHOLDER}} secrets
scripts/generate-env.sh            # render .env (or copy ~/.<app>/.env)
scripts/run-with-env.sh            # source .env, exec a command
scripts/new_migration.sh           # goose -s create (sequential migration)
scripts/tilt-auto.sh               # auto-pick a free instance and launch
scripts/tilt-ngrok.sh              # bring the stack up + expose it via ngrok
scripts/tilt-cleanup.sh            # tear down one instance
scripts/tilt-cleanup-all.sh        # tear down every instance (safe, name-filtered)
```

## Compose base + overlay model

**Base (`docker-compose.yaml`)** defines five services and named volumes (`postgres_data`,
`web_node_modules`):

- **db** — `postgres:16`, healthcheck `pg_isready`, port `${DB_PORT:-5432}:5432`.
- **migrations** — the API image running `goose up` against `api/migrations/`; **one-shot**.
- **seeding** — the API image running the seed command; **one-shot**.
- **api** — built from `./Dockerfile` (`target: dev`, running air); healthcheck on `/healthz`; port
  `${API_PORT:-8000}`. Bind-mounts the repo so air sees source edits.
- **web** — built from `./web/Dockerfile` (`target: dev`); port `${WEB_PORT:-8080}`. `VITE_API_URL` is
  intentionally **empty** so the browser calls relative `/api` and the Vite dev proxy forwards to the
  API (no CORS, no hardcoded host).

**Ordered boot via `depends_on` _conditions_** (not bare `depends_on`): long-running services expose
healthchecks and are awaited with `condition: service_healthy`; one-shot jobs with
`condition: service_completed_successfully`:

```
db (healthy) → migrations (completed) → seeding (completed) → api (healthy) → web
```

**Overlay (`docker-compose.localstack.yaml`)** adds `localstack` (sqs+s3) + `localstack-init`
(creates the queue/bucket) + the **worker** (consumes SQS), and injects `AWS_ENDPOINT_URL`. It only
overrides what it changes.

> **⚠ Gotcha:** these `depends_on` conditions order a plain `docker compose up`, but **Tilt ignores
> them** — the order is re-declared in the Tiltfile (below).

## Tilt orchestration (`Tiltfile`)

- **Env:** `load('ext://dotenv', 'dotenv'); dotenv()` loads the existing `.env` (it does **not**
  regenerate it — see [Env generation](#env-generation)).
- **Flags** via `config.define_*` with env fallbacks, e.g. `config.define_bool("no-localstack")`
  (LocalStack is **on by default**; opt out) and `config.define_string("instance")` (or `INSTANCE`).
- **Overlay assembly** mirrors the compose model:
  ```python
  compose_files = ['docker-compose.yaml']
  if not no_localstack:
      compose_files.append('docker-compose.localstack.yaml')
  docker_compose(compose_files)
  ```
- **Live-update image builds** — rebuild-free hot reload: sync source into the running container and
  only re-run `go mod download` when the module files change (air recompiles inside the container):
  ```python
  docker_build(api_image, '.', dockerfile='./Dockerfile', target='dev',
      only=['./api'],
      live_update=[sync('./api', '/app'),
                   run('go mod download', trigger=['./api/go.mod', './api/go.sum'])])

  docker_build(web_image, './web', dockerfile='./web/Dockerfile', target='dev',
      live_update=[sync('./web/src', '/app/src'),
                   run('npm install', trigger=['./web/package.json'])])
  ```
  (A file must match a `sync` step for a Live Update; otherwise Tilt does a full rebuild.)
- **Resource ordering — the key non-obvious point.** Because Tilt ignores Compose `depends_on`
  conditions, the boot order is re-declared with `resource_deps`, and one-shots are pinned to a
  trigger mode:
  ```python
  dc_resource('migrations', trigger_mode=TRIGGER_MODE_AUTO)
  dc_resource('seeding', trigger_mode=TRIGGER_MODE_AUTO, resource_deps=['migrations'])
  dc_resource('api', resource_deps=['seeding'])
  if not no_localstack:
      dc_resource('localstack-init', trigger_mode=TRIGGER_MODE_MANUAL)
      dc_resource('worker', resource_deps=['seeding', 'localstack-init'])
  ```

## Multi-instance model

Run many isolated stacks at once. Every instance derives its ports from one formula (the **single
source of truth** — the Tiltfile and the scripts all use it, never hardcode per-instance ports):

```python
port_offset     = (instance - 1) * port_increment
db_port         = 5432  + port_offset
api_port        = 8000  + port_offset
web_port        = 8080  + port_offset
localstack_port = 4566  + port_offset
tilt_port       = 10350 + port_offset
```

All ports are pushed into `os.environ` (`DB_PORT`, `API_PORT`, `WEB_PORT`, …) for Compose to
interpolate. Two increment regimes coexist:

- **Sparse — `increment=100`, instances 1–5 (default).** Wide gaps per instance; instance 2 → API
  8100, web 8180.
- **Dense — `increment=1`, instances 1–99.** For packing many instances; used by `tilt-auto.sh`.

Isolation is completed by a per-instance project name + image suffix (what the cleanup scripts key
off):

```python
os.environ["COMPOSE_PROJECT_NAME"] = "<app>-" + str(instance)   # separate containers + volumes
image_suffix = "" if instance == 1 else "-" + str(instance)     # avoid build collisions
```

## LocalStack + SQS/S3

LocalStack replaces the AWS services dev actually touches (the queue backend is **SQS**):

- **`localstack`** — pinned `localstack/localstack` with `SERVICES=sqs,s3`; healthcheck on
  `/_localstack/health`.
- **`localstack-init`** — a one-shot `aws-cli` container that provisions the world: the work queue +
  a DLQ (with a `maxReceiveCount` redrive policy) and the S3 bucket.
- **api / worker overrides** — `AWS_ENDPOINT_URL=http://localstack:4566` points the AWS SDK at
  LocalStack; creds are dummy `test`/`test`. If the worker handles S3 presigned URLs, it uses
  `extra_hosts: ["localhost:host-gateway"]` so `http://localhost:4566` resolves back to the host port
  mapping.

## Env generation

`scripts/generate-env.sh` has two modes, chosen automatically:

1. **Shared secrets (recommended):** if `~/.<app>/.env` exists, it's `cp`'d to `.env` (guarded by
   `cmp`, a no-op when unchanged). One real secrets file outside any checkout, shared across all
   worktrees/instances.
2. **Template render:** otherwise it reads `.env.template` and substitutes each `{{VAR_NAME}}` from
   the same-named shell env var. Missing vars are left literal and reported — the script **warns,
   never fails**.

`.env.template` convention: secret/per-user values are `{{PLACEHOLDER}}`; non-secret defaults are
hardcoded (the DB URL to the compose `db` host, region, environment name); optional integrations ship
commented-out as living documentation. `scripts/run-with-env.sh` sources `.env` and `exec`s a command.

> **Why Tilt doesn't auto-run this:** regenerating `.env` on every `tilt up` is a footgun — it can
> clobber a hand-edited `.env` or write unexported secrets back as literal `{{PLACEHOLDER}}`. Keep
> regeneration a **manual** step (or rely on the idempotent `~/.<app>/.env` copy).

## Scripts

- **`scripts/tilt-ngrok.sh`** — run as `./scripts/tilt-ngrok.sh`. Brings the stack up (like
  `tilt up`) **and** starts an ngrok tunnel pointing at the instance's `API_PORT`, so external
  services can hit **webhooks/callbacks** against the local app; both are torn down together on exit
  (a `trap`). The public ngrok URL typically must be fed back into config (a `PUBLIC_BASE_URL` /
  callback-URL env var) so callbacks resolve to the tunnel.
- **`scripts/tilt-auto.sh`** — finds the first fully-free instance (dense `increment=1`), prints the
  URLs, then `exec tilt up --port "$TILT_PORT"` (this script binds the Tilt UI to the computed port).
- **`scripts/tilt-cleanup.sh [-v] [instance]`** — tears down one instance. Recomputes the ports,
  stops Docker first while responsive (`docker compose -p <app>-$INSTANCE down`, or `down -v` with
  `-v`), then kills any leftover PIDs holding those ports.
- **`scripts/tilt-cleanup-all.sh [--dry-run] [-v]`** — sweeps every instance across both regimes.
  Only kills processes whose name matches an allowlist (`tilt|docker|node|...|postgres|localstack`),
  so it won't kill an unrelated app sharing a port. `--dry-run` prints without executing.

## Non-obvious decisions worth keeping

- **Tilt re-implements startup order** (it ignores Compose `depends_on` conditions) — keep the order
  in *both* places: conditions for `docker compose up`, `resource_deps` for `tilt up`.
- **Overlay, not forks:** one base compose file + a thin single-purpose overlay beats parallel full
  compose files per mode.
- **Empty `VITE_API_URL`** + a dev proxy keeps the frontend host-agnostic and CORS-free across every
  instance/port.
- **Bind-mount for live reload:** mount the repo so air (Go) and Vite (web) see edits without a
  rebuild; keep dependency installs (`go mod download` / `npm install`) behind `live_update` triggers.
- **Port math is the single source of truth** — derive every per-instance port from the formula,
  never hardcode.

## Extension points

- **Splitting `api` into domain services.** Add one compose service per domain (reuse the image, a
  distinct `command`, a `${<SVC>_PORT}:8000` mapping, a `/healthz` healthcheck, the same `depends_on`
  conditions as `api`); add the port to the Tiltfile formula and a `dc_resource(<svc>,
  resource_deps=['seeding'])`; add a Vite proxy entry per domain. Migrations/seeding stay one-shot
  against the shared DB unless a domain owns its own schema.
- **Adding another mocked AWS service.** Append it to `SERVICES=` (confirm it's in LocalStack
  community edition at the pinned version — Pro-only services won't start); add the `aws
  --endpoint-url=... <create…>` line to `localstack-init`; inject the new resource identifiers into
  the `api`/`worker` env (no new endpoint needed — `AWS_ENDPOINT_URL` already routes all SDK calls).
