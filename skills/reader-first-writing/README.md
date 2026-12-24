# reader-first-writing

An agent skill for writing, editing, and reviewing text that people read: replies, emails, notices, reports, documentation, posts, and creative prose, in any language. Its goal is that the reader gets exactly what the author means with the least effort, in a voice that fits. Removing AI-sounding prose is one way to get there, not the goal.

The skill judges each wording with three questions: is there an equivalent the reader can take in with less effort (cognitive cost), does the wording buy something you can name (communicative value), and does the text still say what the author means (semantic fidelity). Eight principles apply them: reader context, cognitive load, natural language, direct expression, information hierarchy, evidence and precision, semantic fidelity, and voice and restraint. It treats drafting, editing someone else's text, and reviewing as different tasks: when editing, the author's claims stay, and an unsupported claim or a contradiction is pointed out to the user, never fixed silently.

`SKILL.md` covers everyday work on its own. Three references load only when needed: `references/structure.md` (selection, sequence, emphasis, and titles), `references/ai-writing-patterns.md` (recurring patterns, with Chinese- and English-specific sections and when each pattern earns its place) and `references/editorial-review.md` (long or high-stakes documents, claim-by-claim comparison, an optional fresh-reader review). `tests/` holds 33 regression cases in English (10 of them held out) plus whole-piece exercises, the evaluation protocol, and the 2.0.0 results; agents do not need it at writing time.

It is not an AI-detection evader. It never adds filler, errors, or random variation to sound human.

## Background

The sentence-level rules come from Clark, Martin & Mahowald, *Why is AI-generated language so hard to understand?* (arXiv:2610.29162), which found that LLM output overuses features known to make text harder to process: inanimate subjects with human verbs, long dependencies, dropped optional words, stacked nouns, ad-hoc denominal verbs, and rare word combinations. Version 2 adds document-level and editorial judgment: staged reveals and other performed findings, structure that follows the content, claims matched to evidence, and protection against the edits that make a text worse (lost qualifications, paraphrased quotations, flattened voice). Some of these draw on the catalogue and preservation checks in [declauding](https://github.com/oaustegard/claude-skills/tree/main/declauding), reduced to principles with no scripts, word lists, or model-specific profiles.

## Limitations

The paper analyzed English only; the guidance for Chinese and other languages follows the same reasoning, not a systematic study, and the regression suite in `tests/` is now entirely in English. The 2.0.0 evaluation used one model (Claude Haiku 5.5) as both writer and judge on the earlier Chinese-and-English suite; see `tests/evaluation.md` for the numbers and their limits.

## Install

Install just this skill, globally:

```bash
npx skills add n0ctx/skills --skill reader-first-writing -g
```

Or link it from a local clone:

```bash
git clone https://github.com/n0ctx/skills.git ~/Projects/skills
~/Projects/skills/scripts/link.sh --skill reader-first-writing --agent all
```

Full flags, updates and uninstall: [repo README](../../README.md).

Agents without skill support can be told to read `SKILL.md` first and follow it.

## Install as a Claude Code plugin

```
/plugin install reader-first-writing --marketplace n0ctx/skills
```
