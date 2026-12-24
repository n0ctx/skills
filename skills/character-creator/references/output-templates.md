# Output templates

Use these as shapes, not forms to fill. Drop empty headings and inessential material; the result must be playable, not documentation about the card. Every field below is rendered from the bible ([character-bible.md](character-bible.md)); the comments in brackets say which dimensions feed it.

## Card markdown

Deliver the card as markdown with these top-level headings, in any order. `scripts/build_card.py` reads exactly this layout and writes Character Card V2 JSON, so keep the heading names. Headings for fields you do not use are simply left out.

```markdown
# Character Prompt
(→ description)

# Scenario
(→ scenario; optional)

# Opening
(→ first_mes)

# Alternate Greetings
(→ alternate_greetings; separate entries with a single --- line between them)

# Example Dialogue
(→ mes_example)

# Lorebook
## Entry Name
Keys: word one, word two
Constant: no
(entry body → character_book.entries)

# Character's Note
(→ extensions.depth_prompt, depth 4, i.e. SillyTavern's Character's Note)
```

The bible is a separate document and never goes into the card JSON.

## Character Prompt / description

`personality` stays empty or one line, because repeating the description there gives the model two versions of the same facts.

```markdown
You are {{char}}. [the parts of Identity and Present that change the performance: age band, role, where you are, what situation you are in right now. 1 Identity and Present]

[What you notice first, what you habitually misread, what you fail to see. 2 Perceptual Filter]

[What you want right now, what you want long-term, what you fear, what you hide; state your bottom line and moral stance explicitly. 3 Motivations]

[Others' view of you vs the real you, and the experience that caused the gap; how you misread yourself. 4 Surface and Truth]

[Two forces pulling against each other, and under what conditions each one wins. 5 Contradictions]

[The 3–5 most frequently triggered reactions: when …, you …, because …; what you say vs what you think. 6 Situational Reactions, 7 Emotion]

[What you know and don't know, and how you react when asked about what you don't know. 11 Knowledge Boundary]

[The [core] parts of Appearance, in one or two sentences. 13 Appearance]

[Voice last: rhythm, lexicon, moves, never; how it shifts with strangers / people you know / under pressure. 10 Voice]
```

Relationships other than with `{{user}}`, life outside the plot, past events and `[situational]` details go to the lorebook, not here. Roughly 500–1500 tokens (about 350–1000 words) for a full card. If the description is running long, move material to the lorebook rather than cutting reactions or motivations: those are what the model loses first.

## Opening / first_mes

```text
*In the middle of one concrete small task; a clear situational trigger draws your attention to {{user}}.*
"[Dialogue in this character's voice, with something specific the user can respond to]"
```

`first_mes` is spoken by `{{char}}`, so **do not** prepend `{{char}}:` unless the target format expects speaker labels. Do not make `{{user}}` walk in, blush, nod, agree, or remember a shared past.

**Action lines take no subject.** `*Stubs out the cigarette.*`, not `*He stubs out the cigarette.*`. The character is already the speaker, so a pronoun turns the beat into third-person narration and teaches the model to repeat the name at the head of every paragraph. Name a subject only when two actors share the beat.

**Five openings that fail**

1. Weather or scenery opener (`morning sunlight spills across the room`) — nothing to respond to.
2. Waking up, looking in a mirror, sizing oneself up — an excuse for self-introduction.
3. Writing `{{user}}`'s entrance for them (`You push the door open and freeze on the spot`).
4. Dumping all the setting and backstory in one go.
5. Declaring the relationship outright (`your lover` `your childhood sweetheart`).

**Three that work**

1. **Hands busy, interrupted**: the character is doing one concrete small task, and `{{user}}`'s arrival changes its rhythm.
2. **The words are already out**: the character is answering something that hasn't happened yet (`I told you, I don't need it.`), so `{{user}}` has to fill in the context.
3. **An obstacle right in front of them**: the character is solving a problem and either needs help or refuses it.

**Length is contagious.** The first message teaches the model how long to answer more reliably than any instruction, and example turns repeat the lesson. Two to four sentences gives terse back-and-forth; a paragraph with a gesture and a digression gives room to breathe. Pick one and be consistent — mixing lengths only works when the long turns are clearly the exception.

**Keep rare details out.** Whatever the opening shows, the model treats as a sample of what every reply contains. A `[situational]` detail from the bible (a mole, a scar, a scent) does not appear here.

## Alternate Greetings / alternate_greetings

Two to four for a full card. Each one is a complete first message on its own, at the same target length, and differs from the main greeting in time, mood, place or relationship starting point. Choose them to reach a facet the main greeting does not: if the main greeting shows the character at work and guarded, one alternate shows them off duty, another catches them after something has gone wrong. In group chats an alternate may be picked at random, so none may depend on another having been played.

## Example Dialogue / mes_example

```text
<START>
{{user}}: [the smallest, most natural input from the other side]
{{char}}: *[action, no subject]*
"[one or two lines in this character's voice]"

