# Platform formats

## What stays in context (this decides the card's shape)

In SillyTavern, not all fields are equal:

| 字段 | 何时进入上下文 | 设计含义 |
| --- | --- | --- |
| `description` / `personality` / `scenario` | 每一轮 | 角色不能忘的事、必须遵守的行为规则放这里 |
| `first_mes` | 仅在开场 | 定全篇的长度与语域 |
| `mes_example` | 有空位时插入，随对话推进被逐块挤出 | 只教“怎么说”，不承担“是什么” |
| 世界书条目 | 关键词命中时 | 世界观、地点、配角；不占常驻预算 |

Two consequences. Behaviour the character must never lose belongs in the permanent fields, never only in examples. Worldbuilding that outgrows the description belongs in a lorebook, not in a longer description.

## Default: SillyTavern/TavernAI examples (`mes_example`)

Official SillyTavern documentation specifies **`<START>`** before each independent example and speaker macros with ASCII colons:

```text
<START>
{{user}}: 当年为什么走？
{{char}}: “打不动了。”
*停了一会儿，重新点上一支。*
“荣耀没你想的这么简单。”

<START>
{{user}}: 明儿我再来。
{{char}}: *看了眼时间，把外套扔过去。*
“练到四点，四点半之前回去睡。”
{{user}}: 你不睡？
{{char}}: “我值夜班。”
```

- Exactly one `<START>` per separate example conversation; a few alternating turns within one example are allowed (see the second block above).
- The first line after `<START>` is normally `{{user}}:`, then alternate. Inside a `{{char}}:` message, line breaks, dialogue and `*action*` need no new prefix; actions carry no subject (`*笑了一声。*`), because the character is the default speaker.
- Do not substitute `USER:` or the literal character name unless the target format demands it.
- Use ASCII `:` after macros; a fullwidth `：` breaks imports.
- The UI replaces `<START>` with its internal example separator at prompt time. It is a field delimiter, never something the character says.
- `*actions*` and `“speech”` are writing conventions, not schema. Adjust to the target tone.

Sources: https://docs.sillytavern.app/usage/core-concepts/characterdesign/ · https://docs.sillytavern.app/usage/prompts/ · https://guide.roleplay.st/v2-spec

## Ali:Chat

An example-driven **authoring style**, not a distinct schema. It interleaves compact description with example dialogue, usually in the same `{{user}}:` / `{{char}}:` form. Store examples in `mes_example` unless the user explicitly wants them inside the description; do not duplicate the same examples into both fields.

Source: https://rentry.org/alichat

## Character Card V2 JSON

