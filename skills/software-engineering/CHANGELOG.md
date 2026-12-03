# Changelog

## 1.3.3 — 2026-12-03
- Opening: resolve ambiguity from evidence first, surface assumptions that materially affect behavior or risk, and proceed on reasonable, reversible ones. No longer scoped to existing codebases only.
- Rule 1: distinguish the requested outcome from a suggested implementation; prefer a simpler approach that meets the same requirements.
- Rule 2: define observable success criteria before a nontrivial edit and pair milestones with checks that can fail.
- Rule 3: every new abstraction, configuration option, or dependency must address a concrete requirement; handle failures from actual contracts and operating conditions, counting untrusted input at a trust boundary as actual.
- Rule 9: continue until the success criteria are met or an evidenced blocker remains.
- Rule 10: every substantive change must trace to the request, necessary integration, an invariant, cleanup caused by the work, or a rule-4 restructure; revert incidental edits and preserve unrelated code, comments, and formatting.

## 1.3.2 — 2026-11-09
- Removed the assumption that SOUL owns objectives, approvals, and reporting; the skill now defers to task instructions, user authorization, and existing architectural decisions in any harness, and escalates only when authorization is insufficient, requirements conflict, or a material decision needs the user.
- Rule 2: load `software-architecture` when the task requires a structural decision, including one found during implementation; skip it when the change fits existing boundaries. Replaces "raise the decision through SOUL".
- `high-risk-boundaries.md` and the eval plan no longer name SOUL.

## 1.3.0 — 2026-11-08
- Rule 2: list the sites that must change in step (parallel handlers, registrations, serializers, mirrored validation, and schema or contract documents the project requires to move with the code).
- Rule 4: search for an existing helper before adding one; restructure a touched unit instead of appending another branch or near-copy, including code an agent wrote earlier; keep the rationale and rejected alternative for non-obvious choices in the project's authoritative location.
- Rule 10: compare touched units against their pre-change state; delete the superseded implementation and the helpers or flags it leaves unused in the same change.
- Added eval cases N11, P11, P12 and per-step trajectory metrics to the sequential-maintenance test. Rationale in `research/software-engineering-v1.3.md`.

## 1.2.1 — 2026-11-04
- Restored the 59-character activation line; the 1.2.0 description was clipped in the Hermes skill index.

## 1.2.0 — 2026-11-04
- Reframed from mainly failure guards into a balanced implementation standard: assess actual behavior, define a coherent behavioral slice, design the local contract, build with the repository's existing vocabulary and boundaries.
- Consolidated overlapping guardrails; kept the conditional diagnosis and high-risk references.
- Added a regression/ablation evaluation plan.

Repository split out of n0ctx/engineering-skills on 2026-11-05; earlier history is preserved.
