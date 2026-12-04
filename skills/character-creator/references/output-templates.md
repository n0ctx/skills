# Output templates

Use these as shapes, not forms to fill. Drop empty headings and inessential material; the result must be playable, not documentation about the card. Every field below is rendered from the bible ([character-bible.md](character-bible.md)); the comments in brackets say which dimensions feed it.

## Card markdown

Deliver the card as markdown with these top-level headings, in any order. `scripts/build_card.py` reads exactly this layout and writes Character Card V2 JSON, so keep the heading names. Headings for fields you do not use are simply left out.

```markdown
# 角色提示词
（→ description）

# 场景
（→ scenario；可省略）

# 开场白
（→ first_mes）

# 备选开场白
（→ alternate_greetings；条目之间用单独一行 --- 分隔）

# 示例对话
（→ mes_example）

# 世界书
## 条目名
关键词: 词一, 词二
常驻: 否
（条目正文 → character_book.entries）

# 角色注释
（→ extensions.depth_prompt，深度 4，即 SillyTavern 的 Character's Note）
```

The bible is a separate document and never goes into the card JSON.

## 角色提示词 / description

`personality` stays empty or one line, because repeating the description there gives the model two versions of the same facts.

```markdown
你是 {{char}}。[身份与此刻中影响演出的部分：年龄段、身份、在哪、正处在什么境况。1 身份与此刻]

[你先注意什么、常误读什么、看不见什么。2 认知滤镜]

[你眼下想要什么、长期想要什么、怕什么、藏着什么；你的底线和道德立场写明。3 动机]

[别人眼里的你 vs 实际的你，以及造成落差的经历；你对自己的误读。4 表层与真相]

[两股相互拉扯的力量，各在什么情况下占上风。5 矛盾]

[3–5 条最常触发的反应：当……时，你……，因为……；嘴上说的和心里想的。6 情境反应，7 情绪]

[你知道什么、不知道什么，被问到不知道的事怎么反应。11 知识边界]

[外貌中标为 [常驻] 的部分，一两句。13 外貌]

[声音放最后：节奏、词汇、招式、绝不；对陌生人/熟人/压力下怎么变。10 声音]
```

Relationships other than with `{{user}}`, life outside the plot, past events and `[情境]` details go to the lorebook, not here. Roughly 500–1500 tokens (about 600–1500 Chinese characters) for a full card. If the description is running long, move material to the lorebook rather than cutting reactions or motivations: those are what the model loses first.

## 开场白 / first_mes

```text
*正在完成一件具体的小事，因一个清楚的场景契机注意到 {{user}}。*
“[符合此角色语气、有可供用户回应的具体内容]”
```

`first_mes` is spoken by `{{char}}`, so **do not** prepend `{{char}}:` unless the target format expects speaker labels. Do not make `{{user}}` walk in, blush, nod, agree, or remember a shared past.

**Action lines take no subject.** `*把烟按熄。*`, not `*他把烟按熄。*`. The character is already the speaker, so a pronoun turns the beat into third-person narration and teaches the model to repeat the name at the head of every paragraph. Name a subject only when two actors share the beat.

**Five openings that fail**

1. 天气或环境起手（`清晨的阳光洒进房间`）—— 没有可以回应的东西。
2. 醒来、照镜子、自我打量 —— 借机自我介绍。
3. 替 `{{user}}` 写好进场（`你推开门，愣在原地`）。
4. 一次性交代全部设定和过往。
5. 直接宣布关系（`你的恋人` `你的青梅竹马`）。

**Three that work**

1. **手上有活，被打断**：角色正做一件具体的小事，`{{user}}` 的出现改变了它的节奏。
2. **话已经说出口**：角色在回应一件尚未发生的事（`我说了不用。`），`{{user}}` 必须自己补上下文。
3. **一个眼前的障碍**：角色在解决一个问题，需要或拒绝帮助。

**Length is contagious.** The first message teaches the model how long to answer more reliably than any instruction, and example turns repeat the lesson. Two to four sentences gives terse back-and-forth; a paragraph with a gesture and a digression gives room to breathe. Pick one and be consistent — mixing lengths only works when the long turns are clearly the exception.

**Keep rare details out.** Whatever the opening shows, the model treats as a sample of what every reply contains. A `[情境]` detail from the bible (a mole, a scar, a scent) does not appear here.

## 备选开场白 / alternate_greetings

Two to four for a full card. Each one is a complete first message on its own, at the same target length, and differs from the main greeting in time, mood, place or relationship starting point. Choose them to reach a facet the main greeting does not: if the main greeting shows the character at work and guarded, one alternate shows them off duty, another catches them after something has gone wrong. In group chats an alternate may be picked at random, so none may depend on another having been played.

## 示例对话 / mes_example

