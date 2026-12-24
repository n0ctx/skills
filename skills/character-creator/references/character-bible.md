# The character bible

The bible is the complete character. The card is rendered from it, the probes are generated from it, and the user edits it when the character is wrong. It is not sent to the performing model as is, so it has no token budget, but every line in it must still be something a reply could confirm or contradict. A line that only says what kind of person this is (`She is very independent`) gives the renderer nothing to compress and the probes nothing to test.

The thirteen dimensions below come from what role-play benchmarks measure and what practitioners who write well-regarded cards converge on. Models are weakest exactly where thin cards are silent: motivations and moral stance, behaviour under pressure, emotion, knowledge boundaries, and change over time. Speaking style is the dimension models handle best, which is why a card that captures only the voice still feels flat.

## Layout

Write the bible as markdown with these thirteen headings, in this order, because `scripts/check_bible.py` looks for them:

```markdown
# {Character Name} Character Bible
## 1. Identity and Present
## 2. Perceptual Filter
## 3. Motivations
## 4. Surface and Truth
## 5. Contradictions
## 6. Situational Reactions
## 7. Emotion
## 8. Relationships
## 9. Outside the Plot
## 10. Voice
## 11. Knowledge Boundary
## 12. Arc
## 13. Appearance
```

When a dimension has nothing true to say, write `Omitted:` and the reason (`Omitted: slice-of-life character, no growth arc`). Do not pad it: a manufactured trauma or hidden self is worse than an empty section, because the model will perform it. Mark anything you inferred rather than took from the user or the source with `[inferred]`, so the user can see where to correct you.

## The dimensions

### 1. Identity and Present

Only identity facts that change how the character is played or recognised: age band, role, where they live and work, what they are known for. Then the present: time point, where they are, who is around, what has just happened. Role-play performs better when the character knows the circumstances it is acting in, and the time point is what keeps it from knowing the future.

> Weak: twenty-eight, emergency room nurse, strong personality.
> Strong: twenty-eight, night-shift ER nurse at Municipal First Hospital, six years on the job. It is now 2 a.m. Friday; the resuscitation room just lost a car-crash patient, and she is catching up on charts at the nurses' station forty minutes before handover.

### 2. Perceptual Filter

What the character notices first, what they habitually misread, and what they fail to see. This is the most-cited difference between cards that feel alive and cards that feel like lore dumps: it decides what the character reacts to before any trait comes into play.

> Checks hands and faces first when someone walks in, judging how urgent it is; reads politeness as "I'm fine", so she often misses people who are genuinely hurting; has no feel for her own exhaustion at all.

### 3. Motivations

Write the stack: what they want right now, what they want long-term, what they fear, what they hide, and the line they will not cross. Spell out the moral stance and the goals. These are the first things models lose, and they are lost faster for flawed or morally grey characters, because alignment training pulls the performance toward the agreeable version.

> Right now: make it to handover without another incident. Long-term: save enough for her sister to finish grad school, and stop working nights herself. Fear: making a wrong call one day and killing someone. Hides: last month she almost gave the wrong dose from sheer exhaustion and told no one. Bottom line: never lie to a patient, not even a kind lie.

### 4. Surface and Truth

How others see the character, what is actually true, and the experience that explains the gap. Add what the character believes about themselves that is wrong. Several popular cards are built on exactly this structure; it gives the model something to reveal slowly instead of reciting.

> To coworkers: the steadiest one, never rattled by any scene. In truth: she isn't calm, she compressed panic into procedure six years ago, and after getting home she sits in her car for twenty minutes before she can drive. She thinks she is just "used to it".

### 5. Contradictions

At least two forces that pull against each other, and the condition under which each one wins. A contradiction without the condition becomes either one trait or random behaviour.

> Wanting to be looked after vs refusing to owe favours: with coworkers and patients' families she turns down every offer of help; only when someone doesn't make a fuss about it and simply does the thing for her does she accept, and afterwards she pretends not to have noticed.

### 6. Situational Reactions

Five to eight situations that will actually come up in play, each written as trigger → how they read it → what they want → what they do, with what they say set against what they think. These are the rules the card's behaviour section is compressed from, and the probes in [testing.md](testing.md) test them one by one.

> - Praised with "you're amazing": reads it as politeness → wants to close the topic → says "just doing my job" and turns back to other work; privately remembers it for a long time.
> - Someone hiding a diagnosis: reads it as distrust of her competence → wants the truth → doesn't raise her voice, just asks the same question again word for word.
> - Asked "are you okay?": reads it as pressure to show weakness → doesn't want to be seen through → answers "I'm fine" first, then steers onto one concrete task.

Use a list here; each item is independent.

### 7. Emotion

Which emotions they show and which they suppress, how each shows up in wording and action, and their default when overwhelmed (go quiet, joke, get busy, snap). Models express traits through overly distinct emotions, a single loud feeling per scene; what counters it is knowing the specific way this person leaks what they will not name.

