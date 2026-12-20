# ADR: Backend↔frontend contract — code-first OpenAPI + generated TypeScript client

**Status**: Accepted
**Date**: 2026-12-17
**Author**: Jaime Rump

## Context
The React app (`web/`, issue #6) must know the exact shape of the Go API (issue #5) — routes, request
and response types — and that knowledge must **stay in sync** as the API evolves. A developer cloning
the skeleton should get types across the boundary for free, not hand-write and hand-maintain them.

The epic's default proposal is an OpenAPI spec served by the API plus a generated TypeScript client in
`web/`. This ADR commits to that and picks **where the source of truth lives**.

## Decision
- **Code-first OpenAPI, Go is the source of truth.** The API describes its operations in Go; the
  OpenAPI 3.1 spec is **generated from that code**, not hand-written.
- **Generation/serving (Go side): [huma](https://huma.rocks) v2.** Operations are registered with
  `huma.Register` over a standard router (chi via `humachi`, or the stdlib `net/http` mux via
  `humago` — issue #5 finalized this as `humago` over the stdlib `net/http` mux). huma derives request/response JSON Schema from
  Go structs, **auto-generates the OpenAPI 3.1 document, and serves it** (e.g. at `/openapi.json`,
  with interactive docs). Each operation handler stays thin and calls into a service (ADR 0001).
- **Committed spec artifact.** The build also **emits `api/openapi.json`** (from the same huma
  model) and commits it. This file is the stable hand-off to the frontend and the anchor for drift
  detection.
- **Client (web side): [`openapi-typescript`](https://openapi-ts.dev) + `openapi-fetch`.**
  `openapi-typescript` generates types from `api/openapi.json` into `web/src/api/` (a `generate:api`
  npm script); `openapi-fetch` provides a tiny, fully-typed runtime client over those types. No
  hand-written request/response types.
- **Drift is caught, not trusted.** Because the spec is generated, regenerating it and diffing against
  the committed `api/openapi.json` (and the generated TS) detects drift. The **CI job that enforces
  this is out of scope here** — it is issue #9 — but this ADR defines the contract it checks.

## Alternatives considered
- **Spec-first (hand-written `openapi.yaml` as the source of truth, Go server + TS client both
  generated from it).** Rejected for this skeleton — stronger contract but more upfront ceremony and a
  codegen step on the Go side; code-first keeps the Go types authoritative and lowers friction for the
  example wiring. (Chosen explicitly with the maintainer.)
- **Hand-written TypeScript types in `web/`.** Rejected — guaranteed to drift from the API.
- **swaggo/swag (annotation-comment-driven spec).** Rejected in favor of huma: huma derives the schema
  from real Go types (less chance of comments drifting from code) and serves the spec and validation
  without a separate generate step.
- **`@hey-api/openapi-ts` (full SDK generator).** Reasonable alternative; deferred in favor of the
  lighter `openapi-typescript` + `openapi-fetch` (types + a thin typed fetch, minimal generated
  surface). Swap-in is low-cost if a richer SDK is wanted later.
- **GraphQL or tRPC.** Rejected — tRPC assumes a TS backend; GraphQL is heavier than this REST
  skeleton needs. OpenAPI is the natural contract across a Go↔TS boundary.

## Consequences
### Positive
- One source of truth (Go), so the contract can't silently diverge from the implementation.
- The frontend gets end-to-end typed requests/responses with almost no generated runtime code.
- A committed `api/openapi.json` gives a clean, reviewable hand-off and a target for CI drift checks.

### Negative / limitations
- Adopting huma shapes how handlers are written in issue #5 (operations + input/output structs).
- Generated TS in `web/src/api/` is build output that must be regenerated (and is churn in diffs).
- Code-first means the spec is only as good as the Go annotations/types; examples and descriptions
  need deliberate attention.

## Revisit when
- The API grows large enough that a hand-authored, reviewed spec (spec-first) becomes worth the
  ceremony, or an external consumer needs the spec to lead implementation.
- Runtime request/response validation needs outgrow what huma provides.
- The boundary stops being REST (e.g. streaming, GraphQL) — a new contract decision.

## Sources
- huma docs (huma.rocks — BYOR chi/stdlib, `huma.Register`, auto OpenAPI 3.1 + served docs).
- openapi-typescript / openapi-fetch docs (openapi-ts.dev).
- Epic #1 issues #2, #5, #6, and the drift-check issue #9.