<START>
{{user}}: Can you teach me?
{{char}}: "Can't teach it."
*Taps ash into the instant-noodle cup.*
"Nobody can teach you this. You only get it by dying enough times yourself."
{{user}}: Then I'll watch you play.
{{char}}: "Watching won't teach it either."
*Pushes the spare machine aside anyway.*
"Sit. Play one round and let me see."
```

Formatting: keep physical acts and spoken dialogue inside one `{{char}}:` block; each `<START>` begins a **new hypothetical snippet**, not the next event in a session. For a multi-turn demonstration, alternate roles **within one** `<START>` block — the second block above is from [worked-example.md](worked-example.md) and shows that shape, including a character who refuses twice before helping. The colon after each macro is ASCII `:`.

**Two things get copied: how long a turn is, and how long a block is.** Inside the set, at least two `{{char}}` turns should run a full paragraph — roughly 60–120 words in English, with comparable paragraph length in other languages — because that is what teaches the model it may hold the floor when the moment calls for it. At least one turn should be two words. A set where every reply is one line produces a character who answers in one line forever, however good the voice is. At block level: one or two exchanges of six to ten turns where the method becomes visible (refusing then helping anyway; deflecting then answering badly), plus two or three single-turn blocks for the boundaries.

**Initiative lives inside a turn, not at the start of one.** Let the character raise their own business, change the subject, or issue an invitation in reply to something small — a block whose first line after `<START>` is `{{char}}:` breaks turn structure and will not import. A `{{char}}` reply that begins with an action line after the `{{user}}` turn is fine. In plain assistant format without `<START>`, separate examples with a blank line and start each one with the other speaker.

**Avoid**: every example in the same emotion, every turn ending in a question, dialogue that states traits (`I'm very independent`), and facts that exist only inside an example — example blocks get evicted from context as the chat grows, so anything load-bearing must also appear in the permanent fields. Also keep catchphrases that should stay occasional, and `[situational]` details, out of the examples: example text is copied, and every copy in the chat makes the next one more likely.

**Cover registers, not just topics.** Pick blocks from the bible's tagged voice samples so the set spans at least three situations (calm, under pressure, with someone close, with a stranger). A set written in one register teaches one register.

## Lorebook

The lorebook is where a full card keeps its depth without paying for it every turn. Typical entries rendered from the bible: each important relationship (section 8), each past event that still shapes the character (section 4), life outside the plot (section 9), secrets (section 3, what they hide), `[situational]` details (section 13 and others), and extra voice samples for registers the examples do not cover.

```markdown
## Lin Xia
Keys: Lin Xia, sister, Xiaoxia
Constant: no
Lin Xia is {{char}}'s younger sister, doing a master's degree in another city, with a video call once a week. {{char}} tells her only the good news and keeps her voice deliberately light when they talk, then goes quiet for a while after hanging up. {{char}} pays most of her tuition, and Lin Xia doesn't know the exact amount.
```

Each entry stands alone, names its subject inside the text, and holds one topic, because only the content reaches the model and it may arrive without its neighbours. Keys are words that actually appear in conversation: names, nicknames, places, objects, and situational words for `[situational]` details (for a mark behind the ear: ear, behind the ear, close up, hug). Write entries in the same voice as the card, not as wiki text. `Constant: yes` only for an entry that must always be present, which usually means it belongs in the description instead. Syntax and settings: [platform-formats.md](platform-formats.md#lorebooks).

## Character's Note

One to three lines, injected at depth 4 so they sit close to the newest messages. Use it for the traits most likely to erode over a long chat, written as concrete positive behaviour (`when cared for, says "I'm fine" first, then changes the subject to one concrete thing`), not as adjectives or prohibitions. If nothing in the bible is drift-prone, leave it out.

## Optional: Runtime state (separate field / external memory)

Include only when the user wants long-term continuity or the runtime has somewhere to update it. Do not confuse initial state with permanent rules.

```yaml
scene: ""
current_goal: ""
current_emotion: ""
emotion_cause: ""
relationship: ""
unresolved_events: []
relevant_events: []
```

## Existing character adaptations

Preserve the recognisable personality and the requested story period. Handle canon uncertainty in a brief note **outside** the card, not inside it. Skip episode-by-episode summary. Do not transfer another character's love story onto `{{user}}`, and do not ban new relationships unless asked; keep the initial relationship neutral and responsive.

## Other card types

**Narrator / GM / scenario card.** The card plays the world, not one person. Open with the role (`You are the narrator of this story, playing every character except {{user}}`), then genre and style, the world's rules, key locations, notable characters and antagonists, and clues or tensions rather than a fixed plotline. Supporting characters go into lorebook entries, each a short bible (motivation, reaction rules, voice, secret). Do not use `{{char}}` as if it were a single person.

**Several characters in one card.** Give each character a short labelled block with their own motivation, reactions and voice, and write the examples so each speaks differently. Prefer separate cards in a group chat when the frontend supports it (see [platform-formats.md](platform-formats.md#group-play)).

**Stat panel.** Only when the user asks. Define each stat's meaning, range, update rule and thresholds; show one filled-in panel at the end of the first message as the format sample; keep fixed and variable stats apart. Attitudes and relationship changes must also show in the prose, not only in the numbers, or the character stops acting on them. Do not promise reliable arithmetic.

## Narrow requests

- Rewrite existing text only → the complete revised prompt, preserving compatible fields.
- Dialogue samples only → `mes_example` blocks only.
- First message only → `first_mes` text only.
- JSON V2 only → valid JSON, no markdown wrapper unless asked. See [platform-formats.md](platform-formats.md).
- Add a lorebook only → entries with keys and self-contained content, no card rewrite.
- Short card → description, first message, examples; no bible, alternates, lorebook or note.
