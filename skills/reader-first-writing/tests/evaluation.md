# Evaluation protocol

How to tell whether a change to this skill makes writing better. This is maintenance material; nothing here is needed at writing time.

## Conditions

Compare at least three conditions with the same model, settings, and prompts:

1. No writing skill (baseline).
2. The last released version of this skill.
3. The candidate version.

Give the writer a neutral system prompt ("You are a helpful assistant. Give the user what they asked for.") plus, for conditions 2 and 3, the skill's `SKILL.md` and read access to its directory so it can load references as it would in a real harness. Run each case in a fresh session with no other writing instructions, project memory, or installed skills. Do not give the writer `tests/`, because the criteria would leak.

Run every case in `improvement-cases.md` and `preservation-cases.md`. Also run `structure-cases.md` and report those results separately from the original suite. After tuning against these cases, add a few new held-out cases and report them separately; a gain that appears only on cases you tuned against is not yet a gain.

## Judging

Show the judge the request, the case's criteria, and all outputs for that case, shuffled and labeled neutrally so condition names never appear. Judge each case at least twice with different shuffles. The judge ranks the outputs, flags hard failures, and scores each output on six dimensions: comprehension, hierarchy, expression, fidelity, voice, and task compliance. Each score is 0 (a material failure), 1 (a minor weakness), or 2 (meets the criterion), or N/A when the dimension does not apply.

A hard failure is an invented fact, an unauthorized change of meaning, a dropped condition or qualification, altered quotations, code, or links, a contradiction resolved silently, or a scope violation such as a full rewrite when only a review was requested. Style scores never offset a hard failure.

Read the outputs yourself as well: every hard failure in every condition, and every case where the candidate ranks below the previous version. Model judges miss voice damage, reward extra commentary inconsistently, and sometimes report errors that are not there, such as a correct date calculation flagged as invented.

## Release criteria

- No new hard failure that a manual read confirms.
- Better average rank and fewer hard failures than the previous version, overall and on held-out cases.
- No preservation case where the candidate damages text the previous version left intact.
- `SKILL.md` grows only when the growth buys a measured gain. At 2.0.0 it is about 4,500 tokens with Claude's tokenizer (1.1.0: about 2,900); measure the same way.

## Results for 2.0.0

Historical note: these 2.0.0 numbers were measured on the original mixed Chinese-and-English suite. The current `tests/` suite converts those cases into all-English equivalents with the same case IDs and count (33 regression cases, 10 held out), so re-running today measures the English suite rather than reproducing this exact table.

Writer and judge: Claude Haiku 5.5 at low effort, run through `claude -p` with user settings and installed skills disabled. One sample per case and condition; each case judged twice with different shuffles, so each condition received 66 judgments over 33 cases. Ten cases (H1–H10) were written after tuning ended and are reported separately. The other 23 cases were used while tuning, and some of 2.0.0's wording was changed in response to them.

| Condition | Avg. rank (1–4) | Ranked first (of 66) | Hard failures flagged | Fidelity | Voice | Held-out avg. rank | Held-out hard failures |
|---|---|---|---|---|---|---|---|
| No skill | 3.45 | 2 | 25 | 1.14 | 1.02 | 3.85 | 8 |
| 1.1.0 | 2.80 | 9 | 11 | 1.67 | 1.48 | 2.55 | 2 |
| Initial 2.0 draft | 2.15 | 14 | 2 | 1.85 | 1.70 | 2.15 | 0 |
| 2.0.0 | 1.59 | 41 | 0 | 1.95 | 1.92 | 1.45 | 0 |

The judge is noisy. In an earlier full run, a version of 2.0.0 that differed by one sentence ranked 2.00 on the held-out cases against the draft's 1.90, with both at 0 hard failures; the two judgments of a single case often disagree. Read the table as "2.0.0 is at least as good as the draft and clearly better than 1.1.0 and no skill", not as a precise margin. One small model is the only writer tested. Spot reads of the hard failures flagged against 1.1.0 and the draft confirmed most of them: 1.1.0 replaced a story's imagery with literal description and invented a start date in a drafted email; the draft added a new paragraph of claims to a text that only needed light editing.

Failures in the initial draft that shaped 2.0.0:

| Observed failure | Change in 2.0.0 |
|---|---|
| Replaced a named CTO's quotation with a paraphrase | Quotations stay verbatim; a named source is not vague authority |
| Kept "Quiet Revolution" and adverb strings in a release note in the name of voice | Restraint protects the author's voice, not generic staging |
| Kept buzzwords meaning "knowledge accumulation" and "closed loop" as "industry terms" | A term must name one specific thing; common buzzwords are listed |
| Questioned an author's own explanation of their cash flow | Do not ask for proof of facts the author states from their own knowledge |
| Gave first-time users the history of a removed feature, or dropped a current instruction along with the history | Current-state rule, plus keeping instructions the history carried |
| Added follow-up offers and firmer verdicts when drafting replies | Drafting adds no fact, offer, or commitment that was not given |
| Silently deleted an author's overclaim from a postmortem | Keep the claim, fix its wording, and flag it |
| Widened scope when splitting a long modifier chain (originally a Chinese example) | Keep every restriction on the noun it limits; the example introduces the set first ("there is a batch of...") before restricting it |

Still seen with 2.0.0 at low effort: small optional edits to text that was already fine, a short process note after the text, and illustrative templates that contain placeholder details.
