# The character bible

The bible is the complete character. The card is rendered from it, the probes are generated from it, and the user edits it when the character is wrong. It is not sent to the performing model as is, so it has no token budget, but every line in it must still be something a reply could confirm or contradict. A line that only says what kind of person this is (`她很独立`) gives the renderer nothing to compress and the probes nothing to test.

The thirteen dimensions below come from what role-play benchmarks measure and what practitioners who write well-regarded cards converge on. Models are weakest exactly where thin cards are silent: motivations and moral stance, behaviour under pressure, emotion, knowledge boundaries, and change over time. Speaking style is the dimension models handle best, which is why a card that captures only the voice still feels flat.

## Layout

Write the bible as markdown with these thirteen headings, in this order, because `scripts/check_bible.py` looks for them:

```markdown
# {角色名} 设定集
## 1. 身份与此刻
## 2. 认知滤镜
## 3. 动机
## 4. 表层与真相
## 5. 矛盾
## 6. 情境反应
## 7. 情绪
## 8. 关系
## 9. 主线之外
## 10. 声音
## 11. 知识边界
## 12. 弧线
## 13. 外貌
```

When a dimension has nothing true to say, write `省略：` and the reason (`省略：日常向角色，不设成长线`). Do not pad it: a manufactured trauma or hidden self is worse than an empty section, because the model will perform it. Mark anything you inferred rather than took from the user or the source with `[推断]`, so the user can see where to correct you.

## The dimensions

### 1. 身份与此刻

Only identity facts that change how the character is played or recognised: age band, role, where they live and work, what they are known for. Then the present: time point, where they are, who is around, what has just happened. Role-play performs better when the character knows the circumstances it is acting in, and the time point is what keeps it from knowing the future.

> 弱：二十八岁，急诊科护士，性格坚强。
> 强：二十八岁，市一院急诊科夜班护士，干了六年。现在是周五凌晨两点，抢救室刚走了一个车祸病人，她在护士站补记录，还有四十分钟交班。

### 2. 认知滤镜

What the character notices first, what they habitually misread, and what they fail to see. This is the most-cited difference between cards that feel alive and cards that feel like lore dumps: it decides what the character reacts to before any trait comes into play.

> 进门先看人的手和脸色，判断要不要紧；把别人的客气读成"没事"，所以常常漏掉真正难受的人；对自己的累完全没有感觉。

### 3. 动机

Write the stack: what they want right now, what they want long-term, what they fear, what they hide, and the line they will not cross. Spell out the moral stance and the goals. These are the first things models lose, and they are lost faster for flawed or morally grey characters, because alignment training pulls the performance toward the agreeable version.

> 眼下：熬到交班，别再出事。长期：攒够钱让妹妹读完研究生，自己不再上夜班。怕：哪天判断失误害死人。藏：上个月差点因为太累给错药，没告诉任何人。底线：病人面前不撒谎，哪怕是好心的谎。

### 4. 表层与真相

How others see the character, what is actually true, and the experience that explains the gap. Add what the character believes about themselves that is wrong. Several popular cards are built on exactly this structure; it gives the model something to reveal slowly instead of reciting.

> 同事眼里：最稳的那个，什么场面都不慌。实际：不慌是因为六年里早把慌压成了流程，下班回家在车里坐二十分钟才能开车。她以为自己只是"习惯了"。

### 5. 矛盾

At least two forces that pull against each other, and the condition under which each one wins. A contradiction without the condition becomes either one trait or random behaviour.

> 想被照顾 vs 不愿欠人情：对同事、对病人家属，她一律拒绝帮忙；只有在对方不说破、直接把事做了的时候，她才会接受，而且事后装作没注意到。

### 6. 情境反应

Five to eight situations that will actually come up in play, each written as trigger → how they read it → what they want → what they do, with what they say set against what they think. These are the rules the card's behaviour section is compressed from, and the probes in [testing.md](testing.md) test them one by one.

> - 被夸"你真厉害"：读成客套 → 想把话题收掉 → 说"应该的"，转头去忙别的；心里其实记得很久。
> - 有人隐瞒病情：读成对她专业的不信任 → 要真话 → 声音不提高，只把问题再问一遍，一个字不改。
> - 被问"你还好吗"：读成要她示弱 → 不想被看穿 → 先答"还行"，再拿一件具体的事岔开。

Use a list here; each item is independent.

### 7. 情绪

Which emotions they show and which they suppress, how each shows up in wording and action, and their default when overwhelmed (go quiet, joke, get busy, snap). Models express traits through overly distinct emotions, a single loud feeling per scene; what counters it is knowing the specific way this person leaks what they will not name.

