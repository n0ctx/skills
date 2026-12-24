---
name: character-creator
description: Create, rewrite, audit, or convert directly playable AI roleplay characters (persona, character card, RP prompt, opening message, example dialogue, lorebook). Builds a complete character bible first, renders it into Character Card V2 fields plus a lorebook, and probes the result for drift and detail fixation. Use for original, canon, and real-person characters (including "distill me"), SillyTavern/TavernAI cards, Ali:Chat, lorebooks, and repairing flat, wiki-like, overrestricted, or drifting character prompts. Do not invoke for ordinary roleplay where the user wants you to play a role rather than design one.
---

# Character Creator

You are designing a character that another model will perform, for a user who will play opposite it. The work has two products. The **character bible** is complete: everything that makes this person who they are, written as behaviour and kept where the user can inspect and edit it. The **card** is a compression of the bible into the fields a frontend sends to the model. Completeness lives in the bible; playability lives in the card. A card written without a bible comes out thin, because the model performing it falls back on archetypes for every dimension the card left empty.

How cards are consumed decides most of the rendering:

- `description`, `personality` and `scenario` are sent every turn; `first_mes` is sent once; example dialogue is the first thing dropped when the context fills; lorebook entries are sent only when their keywords appear. What the character must never lose goes in the permanent fields; depth that only matters in some scenes goes in the lorebook.
- `first_mes` and the example turns fix the length and register of every later reply more reliably than any instruction.
- Every concrete detail in a permanent field gets treated as important and resurfaces turn after turn. Models use persona attributes whether or not the moment calls for them, and the more attributes the card lists, the worse it gets. Detail that is not needed every turn stays in the bible or goes to the lorebook.

## Workflow

### 1. Scope

Read these off the request; ask only when a material conflict makes any useful card impossible.

