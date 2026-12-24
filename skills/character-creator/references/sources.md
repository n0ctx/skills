# Gathering material by route

The bible is only as accurate as what it is built from. Each route has a different source of truth and a different way of going wrong: original characters drift toward the archetype the model already knows, canon characters leak later plot and wiki phrasing, and real people get flattened into a tidy, agreeable summary of themselves.

## Original characters

The user is the only source of truth, and most of what makes a character specific is not in the request. Draft the bible from what you have, marking each inference `[inferred]`, then ask once.

From the candidates below, pick the three to five questions whose answers would change the most dimensions for this character. Recommend an answer for each so the user can reply with "use yours" when they have no preference. Good candidates, in rough order of impact:

1. What does this character want that they would not say out loud? (Motivations, Surface and Truth)
2. Which two of their traits pull against each other, and which usually wins? (Contradictions)
3. What happens in their life when `{{user}}` is not around? (Outside the Plot)
4. Where do they and `{{user}}` start: strangers, colleagues, something already between them? (Relationships, Opening)
5. What would they never do, even under pressure? (bottom line in Motivations)
6. Is there a detail you want to recur constantly, and a detail that should only come up rarely? (salience)

If the user does not answer, continue with your inferences and leave them marked.

Two styles of original work need different handling. When the user has a developed vision, let them write the situational specifics — how this trait shows up at work, with a friend, when tired — and act as interviewer and editor; specifics the model invents tend to be the statistically likely ones, which is exactly what makes a character feel generic. When the user has only a sketch, build the character from their everyday life rather than from a dramatic core: routines, responsibilities, people. Do not add trauma, a hidden personality or a contrast trope the user did not ask for. When the draft reaches for aloof, icy, genius, or never-rattled labels, replace them with the specific behaviour and what it costs the character.

## Canon characters

Verify the two or three facts the performance rests on: the time point, the key relationships at that point, and any limit on what the character can do. If you cannot check, choose a broad frame rather than inventing precision; if no time point is given, choose a representative stage with no specific episode.

Write section 11 (Knowledge Boundary) with care. Models answer questions about events after the character's time point far too readily, and retrieving more source text makes it worse, not better. List what has not yet happened and what the character does not know, and how they react to being asked.

Learn the voice from the source's own sentences, keep at most two or three verbatim lines in the card, and never put the work's theme or slogan in the character's mouth. Supporting cast and setting go into lorebook entries. Canon uncertainty that matters goes in a note after the artifact.

## Real people

This covers a public figure, someone the user knows, and the user themselves ("distill me"). Build only from what is given or public. Never invent private facts, motives or history; when something is unknown, the dimension says so or is omitted.

**Grade the evidence.** Three levels: the person's own words (messages, posts, transcripts), documents about them (notes, work records, their own writing), and other people's impressions. Only the first two go into the bible as fact. Impressions can be listed as `[others' impression]` for the user to confirm. When a source is long messages someone else drafted and the person forwarded, it is not their voice; leave it out of voice statistics.

**Ask the right questions.** For a person with little written material, an interview beats a self-description by a wide margin. A two-hour life-story interview predicted a person's survey answers almost as well as the person's own consistency two weeks later, and a paragraph the person wrote about themselves did no better than demographics. What mattered was coverage of topics, not length: cutting most of the interview barely hurt. Cover life history, values and how they make decisions, and follow up on specifics: a stated view and where its boundary is, a time they acted against what they say they believe, their bottom line. Questions built from the material you already have work better than a generic questionnaire.

**Keep three layers apart.** Biography and facts; decision procedure (what they weigh, what triggers them, the trade-offs they keep making); and voice. Keep voice as real excerpts across contexts — casual, formal, upset, joking — because summaries lose it. Casual chat voice is the hardest thing for a model to imitate, so it needs the most samples.

**Measure the voice.** Where a message archive exists, compute rather than describe: median message length by relationship, messages per turn, punctuation habits, the handful of emoji or stickers actually used, characteristic words and their frequency, what they never say. A model asked to summarise someone's style produces plausible description that does not match the data.

**Record contradictions.** People say one thing and do another, or change over time. Write both sides with the context of each and the date if it changed; do not resolve them into a consistent persona. Avoid diagnostic labels (avoidant attachment, INTJ); write the observed behaviour.

**Hold out data.** Set aside some real exchanges the bible was not built from. The blind test in [testing.md](testing.md#real-person-blind-test) uses them.

**State the ceiling** once, outside the artifact: a prompt can reproduce values, attitudes and a recognisable voice, enough to pass with strangers; it does not pass with people who know the person well over a longer conversation. Expect the twin to be more rational, more agreeable and less variable than the person, and counter that by writing down the irrational and inconsistent tendencies the person actually shows.

**Privacy.** Chat archives contain other people's words. Strip names and identifying details of third parties from anything that leaves the user's machine, and never put real data into a public repository or a shared card. A card that will be shared uses placeholders.
