# Architecture Decision Records (ADRs)

## Principle

Any **significant architectural change** — a new service, a new vendor, a new datastore, a
scaling strategy, a boundary change — gets a short record explaining *why we decided the
way we did*, written when the decision is made (not reconstructed months later). The record
exists so future engineers can understand the reasoning, and so the team doesn't
relitigate a settled decision without new information.

Beyond "what we chose," a good ADR captures four things every time:

- **The customer requirement(s) that sparked it** — the real-world need driving the change,
  so the decision stays anchored to *why*, not just *what*.
- **Options considered** — the alternatives and why they lost (so nobody re-proposes a
  rejected option without new information).
- **Limitations of the chosen approach** — the honest downsides/risks you're accepting.
- **When to revisit** — the concrete conditions (scale thresholds, new requirements, cost)
  that should reopen the decision. This turns "we'll deal with it later" into a trigger.

## The process

1. **Write the ADR when the decision is made** (during or alongside the implementing PR),
   in `docs/decisions/NNNN-<slug>.md`. Copy [`0000-template.md`](../decisions/0000-template.md)
   as the starting point.
2. **Numbering.** ADRs are sequenced off `main`: take the highest `NNNN` currently on `main`
   and use the next number. This is a sequenced artifact — re-check the number before merging
   and renumber above `main`'s latest if something landed first (see
   [github-hygiene.md](./github-hygiene.md#pull-requests)).
3. **Status lifecycle:** `Proposed → Accepted → (later) Superseded by <link>`. Never edit a
   decided ADR to reverse it — supersede it with a new one that links back.
4. **Keep it short** — a page or two.

> **Changing status requires developer approval.** When a PR introduces an ADR, an agent may
> *propose* moving it from `Proposed` to `Accepted`, but the developer decides. Never flip the
> status on your own.

## ADR template

See [`docs/decisions/0000-template.md`](../decisions/0000-template.md). It has these sections:
Context (including the customer requirement), Decision, Alternatives considered, Consequences
(positive / negative & limitations), Revisit when, and optional Implementation / Sources.

> **What counts as "significant"?** A new service or worker; adopting/swapping a vendor (auth,
> email, SMS, LLM, a queue backend); a new datastore or a schema/boundary change that's hard to
> reverse; a scaling or security posture change. When in doubt, if a future engineer would ask
> "why is it like this?", write the ADR.
