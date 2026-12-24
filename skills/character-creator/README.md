# character-creator

An agent skill for building AI roleplay characters that are complete and hold up in play: a character bible, a Character Card V2 rendered from it (description, openings, example dialogue, lorebook, Character's Note), and a cheap probe run that checks the card before the user plays it. Also produces one plain prompt for a general assistant.

Four ideas carry most of it:

- **Completeness lives in the bible, playability in the card.** The bible covers thirteen dimensions — present circumstances, perceptual filter, motivations and moral limits, surface and truth, contradictions with their conditions, reactions under pressure, emotion, relationships, life outside the plot, voice, knowledge boundary, arc, appearance — each written as behaviour you could check against one reply. The card compresses it: what the character must never lose goes into fields sent every turn, depth that matters only in some scenes goes into the lorebook.
- **Models lose motivation first and over-use every detail they are given.** Thin cards fail where role-play benchmarks find models weakest: values under pressure, emotion, knowledge boundaries, change over time. And every concrete detail in an always-sent field resurfaces turn after turn, so each detail is tagged by how often it should appear and placed accordingly.
- **Voice is decisions, not adjectives, and length is contagious.** Rhythm, lexicon, moves and refusals can be checked; `aloof` cannot. The opening and the example turns set how long every later reply will be.
- **Test it before the user does.** At most two subagent calls per card: a batch of probes (provocation, dilemma, flattery, an unknowable question, a false shared memory) and a ten-turn run checked for drift and detail recurrence.

Three routes for gathering material: original characters (draft, then ask the user three to five questions), canon characters (time point and knowledge boundary), and real people including "distill me" (graded evidence, computed voice statistics, recorded contradictions, held-out blind test, the prompt-only ceiling stated plainly).

Ships with a worked build for Ye Xiu (*The King's Avatar*) from bible to lorebook, annotated choice by choice, and five scripts: `check_bible.py` (bible completeness), `lint_prompt.py` (meta preface, `{{user}}` railroading, stock phrasing in Chinese and English, archetype labels, frequency-rationing lines, a detail inventory), `validate_examples.py` (`mes_example` and V2 JSON incl. lorebook), `build_card.py` (card markdown → V2 JSON), `count_details.py` (detail recurrence in a transcript).

## Install

Install just this skill, globally:

```bash
npx skills add n0ctx/skills --skill character-creator -g
```

Or link it from a local clone:

```bash
git clone https://github.com/n0ctx/skills.git ~/Projects/skills
~/Projects/skills/scripts/link.sh --skill character-creator --agent all
```

Full flags, updates and uninstall: [repo README](../../README.md).

Agents without skill support can be told to read `SKILL.md` first and follow it.

## Install as a Claude Code plugin

```
/plugin install character-creator --marketplace n0ctx/skills
```
