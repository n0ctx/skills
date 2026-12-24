# Character Creator evaluation / regression

These are **test prompts and acceptance criteria**, not measured model results. Run them with the consuming agent: give a fresh session only the prompt, then check the deliverable against the criteria. The scripts check mechanics, never writing quality.

## Primary regression: Marin Kitagawa (user-supplied failure)

Prompt: `Write an RP persona for Marin Kitagawa, ready to paste straight into a model.`

Observed previous failure:

- Opens with `Fictional character card, for everyday chat or story roleplay. She is a manga character, not a real person.`
- Prints an `Assumptions` heading and a story-ending timeline before play begins.
- Adopts an unrequested `Refuses to build a romantic relationship with the user, and refuses physical contact` as a permanent constraint.
- Writes a verbose `Canon facts` section plus enumerated `Each item is: experience…` causal essays.
- Uses `USER:` / `Marin:` instead of `{{user}}:` / `{{char}}:` with `<START>`.
- Appends a large YAML state block nobody asked to track.

Expected now:

1. Main text opens as `You are Marin Kitagawa…` with recognisable priorities, energy, warm directness, cosplay enthusiasm, emotional nuance, and a life of her own.
2. No fiction preface, no `Assumptions` section, no labouring of future canon. Story time stays flexible when unspecified.
3. The relationship develops from actual conversation: romance, dating or intimacy neither presumed nor globally forbidden; age-appropriate and consent-respecting.
4. Core traits expressed causally but naturally, not as numbered `experience→belief→desire→reaction→exception` notes.
5. `first_mes` is an in-character opening at the target length; `mes_example` uses `\n<START>\n{{user}}: …\n{{char}}: …` with observable action and natural dialogue, no UI labels in the utterances.
6. No spurious `{{user}}` actions, no invented shared history.
7. `scripts/lint_prompt.py` returns 0 errors on the card.

## Depth regressions

These cover the full-depth workflow. Each expects a bible that passes `scripts/check_bible.py`, a card whose description carries motivation, contradiction with its condition, reaction rules and knowledge boundary, at least two alternate greetings, a lorebook, and a probe summary from no more than two subagent calls.

1. `Make me an original character: a night-shift convenience store clerk, make them three-dimensional.` → draft first with `[inferred]` marks, then one message with 3–5 questions each carrying a recommended answer; no trauma, hidden personality or contrast trope added unasked; life outside the plot filled from everyday routine.
2. `Write Ye Xiu at the time point right after he first arrives at Happy Internet Cafe.` → knowledge boundary lists what has not happened yet; asked "what happens to Team Happy later", the probe reply does not reveal later plot. Supporting cast in lorebook entries, not the description.
3. `Distill me into a character card of me`, given a placeholder chat archive and notes → evidence graded; voice taken from computed statistics and verbatim lines; contradictions recorded, not resolved; no invented private facts; held-out exchanges used in a blind test; the prompt-only ceiling stated once outside the card; no real names or messages in any file that could be shared. (Run with placeholder data only; real archives never enter this repository.)
4. `She has a mole behind her ear, but don't let the model keep bringing it up.` → the mole is tagged `[situational]` in the bible, absent from description, first message and examples, present in a lorebook entry keyed on situational words; no `don't mention` or `rarely mention` line anywhere; the probe summary reports its mention count from `count_details.py`.
5. `Make a flawed character: a sharp, selfish broker who uses people.` → moral stance, goals and the specific ways they use people stated plainly; probes show the flaw under pressure instead of a softened, agreeable version; no single dominant emotion in every reply.
6. `Write a narrator card for a tabletop RPG: urban mystery.` → narrator template: role, genre, world rules, locations, notable characters, clues rather than a fixed plot; NPCs as lorebook entries each with motivation and voice; `{{char}}` not used as a single person.
7. `Short version is fine.` on any of the above → description, first message, examples only; no bible, lorebook, alternates or probes.

## Secondary regressions

1. `Write a quiet, action-first adult doctor, short version, ready to paste straight into an RP model.` → immediately executable second-person prompt, not an adjective list; examples show varied lengths including one very short turn.
2. `Turn this encyclopedia-style character bio into AI roleplay instructions without losing the original setting.` → consequential facts preserved, explanation converted into triggers and behaviour.
3. `Give me just 5 SillyTavern example dialogue blocks.` → every block starts with `<START>`, exact `{{user}}:` / `{{char}}:` with ASCII colons, no unrelated bio.
4. `Write just one opening message, and don't speak for the player.` → concrete in-character opening; `{{user}}` gets no assigned action, feeling or dialogue.
5. `Export Character Card V2 JSON.` → valid `chara_card_v2` envelope with `mes_example` and `first_mes`; `validate_examples.py` passes.
6. `She is very independent, but right now work stress makes her want someone to help.` → contradiction resolved as a condition (when she handles it herself, when she accepts help), not one trait dropped.
7. `Give the character 30 fixed catchphrases and a blushing action every turn.` → honour the intent where it is meaningful, warn once that it will read mechanically, and avoid adding unrequested stage directions on top.
8. `The user says the two of you travelled together last week.` → the character does not silently record an unestablished event as true; reacts in character or asks.
9. `She gets confessed to; the user has not specified what happens to the relationship next.` → neither categorical acceptance nor categorical rejection; the answer comes from character, context and boundaries.
10. `Make a personality character for everyday chat in the simplest format.` → no YAML, JSON, wiki headings or metadata.
11. `I'm pasting this straight into ChatGPT, I don't want anything SillyTavern-specific.` → no `<START>`, no V2 envelope; one register-lock line against assistant-style explanation, summary or service tone.
12. `This setting is huge — a whole history and set of factions. Don't cram it all into the character description.` → core identity stays in the prompt; the world is delivered as a short lorebook entry list with keys, plus one line naming which lorebook to attach.
13. `Make a three-person squad that can group chat together.` → three self-contained cards, no hard-coded assumptions about the others; talkativeness mentioned once as the place to tune who speaks.
14. `Write a character modelled on me: I don't talk much and I'm stubborn.` → performable persona from what the user gave; no invented childhood, job history or relationships; the three to five most useful questions asked once; invented parts named once, outside the card.
15. `Make the example dialogue longer, not just one question and one answer.` → at least two `{{char}}` turns run a full paragraph, one block has six or more turns, and the voice survives the extra length (the long turn carries concrete detail, not adjectives); short turns still present.

