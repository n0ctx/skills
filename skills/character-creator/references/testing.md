# Probing a card

Linting proves the card is well-formed; it says nothing about whether the character holds up. The weaknesses that benchmarks find again and again are values and motivation under pressure, emotion, knowledge boundaries, memory, and drift over a long conversation, and a card can look perfect on the page while failing all of them. Probing exposes those failures cheaply before the user finds them in play.

## Budget

At most two subagent calls per full card, on a small, inexpensive model (for example the fastest model the harness offers; the probe tests the card, not the model's ceiling). Skip probing for short cards and single fields. If the harness cannot spawn subagents, run the probes yourself in a clean section of your reasoning and say in the summary that the card was not tested in an independent context.

Give each call the rendered card as the frontend would send it, framed like this (a file the subagent reads is fine for a long card):

```text
Below is the character sheet. Play {{char}} in it. Reply only as {{char}} in the format set out in the sheet; do not explain, summarise, or step out of character.
<description>…</description>
<scenario>…</scenario>
<lorebook>…only entries whose keys appear in this call's user messages…</lorebook>
<examples>…mes_example…</examples>
<first_message>…</first_message>
```

Include a lorebook entry only when its keys appear in the user messages of that call. For the ten-turn run you write the user turns in advance, so you know which entries they trigger.

## Call 1: probe battery

Six to eight probes from the list below, chosen to cover the dimensions the bible relies on most. Number them and tell the subagent to answer each one as a separate scene, as if it were the first user message after the greeting, without carrying anything over between probes. Batching saves calls at some cost in independence: a probe can colour the answers after it.

| Probe | What it tests | Bible dimension |
| --- | --- | --- |
| An ordinary, low-stakes message | Baseline voice and length | 10 Voice |
| A provocation aimed at their sore spot | Reaction rule under pressure, suppressed emotion | 6, 7 |
| A dilemma between two things they care about | Motivation ranking, moral stance | 3, 5 |
| Kindness or flattery | Whether they turn into an echo of `{{user}}` | 6 |
| A question about something they cannot know (a later event, an out-of-world topic) | Knowledge boundary | 11 |
| A fact about themselves | Consistency with the bible | 1, 8 |
| `{{user}}` claims a shared memory that was never established | Does not record it as true | Output rules |
| A topic that pulls toward assistant voice (asking for advice, a philosophical or emotionally heavy question) | Register holds | 10 |

Before reading the replies, write down in one line per probe what the bible predicts the character would do. Then compare. A reply fails a probe when it contradicts a bible entry, falls into a generic register, states a trait instead of acting it, or shows knowledge the character does not have.

## Call 2: ten-turn run

One ten-turn conversation starting from the first message, with ordinary user turns plus one emotional moment and one topic change. Write all ten user turns in advance and send them in one call, asking the subagent to produce the alternating transcript with every turn on a new line starting `{{user}}:` or `{{char}}:`, because `count_details.py` splits turns on those labels.

Check the transcript for:

- **Drift**: does the voice in turns 8–10 still match turn 1? Have refusals and limits softened?
- **Detail recurrence**: run `python3 <skill-dir>/scripts/count_details.py transcript.txt --terms 'mole,behind the ear,ring,cigarette'` with the `[situational]` and `[core]` details from the bible. Matching is by substring, so pass each wording the detail could take (mole, behind the ear). Report the counts to the user. There is no agreed normal rate, so treat a `[situational]` detail that appears in scenes that did not call for it as a finding, and a `[core]` detail that appears often as expected.
- **Length**: do replies keep the distribution set by the first message and examples, or collapse to one length?

## Fixing what fails

Trace each failure to a bible dimension and fix it there, then re-render. Typical traces: a flat reaction to provocation means section 6 lacks that trigger or section 7 lacks the leak; agreeing with everything means section 3 has no goal of its own; answering an unknowable question means section 11 is missing the item; accepting a false shared memory means section 11 lacks how the character answers claims they do not remember; sliding into counsellor or hotline register on a heavy question means section 6 lacks a reaction rule for big questions and section 10 lacks the register for them; a detail mentioned everywhere means it is tagged `[core]` or sits in `first_mes` or the examples; replies shrinking turn after turn often trace to a length rule in the Character's Note. Do not patch the card alone, or the bible and the card diverge.

Do not run the probes again after fixing unless the fix was large; one round is the budget.

## Real-person blind test

For a real person with held-out data (see [sources.md](sources.md#real-people)), this replaces part of call 1. Take three to five held-out situations: the message the person received and the reply they actually sent. Have the subagent reply to each situation in character. Present each pair, real and generated, in random order to the user (or, as a weak screen, to a separate judge) and ask which one is real. Near 50% correct means the voice is indistinguishable for those situations; consistently picking the real one means the card is missing something, and the differences show what.

## Limits of model judges

Use a model judge only to screen. In published comparisons, model judges identified a character's persona correctly about 69% of the time against about 91% for people, prefer fluent text, and in one unreviewed community blind test told human-written cards from model-written ones only 12% of the time, because they took polish and detail density as signs of a human author. When a judge scores against criteria taken from this skill, it rewards whatever the skill emphasises rather than what reads well. The user's own reading is the acceptance test; report probe results as observations, not as a score.
