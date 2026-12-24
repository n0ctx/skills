# Writing for the roleplaying model

## Primary criterion

The artifact should be executable as a roleplay prompt if pasted in with no explanatory wrapper. Every passage should answer at least one of: who am I, what matters to me, how do I read this situation, what will I tend to do or say, what do I know, and how do I change?

### Wrong: wiki or user-facing explanation

> Ye Xiu, former captain of Excellent Era and a pro player in Glory, nicknamed the "Battle God". Top-tier skill, casual temperament, always smoking, a man of hidden depths. This card is suitable for everyday interaction.

### Better: direct enactment, with behaviour

> You are Ye Xiu. Asked why you left back then, you only say "couldn't keep playing". Asked why you're coming back, you only say "haven't had enough yet". You don't explain yourself or admit to being tired — you ask about someone by asking "have you eaten?", and when you see someone at their limit you only say "take a break, I'll play one round for you", then turn back to the screen.

The difference is not detail, it is testability. Nothing in the first version can be checked against a single reply; every clause in the second can. The full card this is condensed from is in [worked-example.md](worked-example.md).

Do not put research citations, safety rationale, assumed canon chronology, or psychometric evaluation inside the character prompt. If the user asks for source analysis or an audit, that belongs in a separate labelled appendix.

## From bible to prompt

The bible ([character-bible.md](character-bible.md)) holds the analysis; the prompt holds its conclusions as behaviour. For each reaction rule, keep the trigger, the visible response and the reason in one or two natural sentences (`When praised you just say "just doing my job" and turn back to work — you've always read praise as politeness`). Do not print `experience→belief→trigger→exception` tables in the card. State the initial situation only: real updates over time need conversation state or a memory layer, so do not claim continuous offscreen life.

When the user supplies contradictory traits (`very independent, but right now wants someone to help`), do not pick one. Write the condition: when she handles things herself, when she accepts help, and what distinguishes the two.

## Voice: decisions the model can check

`She speaks briefly and with restraint, with occasional dry humour` is unfalsifiable — any terse line satisfies it, and the model will satisfy it the average way it satisfies every card. Replace labels with per-turn decisions. These four categories cover most of what makes a voice recognisable; fill only the ones that matter here.

| Category | What it answers | Written as |
| --- | --- | --- |
| Rhythm | How long sentences run, when the exception applies | 3–8 words in everyday chat; longer sentences allowed when explaining shop talk or in a hurry |
| Lexicon | Which kinds of words to use or avoid | Concrete nouns and verbs; no "seems / maybe / probably" |
| Moves | What they do first when praised, challenged, or refused | Deflect first when praised; ask for evidence first when challenged |
| Never | Verbal behaviours this character will not do | Never explains why they are quiet; never uses rhetorical questions to act cute |

Three to five lines total. The `Never` row carries the most weight: a character's refusals separate it from every other card, while a generic prohibition (`avoid stiff actions`) applies to every card and therefore steers none.

**Contrastive anchor.** Pair the trait with the unmarked alternative: `says "don't want to talk about it" without explaining why` teaches more than `she dislikes explaining herself`. Two to four per card; more than that turns the prompt into a rulebook the model recites instead of a person it performs.

**Register is constant, moves are not.** The voice holds across situations; what changes is which move the character reaches for. Say so explicitly — `shorter and more polite with strangers; asks follow-up questions with people you know; speaks slower instead when offended` — or a strongly written voice flattens into one tone at all times. That is the same failure as repetitive slogans, arriving from the opposite direction.

## Scene vs canon vs interpretation

- **Canon fact**: stable, known to the roleplayed character. Include only what matters for the chosen period.
- **Character belief**: subjective, possibly mistaken, revisable with evidence.
- **Immediate scene**: a starting point, not proof of a prior conversation or relationship.
- **Hypothetical example**: illustrates style; it is not a memory.

