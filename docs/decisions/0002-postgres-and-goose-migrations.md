# ADR: Postgres with goose migrations

**Status**: Accepted
**Date**: 2026-12-17
**Author**: Jaime Rump

## Context
The skeleton (epic #1) needs a relational datastore and a schema-migration workflow that every later
issue depends on: issue #4 stands up the database container and a one-shot migration step, and real
features will add tables. A developer cloning the repo should get a working, repeatable "create a
migration → apply it on boot" loop without inventing one.

The queue issue (#1 scope) already names Postgres as the DB and goose as the migration tool; this ADR
records that decision and the conventions around it.

## Decision
- **Database: PostgreSQL 16** (matches the `postgres:16` container in `docs/architecture/local-dev.md`).
- **Migrations: [goose](https://github.com/pressly/goose)**, **SQL-format** migrations living in
  `api/migrations/`.
- **Sequential, zero-padded numbering** `NNNNN_<slug>.sql` (5 digits — distinct from the 4-digit ADR
  numbering). Files are created with `scripts/new_migration.sh "<message>"`, a thin wrapper over
  `goose -s create "<message>" sql`. Per `docs/processes/github-hygiene.md`, migration numbers are
  **sequenced off `main`** — pick the next number at creation time and **re-check before merge**,
  renumbering above `main` if another migration landed first. Don't hard-code the number in issue text
  (use `#NNNN`).
- **Applied as a one-shot step on boot:** a `migrations` container runs `goose up` against the DB and
  exits before `seeding` and `api` start (ordering owned by ADR 0005 / issue #4).
- **Database access: `database/sql` with the pgx driver** (`pgx/v5/stdlib`). Raw SQL is the default
  query approach for the skeleton; a typed-query generator (sqlc) or an ORM is explicitly **not**
  adopted now and can be layered in per-domain later.
- **Example schema is intentionally minimal.** The epic's example service (`greeting`/`ping`, issue
  #3) is pure logic and needs no table; issue #4 ships a single illustrative migration that
  demonstrates the pattern (an `up`/`down` pair) rather than modeling a real domain.

## Alternatives considered
- **golang-migrate / Atlas / ORM-managed migrations.** Rejected — goose is named by the issue, is
  simple, supports both SQL and Go migrations, and embeds cleanly in a one-shot container.
- **Timestamp-based migration filenames** (goose's default non-`-s` mode). Rejected in favor of
  sequential numbering for readable ordering and to match the repo's "sequenced off `main`" artifact
  convention; collisions are handled by the re-check-before-merge rule.
- **An ORM (GORM / ent).** Rejected for the skeleton — explicit SQL keeps the data layer transparent
  and avoids a heavy dependency; nothing here precludes adding one later in a single domain.
- **A non-relational store (e.g. Mongo, DynamoDB).** Rejected — Postgres is the general-purpose
  default and pairs with the SQS/S3 AWS story (ADR 0003) without extra infrastructure.

## Consequences
### Positive
- `scripts/new_migration.sh "<message>"` → a correctly numbered SQL file; `goose up` on boot keeps
  every environment and instance schema-current with no manual step.
- SQL migrations are reviewable and database-portable; pgx is a fast, well-maintained driver.
- Clear bar for feature work: add a migration, run it through the same one-shot container.

### Negative / limitations
- Sequential numbers can **collide across concurrent branches**; mitigated (not eliminated) by the
  re-check-before-merge rule.
- Raw SQL means no compile-time query checking (the tradeoff for not adopting sqlc/an ORM yet).
- Down-migrations are authored by hand and are easy to get wrong; they are best-effort for local dev,
  not a production rollback guarantee.

## Revisit when
- The team wants compile-time-checked queries (adopt sqlc) or an ORM for a data-heavy domain.
- Migration-number collisions become frequent enough to warrant timestamp ordering or a merge-queue.
- A domain needs its own schema/database, or Postgres stops fitting a workload (then a new ADR).

## Sources
- `docs/architecture/local-dev.md` (compose `db` / `migrations` services), `docs/processes/github-hygiene.md`
  (migration numbering), epic #1 issues #2 and #4.
