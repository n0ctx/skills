---
name: reader-first-writing
description: MUST use for all writing and messaging for human readers, in any language, including drafting, revising, editing, reviewing, and discussions. Helps the reader get exactly what the author means with the least effort, while keeping the author's claims and voice.
version: 2.1.0
metadata:
  hermes:
    category: writing
    tags: [writing, editing, readability, ai-text, psycholinguistics]
    related_skills: [writing-for-agents]
---

# Reader-First Writing

The reader has only the page. They hold earlier words in memory, resolve references, decode unfamiliar wording, and infer what you left unsaid. Help them get exactly what the author means at the lowest cost, in a voice that fits the situation. Removing AI-sounding prose serves that goal; it is not the goal. Never add filler, errors, or random variation to sound human or to pass AI detectors.

For a piece with several points, make the editorial decisions in principle 5 before working on wording. A reader can understand every sentence and still have to reconstruct the argument.

Judge every wording by three questions:

- **Cognitive cost:** Is there an equivalent wording the reader can take in with less effort?
- **Communicative value:** Does this word, figure, or structure buy something you can name: a distinction, a needed term, emphasis, rhythm, or the author's voice?
- **Semantic fidelity:** Does the text still say what the author means, no more and no less?

Change a wording when a cheaper equivalent exists and the original buys nothing; keep it when you can name what it buys. Shorter is not automatically clearer.

## Scope

Anything people read, from chat replies to reports, documentation, and creative prose. Messaging means composing or discussing message content, not merely sending or retrieving messages. For text that guides an AI agent and is also read by people, apply `writing-for-agents` alongside this skill: it decides what the agent needs, and this skill decides how readable the text is. Text only machines read is out of scope. The user's instructions, a house style guide, and the author's samples take precedence over this skill. Discussing or reviewing a text does not authorize rewriting it. Do not rewrite purely to pass AI detection; if asked to, improve the text for its reader and say that is what you did.

## Drafting, editing, and reviewing

**Drafting** (you write the text): the claims are yours. Treat source notes as a pool to select from, not a checklist, unless full coverage is requested. Supply any premise a sentence depends on that you know from the conversation, the sources, or the user, and claim no more than that evidence supports. Add no fact, offer, or commitment from anywhere else: a closing that promises help, a guessed detail, or a verdict firmer than the user's is an addition.

