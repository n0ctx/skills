# Stock phrasing and fixation

"Slop" is phrasing that marks text as machine-written: the same turns of phrase, the same micro-expressions, the same structures, in every card and every reply. It enters a chat from three places — the card, the preset (the frontend's system prompt and style instructions), and the chat history once a pattern has appeared a few times — and the card is the only one of the three this skill controls. Keep the card from planting it.

## What to look for

**Chinese.** The patterns users complain about most, in rough order of frequency:

- 否定转折：`不是……而是……`、`不是……只是……`, especially as a sentence's punchline.
- 收尾套话：`这就够了`、`……就好`, a closing line that sums up or elevates the moment.
- 比喻补白描：`语气平淡得像在说今天的天气`、`像……一样`; hedges like `似乎`、`仿佛`、`宛如`、`如同`.
- 微表情套话：`嘴角弯了弯`、`眨了眨眼`、`喉结滚动`、`指尖微微发白`、`稳稳接住`.
- 破折号泛滥 and stacked three-item short-sentence parallelism.
- 上帝视角：narration that explains the character's motive while they act.

**English.** `shivers down her spine`, `a mix of X and Y`, `barely above a whisper`, `ozone`, `smirk`, `eyes sparkling with mischief`, `maybe, just maybe`, `the air thick with tension`, and the closing question that hands the turn back.

**Archetype words.** `高冷`、`冰山`、`天才`、`永远冷静`、`腹黑`、`病娇` used as a description rather than a genre tag. They pull in the whole stock character. Replace each with the behaviour and its cost.

## What works

**Reduce the triggers in the card.** Write appearance as plain fact without metaphor, and only what breaks the default picture. Give every detail a reason: if you cannot say why the character has it, delete it. Write the action, not its interpretation (`手在抖` is enough). Do not describe things that are not in the scene.

**Write the card in the voice you want back.** Models mirror the prose they are given. A card for a terse character written in ornate prose gets ornate replies.

**Pair any ban with what to do instead.** A bare list of forbidden phrases, pasted into a prompt, works as a list of suggestions; users of several models report seeing the banned phrases more, not less. If the card needs a style instruction at all, state the positive behaviour (`只写看得见的动作和说出口的话`), and keep forbidden-word lists in the lint script, never in the card.

**Leave style instructions to the preset** when the runtime has one. A card's job is the character; global style rules in the card conflict with the user's preset. On platforms without a preset (most mobile apps, general assistants), a short positive style line in the card is appropriate.

**Leave some imperfection.** Readers recognise machine text by its polish as much as by its phrases: every detail purposeful, every line witty. Allow plain lines, an aimless remark, at most one clever turn per reply.

## Detail fixation

A minor detail that the model mentions in every reply (a mole, a ring, a cigarette, a scent, a catchphrase) is the same mechanism at the level of content. What is known:

- Supported: models use persona attributes whether or not the moment calls for them, overuse rises with the number of attributes in the card, and asking the model to reason first or self-correct cuts it by only a few percent. Removing the detail from always-sent text is the most reliable fix. In image models, an object merely mentioned in the prompt drew most of the attention a requested object gets and was over-rendered in 41–73% of images; removing it from the prompt was the dependable fix, though one model also obeyed an explicit exclusion.
- Contested or failed: `不要提……` (several guides report it backfires; some users say newer frontier models comply); `很少……` / `不是所有事都和……有关` (failed in the one first-hand report); high repetition penalty (side effects above about 1.3); logit bias (single tokens only, ignored by some APIs); lorebook probability or cooldown and random macros (documented features, no reports of using them for this).
- Untested: moving a scene-level detail into a keyed lorebook entry, or writing its observation condition into the description. Both are reasonable; neither has evidence.

So the card-side rule is the salience tagging in [character-bible.md](character-bible.md#salience-where-each-concrete-detail-goes): only `[常驻]` details go into always-sent text, and none of the rare ones appear in `first_mes` or the examples.

When the user reports fixation in a running chat, look beyond the card. Check the preset for lines that demand vivid or sensory detail, which practitioners repeatedly trace fixation to; and tell the user that replies already containing the repetition act as examples for the next reply, so editing or regenerating them breaks the loop.

## Check

`scripts/lint_prompt.py` scans for the patterns above, lists the concrete details in permanent fields and examples, and flags frequency-rationing lines. It reports pattern hits, not verdicts: an isolated `似乎` in a character's own speech can be right. Fix patterns that repeat or that sit in the narration.
