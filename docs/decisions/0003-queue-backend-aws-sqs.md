# ADR: Queue backend — AWS SQS (LocalStack in dev)

**Status**: Accepted
**Date**: 2026-12-17
**Author**: Jaime Rump

## Context
The skeleton ships a queue-processor (`api/cmd/worker`, issue #5) so feature work has a ready pattern
for asynchronous/background jobs. Two needs drive the choice: a **managed, low-ops queue** for
production, and a way for a developer to **run the whole stack locally with no real AWS account**
(epic #1's "clone and `tilt up`" promise).

## Decision
- **Production queue backend: AWS SQS.** The worker consumes messages from an SQS queue using the
  **AWS SDK for Go v2** (`github.com/aws/aws-sdk-go-v2`).
- **Dev: LocalStack mocks SQS (and S3).** `docs/architecture/local-dev.md` already specifies a
  `localstack` service (`SERVICES=sqs,s3`) plus a one-shot `localstack-init` that provisions the
  world. The AWS SDK is pointed at it with `AWS_ENDPOINT_URL=http://localstack:4566` and dummy
  `test`/`test` credentials; **no application code branches on environment** — only env vars differ.
- **Queue topology:** a main work queue plus a **dead-letter queue (DLQ)** with a redrive policy
  (`maxReceiveCount`), created by `localstack-init` in dev and by infrastructure-as-code in real
  environments.
- **Worker loop shape:** long-poll `ReceiveMessage` → dispatch to a handler that calls into a service
  (ADR 0001) → `DeleteMessage` on success. On failure the message is **not** deleted; SQS redelivers
  after the visibility timeout, and after `maxReceiveCount` attempts it lands in the DLQ. The loop
  itself is thin; all logic lives in services.
- **Delivery contract:** SQS standard queues are **at-least-once with no ordering guarantee**, so job
  handlers **must be idempotent**. This is a documented constraint for every job the skeleton hosts.

## Alternatives considered
- **A Postgres-backed queue** (e.g. a `jobs` table + `SELECT … FOR UPDATE SKIP LOCKED`). Rejected —
  reuses the existing DB but reinvents visibility timeouts, DLQs, and scaling; SQS gives those for free.
- **Redis / RabbitMQ / Kafka.** Rejected — each adds an operational component the skeleton would have
  to run and mock. SQS is fully managed and is named by the issue.
- **Real AWS in local dev.** Rejected — requires accounts/credentials/cost and breaks offline work.
  LocalStack keeps dev self-contained; the SDK code path is identical.
- **A cloud-agnostic queue abstraction layer now.** Deferred (YAGNI) — the thin worker loop plus
  logic-in-services already isolates SQS; an interface can be extracted later if a second backend is
  ever needed.

## Consequences
### Positive
- Managed, cheap, low-ops in production; redrive/DLQ semantics come built-in.
- Fully offline local dev via LocalStack with **no code difference** from production.
- The worker stays a thin consumer; retries and poison-message handling are delegated to SQS.

### Negative / limitations
- **At-least-once + unordered** — handlers must be idempotent, and strict ordering needs FIFO queues
  (a future change).
- **AWS SDK coupling** in the worker (mitigated: logic is in services, the SDK touches only the loop).
- **LocalStack is not 100% faithful** to SQS; subtle behaviors may differ from the real service.
- Operating the queue in real environments requires IaC to create the queue/DLQ/redrive policy
  (out of scope for this skeleton's local story).

## Revisit when
- Jobs need **strict ordering or exactly-once-ish** semantics → SQS FIFO queues (new decision).
- Throughput, latency, or fan-out needs exceed SQS limits (consider Kafka/Kinesis).
- A second deployment target requires cloud-agnostic queueing → extract a queue interface.

## Sources
- `docs/architecture/local-dev.md` ("LocalStack + SQS/S3"), epic #1 issues #2, #4, #5, #10.