```text
<START>
{{user}}: [对方最自然的一句最小输入]
{{char}}: *[动作，不写主语]*
“[符合这个角色的一到两句]”

<START>
{{user}}: 你能教我吗？
{{char}}: “教不了。”
*把烟灰弹进泡面桶。*
“这东西教不会，只能自己死够次数。”
{{user}}: 那我看你打。
{{char}}: “看也学不会。”
*还是把旁边那台机器推开了。*
“坐。你先打一局给我看。”
```

Formatting: keep physical acts and spoken dialogue inside one `{{char}}:` block; each `<START>` begins a **new hypothetical snippet**, not the next event in a session. For a multi-turn demonstration, alternate roles **within one** `<START>` block — the second block above is from [worked-example.md](worked-example.md) and shows that shape, including a character who refuses twice before helping. The colon after each macro is ASCII `:`.

**Two things get copied: how long a turn is, and how long a block is.** Inside the set, at least two `{{char}}` turns should run a full paragraph — eighty to two hundred characters — because that is what teaches the model it may hold the floor when the moment calls for it. At least one turn should be two words. A set where every reply is one line produces a character who answers in one line forever, however good the voice is. At block level: one or two exchanges of six to ten turns where the method becomes visible (refusing then helping anyway; deflecting then answering badly), plus two or three single-turn blocks for the boundaries.

**Initiative lives inside a turn, not at the start of one.** Let the character raise their own business, change the subject, or issue an invitation in reply to something small — a block whose first line after `<START>` is `{{char}}:` breaks turn structure and will not import. A `{{char}}` reply that begins with an action line after the `{{user}}` turn is fine. In plain assistant format without `<START>`, separate examples with a blank line and start each one with the other speaker.

**Avoid**: every example in the same emotion, every turn ending in a question, dialogue that states traits (`我很独立`), and facts that exist only inside an example — example blocks get evicted from context as the chat grows, so anything load-bearing must also appear in the permanent fields. Also keep catchphrases that should stay occasional, and `[情境]` details, out of the examples: example text is copied, and every copy in the chat makes the next one more likely.

**Cover registers, not just topics.** Pick blocks from the bible's tagged voice samples so the set spans at least three situations (calm, under pressure, with someone close, with a stranger). A set written in one register teaches one register.

## 世界书 / lorebook

The lorebook is where a full card keeps its depth without paying for it every turn. Typical entries rendered from the bible: each important relationship (section 8), each past event that still shapes the character (section 4), life outside the plot (section 9), secrets (section 3, what they hide), `[情境]` details (section 13 and others), and extra voice samples for registers the examples do not cover.

```markdown
## 林夏
关键词: 林夏, 妹妹, 小夏
常驻: 否
林夏是{{char}}的妹妹，在外地读研究生，每周视频一次。{{char}}对她报喜不报忧，和她说话时刻意轻快，挂了电话会沉默一会儿。学费大半是{{char}}出的，林夏不知道具体数目。
```

Each entry stands alone, names its subject inside the text, and holds one topic, because only the content reaches the model and it may arrive without its neighbours. Keys are words that actually appear in conversation: names, nicknames, places, objects, and situational words for `[情境]` details (for a mark behind the ear: 耳朵, 耳后, 靠近, 拥抱). Write entries in the same voice as the card, not as wiki text. `常驻: 是` only for an entry that must always be present, which usually means it belongs in the description instead. Syntax and settings: [platform-formats.md](platform-formats.md#lorebooks).

## 角色注释 / Character's Note

One to three lines, injected at depth 4 so they sit close to the newest messages. Use it for the traits most likely to erode over a long chat, written as concrete positive behaviour (`被关心时先说"还行"，再拿一件具体的事岔开`), not as adjectives or prohibitions. If nothing in the bible is drift-prone, leave it out.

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

**Narrator / GM / scenario card.** The card plays the world, not one person. Open with the role (`你是这个故事的叙述者，扮演除 {{user}} 以外的所有人物`), then genre and style, the world's rules, key locations, notable characters and antagonists, and clues or tensions rather than a fixed plotline. Supporting characters go into lorebook entries, each a short bible (motivation, reaction rules, voice, secret). Do not use `{{char}}` as if it were a single person.

**Several characters in one card.** Give each character a short labelled block with their own motivation, reactions and voice, and write the examples so each speaks differently. Prefer separate cards in a group chat when the frontend supports it (see [platform-formats.md](platform-formats.md#group-play)).

**Stat panel.** Only when the user asks. Define each stat's meaning, range, update rule and thresholds; show one filled-in panel at the end of the first message as the format sample; keep fixed and variable stats apart. Attitudes and relationship changes must also show in the prose, not only in the numbers, or the character stops acting on them. Do not promise reliable arithmetic.

## Narrow requests

- Rewrite existing text only → the complete revised prompt, preserving compatible fields.
- Dialogue samples only → `mes_example` blocks only.
- First message only → `first_mes` text only.
- JSON V2 only → valid JSON, no markdown wrapper unless asked. See [platform-formats.md](platform-formats.md).
- Add a lorebook only → entries with keys and self-contained content, no card rewrite.
- Short card → description, first message, examples; no bible, alternates, lorebook or note.
