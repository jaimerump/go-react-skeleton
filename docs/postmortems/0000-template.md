# Postmortem: <short title>

**Date**: <YYYY-MM-DD>
**Author**: <name>
**Severity**: <low|med|high|critical>
**Status**: <investigating | mitigated | resolved>

> Copy this file to `NNNN-<slug>.md`, using the next number after the highest postmortem on
> `main`. Re-check the number before merging (see docs/processes/github-hygiene.md).

## Summary
One or two sentences: what broke, blast radius, how long.

## Impact
Who/what was affected, for how long, and how it was noticed (a user? an alert? by luck?).

## Timeline
- <time> — <event> (introduced, deployed, detected, mitigated, resolved)

## Root cause — how it was introduced
The change/assumption/gap that let it in. Link the commit/PR.

## Detection gap — why no automated check caught it
Walk the layers (types, lint, unit, integration, e2e, review, checklist). Name the layer
that should have caught it and why it didn't.

## Class of bug
Describe the *general* shape, not just this instance. "Any X that forgets Y silently no-ops."

## Fix
- [ ] Immediate fix / mitigation
- [ ] Narrow regression test (baseline)
- [ ] **Class-elimination guardrail** (ladder rung + link): type/constraint | CI or lint
      check | pre-commit | reusable checklist/skill

## Follow-ups
Owner + link for each action item.
