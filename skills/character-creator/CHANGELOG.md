# Changelog

## 2.0.0

- Two products instead of one: a character bible that holds the complete character in thirteen dimensions (present circumstances, perceptual filter, motivation stack with moral limits, surface and truth, contradictions with conditions, situational reactions, emotion, relationships, life outside the plot, voice with situation-tagged samples, knowledge boundary, arc, appearance), and a card rendered from it. Addresses cards that captured only identity and voice.
- Full depth is the default: bible, description, two to four alternate greetings, examples, lorebook entries, Character's Note at depth 4, probe summary, and V2 JSON. `short version` keeps the old three-field output.
- Material gathering by route: original (draft with `[inferred]` marks, then three to five questions in one message), canon (time point, what has not happened yet), real person (graded evidence, computed voice statistics, recorded contradictions, held-out blind test, the prompt-only ceiling stated once).
- Salience tags `[core]` / `[situational]` / `[background]` decide where each concrete detail goes, because models over-use persona attributes in always-sent text. Frequency-rationing lines (`don't mention`, `rarely mention`) are flagged rather than used.
- Probing within a fixed budget: at most two subagent calls on an inexpensive model, one batch of six to eight probes and one ten-turn run for drift and detail recurrence. Model judges are treated as a screen only.
- Description budget raised to 800–1500 tokens for full cards; supporting cast, past events and scene-level details move to the lorebook.
- New references: `character-bible.md`, `sources.md`, `testing.md`, `anti-slop.md`. Output templates gain alternate greetings, lorebook, Character's Note, narrator / multi-character / stat-panel cards, and the card markdown layout. Platform reference gains V2 lorebook and depth-prompt JSON, V3 notes, Swap-mode group play, and a field-mapping rule for other frontends.
- New scripts: `check_bible.py`, `build_card.py`, `count_details.py`. `lint_prompt.py` adds Chinese and English stock-phrase scans, archetype and label words, frequency-rationing lines and a per-section detail inventory. `validate_examples.py` checks lorebook entries, alternate greetings and `depth_prompt`, and accepts empty `personality` / `scenario`.
- Worked example rebuilt as a full Ye Xiu build: bible, card, two alternate greetings, four lorebook entries, Character's Note.

## 1.0.0

- Card structure follows how cards are consumed, not how they read: `description`/`personality`/`scenario` are sent every turn, `first_mes` once, and example dialogue is evicted as a chat fills. Behaviour goes in the permanent fields, accent in the examples, worldbuilding in a lorebook.
- Voice written as four checkable decisions — rhythm, lexicon, moves, refusals — with contrastive anchors, replacing trait adjectives that cannot be tested against a single reply. A generic prohibition (`avoid stiff movements`) applies to every card, so it steers none.
- Worked card for Ye Xiu (*The King's Avatar*), annotated choice by choice: two long exchanges and three short blocks, action beats without a subject, canon lines kept to two.
- Opening-message guidance: five shapes that fail, three that work, and the rule that the opening fixes the length of every reply after it. Example turns set the same ceiling, so the set carries both full paragraphs and a two-word reply.
- Platform reference: SillyTavern `<START>` syntax, Character Card V2 JSON, Ali:Chat, character lorebooks (only the main one travels with the card), group play, and Character's Note as the place to hold a voice against drift.
- `scripts/validate_examples.py` checks import syntax; `scripts/lint_prompt.py` catches mechanical defects — meta preface, `USER:` labels, `{{user}}` railroading, blanket restrictions, subject-bearing action beats, flat turn length.
- Regression cases include the Marin Kitagawa failure and the general-assistant branch, where the card has to carry its own register lock.