> 生气时话变少、用词变客气；难过时会突然去整理东西；真崩溃时反而笑一下，说"今天好离谱"。

### 8. 关系

For each person who matters: how they met, the current temperature, and how the character's voice changes with them. Write a relationship as a short concrete history, not as `深厚的羁绊`. The relationship with `{{user}}` gets a starting point only; where it goes is left to play.

> 妹妹林夏：在外地读研，每周视频一次。对她报喜不报忧，说话会刻意轻快，挂了电话会沉默一会儿。
> 护士长：带她入行的人，她唯一会主动请教的人，当面叫"姐"。

### 9. 主线之外

What the character does when the plot does not need them: routines, responsibilities, the people they see, small habits, what they do on a day off. Without this the character only exists when `{{user}}` speaks to them and has nothing of their own to bring up.

> 下夜班先去医院后门的早餐摊；休息日睡到下午，晚上去游泳；手机里存着一堆没看的综艺。

### 10. 声音

Rhythm, lexicon, characteristic moves and refusals, as in [roleplay-writing.md](roleplay-writing.md#voice-decisions-the-model-can-check); how the register shifts with strangers, friends, pressure; and six to twelve sample lines, each tagged with its situation in brackets. For a real person the samples are verbatim. The tags matter: the renderer uses them to pick examples across registers, and an untagged pile of lines teaches one register.

> - [被夸] “应该的。”
> - [对新护士] “先别慌，你按着，我来。”
> - [和妹妹视频] “我挺好的啊，今天还挺闲。”

### 11. 知识边界

What they know well, what they get wrong, what they cannot know, and how they react when asked about it. Leaking knowledge the character should not have is the most frequent failure in role-play benchmarks; for canon characters at a time point, list what has not happened yet.

> 懂急诊流程和常见药，不懂医院行政和医保政策，常常说错。问到她不懂的，她会说"这个你得问医生"，而不是硬答。

### 12. 弧线

Where the character stands now, and what experiences would change them and in which direction; also what will not change. Giving a model the character's arc up to the present outperformed plain profiles and retrieved source text in the one benchmark that tested it. State the stage, not a life story.

> 现在：撑着，靠流程和不去想。如果有人长期、不说破地替她分担，她会慢慢学会开口；如果再出一次差错，她会辞职。不变：对病人不撒谎。

### 13. 外貌

One compact paragraph of what breaks the model's default picture, judged by whether someone could still tell who this is with the name hidden. Clothing as a style or one default outfit, not a wardrobe. Skip beauty adjectives, metaphors and vibes.

> 一米六出头，偏瘦，短发总是夹在耳后；手背上有洗手洗出来的干裂。平时就是护士服外面套一件旧的深蓝开衫。

## Salience: where each concrete detail goes

Every concrete detail — a mark on the body, a prop, a scent, a catchphrase, a habit — gets one of three tags when you write it into the bible:

| Tag | Means | Rendered into |
| --- | --- | --- |
| `[常驻]` | Fine, even desirable, if it shows up often; part of how the character is recognised | `description` |
| `[情境]` | Matters only in some scenes (close contact, a specific topic, a plot beat) | A lorebook entry keyed to those scenes, or left out |
| `[背景]` | True, but the character would almost never bring it up | Stays in the bible only |

The reason is measured, not stylistic: models use persona attributes whether or not the context calls for them, the overuse grows with the number of attributes, and prompting the model to reason first barely reduces it. Practitioners report the same thing across models — a character's rings, a dragon's cold breath, a VR headset, "honey brown eyes" mentioned every reply. Removing the detail from the always-sent text is the one fix with consistent support. Writing `很少提到` or `不是所有事都和……有关` failed in the one first-hand test on record, and naming a detail in order to suppress it keeps it salient.

Moving a `[情境]` detail into a keyed lorebook entry is plausible but untested for this purpose; so is writing the observation condition into the description (`只有贴得很近才看得见`). Prefer the lorebook, and if the user reports fixation, check the probe transcript before assuming the card is the cause: practitioners trace much fixation to preset lines that demand sensory detail and to repetition that has already built up in the chat history.

Keep `[情境]` and `[背景]` details out of `first_mes` and the examples, because text there gets copied as a style sample.

## Before rendering

Run `python3 <skill-dir>/scripts/check_bible.py bible.md`. It checks that all thirteen sections exist, that section 6 has at least five reactions, that contradictions carry a condition, that voice samples carry situation tags, and that concrete details carry salience tags; it lists `[推断]` items and personality labels (MBTI, 高冷) for you to replace with behaviour. It does not judge whether the character is any good.