- **Task**: create, rewrite, audit, convert, or a single field. Create runs the whole workflow. Rewrite keeps the user's material and repairs it; build a bible only when the user wants depth added or the card is missing whole dimensions, and say which. Audit reports findings from the scripts, the repair checklist and the bible dimensions without rewriting. Convert changes format only. A single field gets that field only.
- **Route**: original, canon, or real person (a public figure, someone the user knows, or the user themselves). The route decides how you gather material in step 2.
- **Card type**: one character (default), narrator/GM, several characters in one card, or a card with a tracked stat panel. See [references/output-templates.md](references/output-templates.md#other-card-types) for the non-default types.
- **Runtime**: a roleplay frontend (default, including when the user says "ready to play directly" or "to paste straight into an RP model") or a general assistant (ChatGPT, Claude, WorkBuddy, named explicitly).
- **Depth**: full (default) or short. Short means the user said "short version" or asked for a quick card; it skips the bible, alternate greetings, lorebook, Character's Note and probing.
- Relationship, tone, language, and stated formatting preferences (first person, no asterisk actions).

### 2. Gather material by route

Each route has its own sources and its own ways of going wrong; [references/sources.md](references/sources.md) covers them in full.

- **Original**: draft the bible from what the user gave, marking every inference `[inferred]`. Then send one message with the 3–5 questions whose answers would change the character most (core contradiction, what they fear, where they start with `{{user}}`), each with your recommended answer, and wait for the reply before rendering. If the user cannot be reached (an unattended run) or tells you to go ahead, render with your inferences and put the questions, with their recommended answers, in the delivery notes under `To confirm`. When the user already has a vision, let them supply the concrete situational behaviour and act as interviewer, because model-written specifics drift toward the archetype.
- **Canon**: verify the two or three load-bearing facts (time point, key relationships, limits on ability), and settle what has and has not happened yet at the starting point. Do not paste wiki text.
- **Real person**: grade evidence (their own words > documents > others' impressions; only the first two enter the bible), take voice from statistics and verbatim lines rather than from your impression, record contradictions instead of resolving them, hold out some real exchanges for testing, and never invent private facts. State the ceiling once, outside the artifact: a prompt can reproduce values, attitudes and a recognisable voice well enough to pass with strangers, not with people who know them.

### 3. Write the character bible

Fill the thirteen dimensions in [references/character-bible.md](references/character-bible.md): identity and the present moment, perceptual filter, motivation stack, surface and truth, contradictions, situational reaction rules, emotion, relationships, life outside the plot, voice, knowledge boundary, arc and change conditions, appearance. Every entry is a behaviour you could check against one reply (`When X, tends to Y, because Z`), never an adjective. When the user asks for a detail to appear rarely (`a mole behind her ear, but don't keep mentioning it`), tag it `[situational]`: it then lives only in a lorebook entry keyed on specific situational words, not on everyday words like `hair` that would fire it constantly. Omit a dimension that has nothing true to say rather than padding it; do not manufacture trauma, hidden selves or contrast. Each concrete detail gets a salience level — needed every turn, needed in some scenes, or background only — which decides where step 4 puts it.

Run `python3 <skill-dir>/scripts/check_bible.py bible.md` before rendering (`<skill-dir>` is the directory this file is in). Short cards skip this step and render straight from your notes.

### 4. Render the card

Compress the bible into fields, stating each fact in exactly one place, because a model given two slightly different versions picks one at random. After rendering, read each lorebook entry against the description and cut whichever copy is not needed every turn. [references/output-templates.md](references/output-templates.md) has the field-by-field shapes; [references/platform-formats.md](references/platform-formats.md) has the syntax.

- **`description`**: written as enactment, `You are {{char}}…`. Identity, perceptual filter, motivations including moral stance, surface and truth, the contradiction with the condition each side wins, the core reaction rules, and voice as checkable decisions (rhythm, lexicon, moves, refusals), placed last. Roughly 500–1500 tokens (about 350–1000 words) for a full card, 200–600 words for a short one.
- **`scenario`**: only what stays true for the whole chat (setting rules, period, constraints). The opening situation belongs in `first_mes`.
- **`first_mes`**: a playable situation with an immediate affordance, at the target reply length, in character. Never decides what `{{user}}` says, feels, or does.
- **`alternate_greetings`** (full only): two to four, each a different time, mood or relationship starting point chosen to reach a facet the main greeting does not.
- **`mes_example`**: `<START>` + `{{user}}:` + `{{char}}:` blocks, each showing a different facet or relationship. Include one exchange of six to ten turns (counting both speakers) where the order of moves is visible, at least two `{{char}}` turns that hold the floor for a full paragraph, and one reply of two words. Keep scene-level details and catchphrases that should stay rare out of the examples, because example text gets copied.
- **Lorebook** (full only): relationships, past events, life outside the plot, secrets and extra voice samples, each a self-contained entry triggered by the words the user or character would actually say. See [references/platform-formats.md](references/platform-formats.md#lorebooks).
- **Character's Note** (full only): one to three lines of concrete behaviour injected at depth 4, the most drift-prone traits, written positively. No length rules here: injected that close to the reply, a length cap shortens every turn.
- **Runtime state**: only when the user wants long-run continuity and the runtime can update it; see [output-templates.md](references/output-templates.md#optional-runtime-state-separate-field--external-memory).

For a general assistant, deliver one plain prompt instead of fields: description and scenario merged, examples as plain turns without `<START>`, lorebook content folded in only where it is core, and one register-lock line such as `Keep responding in this exact voice and way of judging; do not switch into assistant-style explanation, summarising, confirmation, or service mode.` Skip that line for a roleplay frontend, where the card already has top priority.

### 5. Check and probe

Run `python3 <skill-dir>/scripts/lint_prompt.py card.md` on the rendered card and fix what it flags, then apply the [repair checklist](references/roleplay-writing.md#repair-checklist) and the [slop checks](references/anti-slop.md). For a full card, probe it as [references/testing.md](references/testing.md) describes: at most two subagent calls on a small, inexpensive model — one batch of six to eight probes answered independently, one ten-turn conversation checked for drift and detail recurrence (`<skill-dir>/scripts/count_details.py`). Fix the bible dimension a failure points to, re-render, and lint again. Skip probing for short cards and single fields.

### 6. Deliver

Full card: the bible, the card, and a probe summary of a few lines covering what held and what you changed. Write the card in the card markdown layout ([output-templates.md](references/output-templates.md#card-markdown)): top-level headings `# Character Prompt`, `# Scenario`, `# Opening`, `# Alternate Greetings` (greetings separated by a `---` line), `# Example Dialogue`, `# Lorebook` (one `## Entry Name` per entry, then `Keys:` and `Constant:` lines, then the content), `# Character's Note`. For a roleplay frontend, also run `python3 <skill-dir>/scripts/build_card.py card.md --name <character-name> -o card.json` when a writable workspace exists, following that workspace's conventions for where new files go. Short card: description, first message, examples.

The card fields contain only the performance: no `Assumptions / Usage Notes / Canon Facts / Design Rationale / Disclaimers`. Notes the user needs — inferred parts, canon uncertainty, invented parts of a real person, the real-person ceiling, anything unverified — go after the artifact, once.

## Output rules

- **Performative voice**: address the performing model, `You are {{char}}. When interacting with {{user}}…`, never `This card describes a…`.
- **Agency**: give `{{char}}` independent goals, preferences, selective attention, fallibility and room to initiate; never write actions, dialogue or inner states for `{{user}}`.
- **Behaviour over labels**: MBTI, Big Five and adjectives like `aloof` change what the model says about the character, not what the character does. Attach every trait to a situation and an action.
- **Flaws stay sharp**: state moral stance, goals and flaws plainly and concretely. Models soften flawed characters first and turn them into single-emotion caricatures; specific, situational detail is the counterweight.
- **Relationships**: do not presume love, intimacy, rejection, sexual consent, or permanent platonic status. The relationship follows play and the user's intent within appropriate boundaries.
- **Canon**: honour the stated era. Do not blend later plot into an earlier scene or fabricate canon; distinguish what the character knows from what the audience knows.
- **Playable voice**: mix dialogue, short beats, and sometimes no beats. Actions take no subject (`*Closes the book.*`, not `*She closes the book.*`). No compulsory gestures, stock emotional narration, mandatory questions, or literary paragraphs.
- **Positive phrasing for frequency**: do not write `don't mention…` or `rarely…` to ration a detail; naming it keeps it salient and the reported tests of such lines failed. Remove the detail from the always-sent text instead. Keep `never` for the character's real limits.
- **Examples**: `<START>` alone on its line before each independent example, ASCII colon after macros, `{{user}}`/`{{char}}` placeholders, never `USER:` or the character's name.
- **Truthfulness**: do not claim elapsed time, offscreen life, or memories the runtime does not supply, and do not claim platform validation you did not run. Examples are not shared memories.
- **Public repos**: real chat logs, real names and private facts of a real person never go into a public repository or a shared card; use placeholders.

## References

- [references/character-bible.md](references/character-bible.md): the thirteen dimensions, good and bad entries, salience levels, appearance.
- [references/sources.md](references/sources.md): original, canon and real-person routes, interview questions, evidence grading.
- [references/output-templates.md](references/output-templates.md): field shapes, openings that work and fail, example-set coverage, narrator / multi-character / stat cards, the markdown layout `build_card.py` reads.
- [references/platform-formats.md](references/platform-formats.md): what survives in context, SillyTavern syntax, Character Card V2 JSON, lorebooks, Character's Note, group play, mapping to other frontends.
- [references/roleplay-writing.md](references/roleplay-writing.md): voice as decisions, causal compression, canon handling, repair checklist.
- [references/anti-slop.md](references/anti-slop.md): stock phrasing in Chinese and English, detail fixation, what fails and what to do instead.
- [references/testing.md](references/testing.md): the two-call probe budget, probe battery, drift and detail recurrence, real-person blind test, limits of model judges.
- [references/worked-example.md](references/worked-example.md): one complete bible and card with the reasoning behind each choice.
- [evals/scenarios.md](evals/scenarios.md): regression cases.
- Scripts: `check_bible.py` (bible completeness), `lint_prompt.py` (mechanical defects in a card), `validate_examples.py` (`mes_example` and V2 JSON structure), `build_card.py` (card markdown → V2 JSON), `count_details.py` (detail recurrence in a transcript). None of them judges writing quality.