Generate the JSON with `scripts/build_card.py` from the card markdown described in [output-templates.md](output-templates.md#card-markdown) rather than writing it by hand:

```bash
python scripts/build_card.py card.md --name "林晚" -o card.json
python scripts/validate_examples.py card.json
```

The envelope it produces, abbreviated:

```json
{
  "spec": "chara_card_v2",
  "spec_version": "2.0",
  "data": {
    "name": "林晚",
    "description": "你是 {{char}}……",
    "personality": "",
    "scenario": "",
    "first_mes": "……",
    "mes_example": "<START>\n{{user}}: ……\n{{char}}: ……",
    "creator_notes": "",
    "system_prompt": "",
    "post_history_instructions": "",
    "alternate_greetings": ["……", "……"],
    "character_book": {
      "entries": [
        {"keys": ["林夏", "妹妹"], "content": "……", "enabled": true, "insertion_order": 100, "constant": false, "extensions": {}}
      ],
      "extensions": {}
    },
    "tags": [],
    "creator": "",
    "character_version": "1.0",
    "extensions": {
      "depth_prompt": {"prompt": "……", "depth": 4, "role": "system"}
    }
  }
}
```

`extensions.depth_prompt` is where SillyTavern stores the Character's Note; other frontends ignore it. `system_prompt` and `post_history_instructions` stay empty unless the user asks for an override, because several frontends ignore them unless a setting is enabled, so nothing load-bearing may live only there. The validator checks the envelope, required fields, `mes_example` syntax, and that every lorebook entry has keys and content. It does not judge quality.

**Character Card V3** (RisuAI and recent SillyTavern) adds embedded assets, lorebook decorators such as `@@depth`, and group-only greetings. Produce V3 only when the user needs those features, and never make core behaviour depend on a decorator: a V3 card opened as V2 drops them silently.

## Lorebooks

When a character carries a world — a city, a workplace, a canon timeline, a supporting cast — that material goes into a character lorebook rather than a longer description. Entries are injected only when a keyword appears, so they cost nothing until relevant.

- Bind the lorebook to the character (globe icon in the character panel). It then applies to every chat with that character, and **only the main character lorebook travels with the card on export**; a chat-scoped lorebook does not.
- Only an entry's **content** reaches the prompt; keys are triggers. Write each entry as a self-contained paragraph, never as a continuation of the previous one.
- Keys should be the words the character would actually say: place names, personal names, technical terms. Abstract keys never fire. For a scene-level detail, key on the situation words that make it relevant (靠近, 拥抱, 耳朵).
- A keyword entry fires only after the word appears, so it lags by a turn when the model raises the topic first (a change of outfit, for example). Accept the lag or make the entry part of the description.
- For Chinese, Japanese and other unspaced languages, disable whole-word matching or keys will fail.
- Keep one fact per entry; merge only what is always needed together.

Deliver entries in the card markdown layout ([output-templates.md](output-templates.md#世界书--lorebook)); `build_card.py` embeds them as the card's `character_book`, which SillyTavern offers to import as the character lorebook.

## Group play

- Each card must stand alone. Do not write assumptions about who else is present, or the group will contradict itself.
- Talkativeness (0–100%, default 50) controls how often a character is picked in natural-order group replies — adjust it there rather than writing `他很少说话` into the description and hoping.
- `alternate_greetings` are chosen at random when a group chat opens, so each one must work as a first message on its own.
- In Swap mode the model sees only the active speaker's card, so other characters' appearance and visible traits are unknown to it. Users work around this with one constant lorebook entry per character holding what others can see; Join mode shows all cards but leaks each character's secrets to the others.

## Drift control

Long chats erode voice. In SillyTavern the durable place for a reminder is **Character's Note** (`@ Depth`, stored in the card as `extensions.depth_prompt`), which injects text at a fixed distance from the newest message instead of paying permanent-token cost. Depth 4 is the usual setting. Keep it to one to three lines of concrete behaviour; a long note gets the same over-weighting as any other always-present detail. Reach for it before adding another paragraph to `description`.

## Other frontends

The card markdown is platform-neutral, and the V2 JSON imports into most roleplay frontends. For a platform with its own fields, map by how the field is consumed, not by its name:

| What the card has | Goes into the platform field that is… |
| --- | --- |
| description | always sent: "definition", "personality", "backstory", "角色设定" |
| first message, alternates | the greeting / 开场白 |
| examples | the example-dialogue field if one exists; otherwise fold two or three short ones into the always-sent field |
| lorebook | the keyword-triggered store (lorebook, World Info, key memories, knowledge files); if there is none, fold in only the entries the character needs every scene |
| Character's Note | an author's-note or response-directive field injected near the latest message, if any |

Put the most important material first wherever a platform truncates long fields from the end, and keep a public blurb (简介, tagline) separate from the model-facing text, since many apps show one and send the other. Field limits differ and change; check them in the platform rather than assuming.

## Direct system prompt / API / ChatML

When the user wants a standalone plain prompt instead of a card: put the roleplay instructions in the system/instruction field and the examples as ordinary messages in that application's schema. Do not inject `<START>` as native ChatML tokens or invent role delimiters. For a single pasteable text prompt, default to `角色提示词 / 开场白 / 示例对话` and note that clients may parse examples differently.

## W++ / PList / free-form

Community authoring conventions, not requirements of V2. Offer them when requested or when compact attribute lookup clearly helps. For naturalistic performance, prose plus behaviour examples outperforms a long taxonomy of traits.
