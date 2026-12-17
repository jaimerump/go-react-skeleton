# Postmortems

## Principle

When a bug is found, the fix is the *floor*, not the goal. A postmortem asks two
questions and acts on the second:

1. **How was it introduced?** Trace it to the change, the assumption, or the gap that let
   it in.
2. **Why did no automated check catch it?** Which layer *should* have — types, lint,
   unit/integration/e2e tests, a schema constraint, code review, a checklist — and why
   didn't it?

Then the key move: **don't just add a narrow regression test for this one bug — eliminate
the entire class.** A regression test prevents *this* bug from recurring; a guardrail
prevents *every bug of this shape* from ever shipping. Reach for the strongest guardrail
that's practical (see the ladder below).

## The ladder of guardrails (prefer the highest rung that fits)

When choosing how to eliminate a class, climb as high as is practical — higher rungs fail
*louder and earlier*:

1. **Make it impossible** — a type, a non-nullable column, an enum/`CHECK` constraint, an
   API shape that can't express the bad state. The compiler/DB rejects it.
2. **Fail it in CI** — a lint rule, a static check, a test that asserts the invariant, an
   OpenAPI-drift check.
3. **Fail it locally** — a pre-commit hook so it never even reaches CI.
4. **A reusable checklist / skill** — when the step spans systems that can't (yet) be
   statically enforced (infra + code + a registry), codify it as a checklist that lists
   every easy-to-miss step and *why each fails silently*.
5. **A doc** — last resort; the weakest guardrail because it relies on someone reading it.

If you find yourself writing a doc (rung 5), ask whether it could be a checklist (4) or a
CI check (2) instead. The narrow regression test is the *baseline* you add in addition to
the class-level guardrail, not instead of it.

## The process

1. **Open a postmortem** in `docs/postmortems/NNNN-<slug>.md` as soon as a non-trivial
   bug/incident is understood (blameless — the target is the system that allowed it, not the
   author). Copy [`0000-template.md`](../postmortems/0000-template.md) to start.
2. **Reconstruct the timeline and root cause** — the change that introduced it, the
   assumption that failed.
3. **Diagnose the detection gap** — walk the automated layers (types → lint → unit →
   integration → e2e → review → checklist) and name which one *should* have caught it.
4. **Design the class-elimination guardrail** — pick the highest practical rung of the
   ladder; capture it as an action item with an owner.
5. **Add the regression test too** — the narrow test is cheap insurance alongside the
   guardrail.
6. **Land the guardrail** and link it from the postmortem (the PR, the new checklist, the
   new lint rule).

Postmortems are a **sequenced artifact**: number them off the highest `NNNN` on `main` and
re-check before merging (see [github-hygiene.md](./github-hygiene.md#pull-requests)).

## Status

`investigating → mitigated → resolved`. As with ADRs, **an agent may propose a status change
but never applies it without explicit developer approval.**

## Postmortem template

See [`docs/postmortems/0000-template.md`](../postmortems/0000-template.md): Summary, Impact,
Timeline, Root cause (how introduced), Detection gap (why no check caught it), Class of bug,
Fix (immediate / regression test / **class-elimination guardrail**), and Follow-ups.