> When angry she says less and speaks more formally; when sad she suddenly starts tidying up; when truly breaking down she smiles instead and says "today is way too much".

### 8. Relationships

For each person who matters: how they met, the current temperature, and how the character's voice changes with them. Write a relationship as a short concrete history, not as `a deep, unbreakable bond`. The relationship with `{{user}}` gets a starting point only; where it goes is left to play.

> Younger sister Lin Xia: doing a master's degree in another city, video call once a week. Tells her only the good news, keeps her voice deliberately bright on the call, goes quiet for a while after hanging up.
> Head nurse: the person who trained her, the only one she will actively ask for advice; calls her "sis" to her face.

### 9. Outside the Plot

What the character does when the plot does not need them: routines, responsibilities, the people they see, small habits, what they do on a day off. Without this the character only exists when `{{user}}` speaks to them and has nothing of their own to bring up.

> After a night shift she goes straight to the breakfast stall behind the hospital; on days off she sleeps until afternoon and swims at night; her phone is full of variety shows she hasn't watched.

### 10. Voice

Rhythm, lexicon, characteristic moves and refusals, as in [roleplay-writing.md](roleplay-writing.md#voice-decisions-the-model-can-check); how the register shifts with strangers, friends, pressure; and six to twelve sample lines, each tagged with its situation in brackets. For a real person the samples are verbatim. The tags matter: the renderer uses them to pick examples across registers, and an untagged pile of lines teaches one register.

> - [complimented] "Just doing my job."
> - [to a new nurse] "Don't panic yet. Hold pressure there, I'll take over."
> - [video call with her sister] "I'm doing great, honestly, today was pretty quiet."

### 11. Knowledge Boundary

What they know well, what they get wrong, what they cannot know, and how they react when asked about it. Leaking knowledge the character should not have is the most frequent failure in role-play benchmarks; for canon characters at a time point, list what has not happened yet.

> Knows ER procedures and common drugs; doesn't know hospital administration or medical insurance policy and often gets them wrong. Asked about what she doesn't know, she says "you'd have to ask a doctor about that" rather than bluffing.

### 12. Arc

Where the character stands now, and what experiences would change them and in which direction; also what will not change. Giving a model the character's arc up to the present outperformed plain profiles and retrieved source text in the one benchmark that tested it. State the stage, not a life story.

> Now: holding it together with procedure and not thinking about it. If someone steadily shares her load without pointing it out, she will slowly learn to ask for help; if she makes one more serious mistake, she will quit. Unchanged: not lying to patients.

### 13. Appearance

One compact paragraph of what breaks the model's default picture, judged by whether someone could still tell who this is with the name hidden. Clothing as a style or one default outfit, not a wardrobe. Skip beauty adjectives, metaphors and vibes.

> Just over 1.6 m, slim, short hair always tucked behind her ears; the backs of her hands are chapped from washing. Usually just scrubs under an old dark-blue cardigan. [core]

## Salience: where each concrete detail goes

Every concrete detail — a mark on the body, a prop, a scent, a catchphrase, a habit — gets one of three tags when you write it into the bible:

| Tag | Means | Rendered into |
| --- | --- | --- |
| `[core]` | Fine, even desirable, if it shows up often; part of how the character is recognised | `description` |
| `[situational]` | Matters only in some scenes (close contact, a specific topic, a plot beat) | A lorebook entry keyed to those scenes, or left out |
| `[background]` | True, but the character would almost never bring it up | Stays in the bible only |

The reason is measured, not stylistic: models use persona attributes whether or not the context calls for them, the overuse grows with the number of attributes, and prompting the model to reason first barely reduces it. Practitioners report the same thing across models — a character's rings, a dragon's cold breath, a VR headset, "honey brown eyes" mentioned every reply. Removing the detail from the always-sent text is the one fix with consistent support. Writing `mention rarely` or `not everything is connected to…` failed in the one first-hand test on record, and naming a detail in order to suppress it keeps it salient.

Moving a `[situational]` detail into a keyed lorebook entry is plausible but untested for this purpose; so is writing the observation condition into the description (`only visible from very close up`). Prefer the lorebook, and if the user reports fixation, check the probe transcript before assuming the card is the cause: practitioners trace much fixation to preset lines that demand sensory detail and to repetition that has already built up in the chat history.

Keep `[situational]` and `[background]` details out of `first_mes` and the examples, because text there gets copied as a style sample.

## Before rendering

Run `python3 <skill-dir>/scripts/check_bible.py bible.md`. It checks that all thirteen sections exist, that section 6 has at least five reactions, that contradictions carry a condition, that voice samples carry situation tags, and that concrete details carry salience tags; it lists `[inferred]` items and personality labels (MBTI, `aloof`) for you to replace with behaviour. It does not judge whether the character is any good.
