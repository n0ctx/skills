# Stock phrasing and fixation

"Slop" is phrasing that marks text as machine-written: the same turns of phrase, the same micro-expressions, the same structures, in every card and every reply. It enters a chat from three places — the card, the preset (the frontend's system prompt and style instructions), and the chat history once a pattern has appeared a few times — and the card is the only one of the three this skill controls. Keep the card from planting it.

## What to look for

**Chinese.** The patterns Chinese-speaking users complain about most, in rough order of frequency (English glosses below; `lint_prompt.py` matches the Chinese originals):

- Negation pivot: "not X… but rather Y…" or "not X… just Y…", especially as a sentence's punchline.
- Closing cliché: "that's enough" or "…will do", a closing line that sums up or elevates the moment.
- Simile padding in a plain scene: "voice flat as if talking about today's weather", "like…", and hedges such as "seems", "as if", "as though", "just like".
- Micro-expression clichés: "corner of the mouth curving slightly", "blinked", "Adam's apple bobbed", "fingertips went slightly pale", "caught it steadily".
- Em-dash overuse and stacked three-item short-sentence parallelism.
- Omniscient viewpoint: narration that explains the character's motive while they act.

**English.** `shivers down her spine`, `a mix of X and Y`, `barely above a whisper`, `ozone`, `smirk`, `eyes sparkling with mischief`, `maybe, just maybe`, `the air thick with tension`, and the closing question that hands the turn back.

**Archetype words.** `aloof`, `icy`, `genius`, `never rattled`, `scheming`, `yandere` used as a description rather than a genre tag. They pull in the whole stock character. Replace each with the behaviour and its cost.

## What works

**Reduce the triggers in the card.** Write appearance as plain fact without metaphor, and only what breaks the default picture. Give every detail a reason: if you cannot say why the character has it, delete it. Write the action, not its interpretation (`her hand is shaking` is enough). Do not describe things that are not in the scene.

**Write the card in the voice you want back.** Models mirror the prose they are given. A card for a terse character written in ornate prose gets ornate replies.

**Pair any ban with what to do instead.** A bare list of forbidden phrases, pasted into a prompt, works as a list of suggestions; users of several models report seeing the banned phrases more, not less. If the card needs a style instruction at all, state the positive behaviour (`write only visible actions and spoken words`), and keep forbidden-word lists in the lint script, never in the card.

**Leave style instructions to the preset** when the runtime has one. A card's job is the character; global style rules in the card conflict with the user's preset. On platforms without a preset (most mobile apps, general assistants), a short positive style line in the card is appropriate.

**Leave some imperfection.** Readers recognise machine text by its polish as much as by its phrases: every detail purposeful, every line witty. Allow plain lines, an aimless remark, at most one clever turn per reply.

## Detail fixation

A minor detail that the model mentions in every reply (a mole, a ring, a cigarette, a scent, a catchphrase) is the same mechanism at the level of content. What is known:

- Supported: models use persona attributes whether or not the moment calls for them, overuse rises with the number of attributes in the card, and asking the model to reason first or self-correct cuts it by only a few percent. Removing the detail from always-sent text is the most reliable fix. In image models, an object merely mentioned in the prompt drew most of the attention a requested object gets and was over-rendered in 41–73% of images; removing it from the prompt was the dependable fix, though one model also obeyed an explicit exclusion.
- Contested or failed: `don't mention…` (several guides report it backfires; some users say newer frontier models comply); `rarely…` / `not everything is connected to…` (failed in the one first-hand report); high repetition penalty (side effects above about 1.3); logit bias (single tokens only, ignored by some APIs); lorebook probability or cooldown and random macros (documented features, no reports of using them for this).
- Untested: moving a scene-level detail into a keyed lorebook entry, or writing its observation condition into the description. Both are reasonable; neither has evidence.

So the card-side rule is the salience tagging in [character-bible.md](character-bible.md#salience-where-each-concrete-detail-goes): only `[core]` details go into always-sent text, and none of the rare ones appear in `first_mes` or the examples.

When the user reports fixation in a running chat, look beyond the card. Check the preset for lines that demand vivid or sensory detail, which practitioners repeatedly trace fixation to; and tell the user that replies already containing the repetition act as examples for the next reply, so editing or regenerating them breaks the loop.

## Check

`scripts/lint_prompt.py` scans for the patterns above (keeping its Chinese stock-phrase patterns alongside English ones), lists the concrete details in permanent fields and examples, and flags frequency-rationing lines. It reports pattern hits, not verdicts: a single hedge word in a character's own speech can be right. Fix patterns that repeat or that sit in the narration.