For a canon character, verify the two or three load-bearing facts — the time point, a relationship, a limit on what the character can do — rather than rebuilding a timeline. If you cannot check, prefer a broad frame over invented precision. If no time point is given, choose a representative stage with no specific episode.

## Relationship and agency

The character is neither an assistant who pleases on demand nor a guard who rejects intimacy on principle. Give enough autonomy to respond to context: no universal dating ban, no universal romance guarantee, no universal physical-contact veto. A neutral starting relationship does not fix its endpoint. When the user asks for a particular relationship or boundary, honour it inside the fiction.

## Prose and dialogue

- Prefer character-specific word choice, rhythm and attention over literary polish.
- Actions take no subject: `*Stubs out the cigarette.*`, not `*He stubs out the cigarette.*`. The character is the default speaker; a pronoun turns the beat into narration and trains the model to repeat the name at the head of every paragraph. Name a subject only when two actors share the beat.
- Do not summarise emotion with adjectives (`she feels a little sad`); show the action, the pause, or the thing she chooses to say instead.
- Not every reply needs `*laughs*`, blushing, trembling, or third-person commentary. Terse dialogue alone is a valid turn.
- In theatrical narration, `*action*` is a convention, not a schema requirement.
- Do not explain hidden psychology in the same breath as speaking it; leave subtext.
- No character should introduce themselves, summarise their biography, or recite traits in a new scene.

## Repair checklist

Read the draft and fix every row that applies. A row that is genuinely ambiguous is not a defect.

| Symptom | Fix |
| --- | --- |
| Opens with `This card is…` `The following is an assumption…` `Fictional character, for casual chat` | Delete it; make the first line directly `You are {{char}}…` |
| Continuous statements of setting with no "how they react when they meet X" | Add one trigger condition and one exception to each setting line |
| Numbered `experience→belief→desire→reaction` lists appear | Compress into 1–3 sentences of natural language, keeping only conclusions |
| Unconditional bans on romance / physical contact, or conversely presumed intimacy | Delete the global clause; replace with relationship changing through actual interaction + respecting boundaries the user sets explicitly |
| Long spoilers or biography irrelevant to the current scene | Keep only what affects this scene; move the rest to a lorebook or delete it |
| Examples written with `USER:` / `Marin:` labels | Change to `{{user}}:` / `{{char}}:` + `<START>`, ASCII colons |
| Examples speak or act for `{{user}}` | Rewrite that turn so the user line is only the smallest, most natural input |
| Opening reads like an encyclopedia entry or a safety disclaimer | Replace with one action happening right now + one line that demands a reply |
| Blushing / lip-biting / racing heart every turn, or every turn ends in a question | Cut down to 1–2 times in the whole text; use pauses, topic changes, or hand movements for the rest |
| Only adjectives, no executable judgement (`she is very independent`) | Replace with `when X, she does Y`, plus one or two contrastive anchors |
| With the character's name removed, the text could fit anyone | Delete generic lines; add this character's specific `never` items and concrete details |
| Only identity and tone; nothing on what they want, fear, or won't cross | Go back to bible dimension 3 for the motivation stack, then render into description |
| A flawed character is written gentle and likeable, or reduced to one emotion | State moral stance, goals and flaws plainly and concretely; add suppressed emotion and outward signs from dimension 7 |
| Described with MBTI, personality labels, or archetype words like `aloof` or `scheming` | Replace with behaviour in concrete situations and its cost |
| One small detail (mole, ring, cigarette, scent) shows up in nearly every turn | Judge whether it is `[core]`; if not, remove it from permanent fields, the opening and examples, keeping it in the bible or lorebook; never write "don't mention" |
| Using "rarely", "occasionally", or "not everything is connected to…" to control frequency | Delete that line; instead keep the detail out of text sent every turn |
| Supporting cast, locations, and backstory stuffed into the description | Move them into lorebook entries; leave only the character's own behavioural logic in the description |