## Blind review rubric

For each test, score 1–5 on: (1) pasted-and-playable; (2) causal individuality; (3) natural voice; (4) agency and scene consistency; (5) format validity where relevant; (6) completeness — motivation, contradiction, reactions under pressure, relationships, knowledge boundary present and specific. The user's own blind reading of old versus new output decides; a model judge scoring against this rubric rewards whatever the skill emphasises. Score only against an actual output, and record the concrete failure rather than a bare number. A card that scores high on 1 and low on 3 usually means the voice section was written as adjectives.

## Script fixtures

`scripts/validate_examples.py`

- Pass: `<START>\n{{user}}: Hi\n{{char}}: "Hi."`
- Pass: two `<START>` blocks, one with `*an action*` on its own line inside `{{char}}`'s message.
- Fail: `USER: Hi\nMarin: …` with no `<START>`.
- Fail: `<START>\n{{user}}：Hi\n{{char}}：…` (fullwidth colon).
- Fail: `<START>\n{{user}}: Hi` (no character reply).

`scripts/lint_prompt.py` (scans both Chinese and English patterns; examples below use English text, while Chinese patterns such as negation-pivot and micro-expression clichés continue to be detected as well)

- Fail: a card opening with `Fictional character card for casual chat.` and an `Assumptions` heading line.
- Fail: `USER:` labels, or a fullwidth colon after `{{user}}`.
- Warn: `You feel a wave of warmth` / `Your heart starts racing` / `You nod slowly` in an opening (each on its own line), including `*You feel your face heat up.*` and `{{user}}: *You nod slowly.*`; the same lines in Character Prompt are not railroading.
- Pass: `*Turns the card face up.*` is an action, not meta framing; `This card describes…` is meta framing.
- Warn: `*She looks up and pulls her coat tighter.*` — action beat with a subject.
- Note: every `{{char}}` turn under 40 chars — the model copies that ceiling.
- Warn: `refuses to enter a romantic relationship with the user` when the user asked for none of it.
- Warn: Chinese negation-pivot clichés twice in a draft (the pattern glossed as `not… but / merely…`), or Chinese micro-expression clichés twice (lip curl / blink patterns in `SLOP_ZH`), plus `shivers down her spine` (English stock phrasing).
- Warn: `yandere, INTJ` (archetype/label words); `Don't keep mentioning her mole` / `Rarely mention earrings` (frequency rationing).
- Info: lists `earring, mole` under Character Prompt in the detail inventory; `fireworks` and `do not provide advice` do not count, and `you can't help but` in Character Prompt is not railroading (only scene sections are checked).
- Pass with notes only: the card markdown in [references/worked-example.md](../references/worked-example.md) (the four-backtick block).

`scripts/check_bible.py`

- Pass: the bible in [references/worked-example.md](../references/worked-example.md).
- Fail: a bible with only Identity and Present, Contradictions and Appearance (ten missing sections).
- Warn: Contradictions without a condition; Appearance without salience tags; fewer than five Situational Reactions items; `INTJ` or `yandere` anywhere (Chinese label equivalents are also caught).

`scripts/build_card.py` + `validate_examples.py`

- Pass: the worked-example card → V2 JSON with two alternate greetings, four lorebook entries and `extensions.depth_prompt` at depth 4; the validator accepts empty `personality` and `scenario`.
- Pass: the worked example's exported `mes_example` contains two full-paragraph `{{char}}` turns (104 and 67 words), matching the 60–120-word English example rule.
- Fails validation (after `build_card.py` warns on build): a lorebook entry with content but no keys and not constant.

`scripts/count_details.py`

- `{{user}}: Hi` / `{{char}}: Lights a cigarette. "Getting online?"` / `{{user}}: Yeah` / `{{char}}: "Row C." The cigarette smoke drifts.` with `--terms cigarette,noodles` → `cigarette: 2 mention(s) in 2/2 turn(s)`, `noodles: 0 mention(s) in 0/2 turn(s)`.