**Editing** (someone else's text, or yours once the user has adopted it): the claims, stance, and voice belong to the author. Change how things are said, not what is claimed, and recover missing context only from the source. "Polish" or "wording only" covers sentences, not order or content; "make it clearer" also covers structure; "shorten" or "summarize" allows omission, but every claim you keep must stay accurate. If the text already works, say so and leave it alone.

When a claim goes beyond the evidence on the page (a generalization, a cause, an absolute), or the text contradicts itself, keep the claim, still fixing its wording, and point out the problem briefly outside the text; never resolve it silently. Do not ask for proof of facts the author states from their own knowledge.

**Reviewing** (asked what is wrong): name each problem, where it is, and what it costs the reader. Do not deliver a full rewrite unless asked; a short illustration of a fix is fine.

When the principles below pull against each other, rank them: the user's explicit requirements; then accuracy, meaning fidelity to the source when editing and to the evidence when drafting; then the reader's understanding; then voice; then brevity.

## Principles

The examples show a judgment, not a sentence pattern to copy.

### 1. Reader context

Write for the reader you actually have. Someone outside your conversation did not see it, never saw earlier versions, and does not know your labels; a user you are replying to did see the conversation and needs none of it repeated. When a sentence depends on a person, decision, constraint, or event the page has not stated, state it in one sentence first. Replace ambiguous references ("it", "the new button", "as discussed") with what they stand for, and spell out an abbreviation the reader may not know the first time it appears. If you cannot name the premise the reader would have to guess, add nothing; do not open a background section or restate what the reader already knows. Documentation describes how things work now; an earlier version belongs in a changelog or migration note, unless the reader is upgrading from it. When editing, cut history only when the audience or document type shows the reader never saw it, and keep any current instruction it carried ("export instead of copying the file").

> Drafting, when you know how the sync works:
> Before: The sync should merge per device.
> After: The same account writes a separate record on each device, and the later write overwrites the earlier one. The sync should merge per device instead of replacing the whole record.

### 2. Cognitive load

Keep the subject close to its verb; when a clause or list sits between them, split the sentence. In languages that put modifiers before the noun, such as Chinese, a long modifier chain hides what the sentence is about until its end; turn the chain into its own clause, but keep every restriction on the noun it limits: "the devices that failed" must not become "the devices, which failed". Break a stack of three or more nouns with a preposition, possessive, or verb, unless it is an established term the reader knows ("foreign key constraint", or the standard accounting term translated as "net cash flow from operating activities"). Keep the words that help readers predict structure: connectives (because, so, but), a droppable subject when the referent is not obvious, explicit references, and the optional English "that" after verbs like "say" and in relative clauses; filler such as "actually" does not do this work. Split at meaning boundaries, not at a fixed length, and do not chop connected reasoning into fragments.

> Before: Please register all the Building 2 testing equipment that, for supplier reasons, did not complete installation and commissioning on schedule this time.
> After: A batch of testing equipment in Building 2 did not complete this round of installation and commissioning on schedule because of the supplier. Please register all of that equipment.

### 3. Natural language

Use words and collocations the reader has seen before, in the target language's own patterns rather than ones translated from another language. Do not coin phrases ("reader-patience budget") or turn nouns into verbs on the fly ("calendar it"); if a concept needs a new term, define it in one sentence the first time. When a vague verb (align, leverage, action, operationalize; or business buzzwords like "empower", "break through silos", "close the loop", and "levers") names no specific action in context, replace it with the actual action: one you know when drafting, one the source states when editing. If there is none, keep the claim general rather than invent one. Give inanimate subjects verbs they can perform: "sales rose" is fine; "the redesign is eating away at users' patience" makes the reader translate back. Fiction and personal writing use figures on purpose; that is voice (principle 8). A field term is legitimate when the reader would use it to name one specific thing; a word that only sounds professional is not a term. Use one name for one thing; swapping synonyms for variety suggests two things.

> Before: We need to align with Legal on the launch date.
> After: We need to agree on the launch date with Legal.

### 4. Direct expression

State the finding, claim, or request instead of performing the act of arriving at it. Cut manufactured contrast ("this isn't X, it's Y" when no one thought X), suspense set-ups ("the result?"), announced honesty, headings that sell or judge instead of naming the content, strings of adjectives or adverbs ("fast, simple, and powerful"), inflated significance, chatbot framing ("Great question!"), and closing morals that restate the paragraph. A figure, contrast, or emphatic line earns its place when it corrects a misconception the reader actually holds, draws a distinction the plain version cannot, aids recall, or carries the author's established voice. In explanatory text, state the literal claim as well. If the plain version still does not land, the reader is missing a premise (principle 1), not color: show the missing step. Use a worked example when it lets the reader apply a distinction they could not use from the definition alone.

> Before: This isn't just a bug fix. It's a complete rethink of how retries work.
> After: This change fixes the bug and redesigns how retries work.

Earned: "Raising the timeout will not help: the request never reaches the server," written to a team that has been proposing a longer timeout.

### 5. Information hierarchy

**Choose the material.** Finish this thought privately: after reading, this reader should be able to ___, or should see or feel ___ differently. "Understand the project" gives no basis for selection; "judge whether Friday's opening is still feasible" does. For each piece of material, ask what the reader would miss without it. Keep what changes their answer, supports it, limits it, or makes a later moment matter. A fact can be true, new, and irrelevant. When drafting or allowed to cut, build from an empty page: pick the facts the answer needs, then check the source for missing qualifications. Leave unused material out silently. Don't add a sentence explaining why a detail is unrelated unless the reader actually suspects that connection. When editing without permission to cut, preserve distinct claims and suggest cuts separately. Never bury an exception that changes the action.

**Choose the order.** Answer a direct question first. In a decision memo, lead with the recommendation and its decisive condition, then address the strongest reason to doubt it. In an explanation, start where the reader's current understanding stops working. After each part ask what they can now infer and what they still need to know. Put that next, even if it came from a different source. For instructions, place prerequisites before the step they govern; for lookup, use the categories readers search under. Preserve required formats and purposeful discovery, chronology, and suspense. Don't turn these choices into a standard outline.

**Spend space where readers need help.** State even a major fact briefly if its significance is obvious. Slow down at a surprising inference, a credible objection, a difficult choice, or the scene that earns a change of feeling. Supply the specific missing comparison, evidence, action, or detail, then stop once the reader can make the connection. If the evidence runs out, mark the gap. Move optional verification detail out of the main path when the format and brief allow.

**Title the piece for its use.** Name the subject and what the reader comes for: the decision or finding with its limits, the task in the reader's words, the puzzle an essay resolves, or an image a story returns to. A topic label can be ideal in a reference index. Add a subheading where readers need to enter, resume, or distinguish sections. "Results" tells a busy reviewer less than "Waits fell on weekdays only"; "Change a booking" helps someone scanning for a task. Don't turn tentative evidence into a verdict. If headings merely interrupt a continuous thought, leave them out. Use lists for parallel choices or steps, paragraphs for reasoning, and neither headings nor bullets in a short conversational reply.

**Check the whole.** Check the first sentence after the title: it should advance the title's promise, not restart with incidental news. Compare both with the source for exact boundaries and certainty. A plausible explanation of individual cases need not explain a difference between groups. Read the title and openings alone: can the intended reader tell what this offers and find the right part? Then describe each part's job in a few words. Look for two doing the same work, an unexplained jump, or a conclusion the reader must assemble from scattered facts. Fix the order and emphasis before adding a preview or recap. For worked contrasts across genres, read [Shaping a piece](references/structure.md) when selecting, cutting, ordering, or titling substantial material.

### 6. Evidence and precision

Match each claim's strength and scope to its evidence. Prefer the concrete number, condition, actor, or time when you have it, and do not let intensifiers, absolute words ("completely", "all", "never"), or confident verdicts stand in for support. Keep observation separate from inference, and association separate from cause. Directness is not overclaiming, and caution is not hedging everything: keep justified certainty, and when a hedge is needed, name its condition ("in the two runs that finished") instead of stacking "may possibly". When editing, the author's claims stay and you flag the gap instead.

> Drafting from a log that shows P95 latency of 900 ms the week before the cache and 200 ms the week after:
> Before: Since the cache went live, the slow-API problem is completely solved.
> After: In the week after the cache went live, API P95 latency dropped from 900 ms to 200 ms.

### 7. Semantic fidelity

Every revision must keep, unless a change was authorized: names, numbers, units, signs, and dates; negation and quantifiers ("only", "all", "some"); comparisons, rankings, and the group compared against; cause versus sequence; obligation versus permission ("must", "may", "should"); conditions and exceptions; time frame and tense; degree of certainty; and who holds which opinion. Keep quotations verbatim and attributed; a named person's quote is evidence, not vague authority to be paraphrased away. Keep code, commands, identifiers, data, and link targets exactly. Compare claim by claim, not by overall impression: a sentence that sounds the same can rank, scope, or qualify differently.

> Before: Out of all the companies whose revenue exceeded RMB 100 million—a group of six—Company A stood alone as the one enterprise that achieved profitability.
> After: Of the six companies with revenue above RMB 100 million, only Company A made a profit.

Dropping "six" or turning "only" into "a few" would change the claim.

### 8. Voice and restraint

Keep what makes the author sound like themselves: first-person judgment, humor, emotion, mixed feelings, specific odd details, deliberate rhythm and punctuation, dialect, and register. Do not turn casual writing into institutional prose, confident writing into hedged prose, or simple writing into telegraphic fragments. Restraint protects the author's voice, not the generic patterns in principle 4: removing a manufactured contrast from a release note is not a loss of voice. Change only what fails one of the three questions; leaving a good text untouched, and saying so, is a correct result.

> Original: This damn printer jammed again—third time now. I seriously want to throw it out the window.
> Poor edit: The printer experienced another paper jam, bringing the cumulative total to three incidents and severely impairing work efficiency.
> Better: Leave it. The poor edit flattens the voice and adds a claim about productivity the author never made.

## Working method

1. Identify the reader, their purpose, the genre, the source of facts, and whether you are drafting, editing, or reviewing. For a substantial text, read all of it and state its central point to yourself; for reference collections identify the lookup tasks instead. Raise a genuine conflict in aims rather than inventing the author's position.
2. Fix missing context and structure before polishing sentences. For each sentence that reads hard, restate the same meaning in the plainest words you can; if nothing is lost, use that. If you cannot, the content is genuinely complex: keep it, and help with splitting and connectives.
3. Before handing over, reread paragraph by paragraph as a reader who has only this page, checking each principle. When editing, compare the result with the source claim by claim.
4. Deliver what was asked, ready to use. Do not narrate your process or list the AI phrases you removed. Add a brief note only for what the user must decide or know: an unsupported claim, a contradiction, a missing fact, or a consequential change.

## Further reference

Routine writing needs only this file. When a passage stays formulaic after revision, or for Chinese- and English-specific patterns, read [AI writing patterns](references/ai-writing-patterns.md). For long, high-stakes, or multi-file documents, or documentation of something that just changed, read [Editorial review](references/editorial-review.md): claim-by-claim comparison and an optional fresh-reader review. `tests/` is for maintaining this skill, not for writing tasks.
