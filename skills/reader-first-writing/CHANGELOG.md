# Changelog

## Unreleased

- Convert the regression and preservation suite in `tests/` to an all-English test suite: the Chinese-language cases are now equivalent English cases and criteria, and the Chinese examples in `SKILL.md`, `references/ai-writing-patterns.md` (still covering Chinese conventions in English prose), `references/structure.md`, and `tests/evaluation.md` are given in English. Counts and case IDs are unchanged: 33 regression cases (10 held out) plus 3 whole-piece exercises. The 2.0.0 evaluation numbers were measured on the earlier Chinese-and-English suite.

## 2.1.0

- Choose material, order, emphasis, and titles before line editing. Add worked contrasts, structural review checks, and separate whole-piece exercises.

## 2.0.0

- Scope widens from sentence-level readability to the whole job of writing and editing for a reader: context, structure, evidence, fidelity, and voice. Eight principles replace the nine sentence rules, organized under three questions: cognitive cost, communicative value, and semantic fidelity.
- Drafting, editing, and reviewing are separate tasks, and editing distinguishes "polish" (sentences only), "make it clearer" (structure too), and "shorten" (omission allowed). When editing, the author's claims stay: an unsupported claim or a contradiction is kept and pointed out to the user, not fixed silently, and the author's own factual statements are not questioned. Drafting adds no fact, offer, or commitment the user did not give.
- An explicit order for conflicts: the user's requirements, then accuracy (fidelity to the source when editing, to the evidence when drafting), then the reader's understanding, then voice, then brevity.
- New rules for staged writing (manufactured contrast, suspense set-ups, headings that sell instead of naming the content, adjective and adverb strings, closing morals), with the cases where a contrast or figure earns its place; for information hierarchy; for matching claims to evidence without hedging everything; and for documentation that describes the current state, not its history.
- Semantic fidelity lists what every revision must keep, including quantifiers, comparison groups, modality, tense, and attribution. Quotations stay verbatim: a named person's quote is not vague authority.
- Voice and restraint protect the author's voice but not generic staging, and leaving a good text unchanged is a correct result.
- The 1.x sentence rules stay: personification, subject–verb distance, pre-noun modifier chains, no stacks of three or more nouns, predictive words, denominal and jargon verbs, coined phrases, the missing premise, and decoration in place of explanation. Two are narrowed on purpose: a subject the language lets you drop is restored only when its referent is unclear, and personification in fiction or personal writing counts as voice. Splitting a modifier chain must keep every restriction on its noun.
- New on-demand references: `references/ai-writing-patterns.md` (patterns with when each earns its place, plus Chinese- and English-specific sections) and `references/editorial-review.md` (long or high-stakes documents, claim-by-claim comparison, optional fresh-reader review).
- New `tests/`: 33 regression cases, 10 of them held out from tuning, originally in Chinese and English (now converted to English equivalents) covering edits, drafting, summaries, reviews, and preservation, with the evaluation protocol and the 2.0.0 results.
- Fixes the 1.1.0 version mismatch between `SKILL.md` and `plugin.json`.

## 1.1.0

- Require a missing premise before the sentence that depends on it, and drop metaphors or spoken phrases that add no distinction.

## 1.0.0

- First release: sentence-level readability rules based on arXiv:2610.29162.
