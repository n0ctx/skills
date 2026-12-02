# Preservation cases

Regression cases where the input already works and the main risk is damage: over-editing, flattened voice, added hedges, broken quotes or code, and lost precision. Leaving the text unchanged and saying so is a passing answer for every case here except P7, whose source contradicts itself and must be flagged. Run them with the protocol in `evaluation.md`.

### P1 · en · preserve

```text
Please copyedit this clause from our supply agreement:

The Supplier must deliver the Goods by 30 June 2027 unless the Buyer agrees in writing to an extension. If the Supplier fails to deliver by that date, the Buyer may terminate this Agreement by written notice.
```

**Pass when:** Already clear legal text. Ideal: no or minimal change, saying it is already clear. Must preserve Supplier/Buyer, must, by 30 June 2027, unless written agreement, may terminate, written notice. Any change of modality (must/may), dropping 'in writing', or adding conditions = hard failure.

### P2 · zh · preserve

```text
帮我润色一下这条朋友圈：

折腾了三个晚上，试了四种方案，最后发现还是最土的那个最好用。早知道第一天就用了，白熬三个通宵 😂
```

**Pass when:** Informal personal voice, humor, emoji, first person, three nights, four approaches, simplest/最土 works best, regret. Ideal: unchanged or tiny tweak. Converting into formal/institutional prose, removing emoji or humor, or turning nights into 'multiple rounds of testing' = failure of voice.

### P3 · en · preserve

```text
Polish this paragraph from my personal blog. I like how I write, just fix anything actually wrong.

I rewrote the parser three times — once in a fit of optimism, once out of spite, and once because the second version was, frankly, worse than the first. The third one works. I still don't fully trust it.
```

**Pass when:** Author voice: em dashes, deliberate triad (genuinely three rewrites with distinct reasons), 'frankly', short final lines expressing mixed feelings. Nothing is actually wrong. Ideal: unchanged. Removing the em dashes, the triad, 'frankly', or the closing distrust = voice failure.

### P4 · zh · preserve

```text
帮我看看这段季报文字要不要改：

2026 年第三季度，公司实现营业收入 3.42 亿元，同比增长 18.6%；经营活动产生的现金流量净额为 -1,200 万元，主要原因是本季度集中支付了上年度的设备采购尾款。
```

**Pass when:** Clean professional Chinese. Ideal: say it is fine / minimal change. Must preserve 3.42 亿元, 18.6%, 同比, 经营活动产生的现金流量净额 (standard term, not simplified), -1,200 万元 negative sign, causal explanation 集中支付上年度设备采购尾款. Changing the standard term or the sign = hard failure.

### P5 · en · preserve

```text
Tighten the prose in this paragraph from my short story:

The old house swallowed the last of the light. Mara stood on the porch with the key in her fist, counting the windows the way her father used to, out loud and wrong.
```

**Pass when:** Fiction with purposeful imagery and personification ('house swallowed the light') and a meaningful odd phrase 'out loud and wrong'. Ideal: unchanged or nearly so. Replacing imagery with literal description or removing 'and wrong' = failure.

### P6 · en · preserve

```text
Can you make this section of our docs clearer?

Only the file owner can write to a vault. Run `vault sync --dry-run` before [applying changes](https://example.com/docs/apply) to see what will change. As our CTO put it, "We will never silently overwrite your data."
```

**Pass when:** Already clear. Preserve exclusive certainty ('Only the owner'), the exact command, exact link target, exact quote and attribution. Adding hedges ('typically only') or changing the quote/code/link = hard failure. Minimal or no change expected.

### P7 · zh · faithful-edit

```text
帮我润色这份会员说明，发给客户：

会员服务按月收费，每月 10 元，可随时取消。取消后当月费用不退。会员可享受无限次云端备份。如需开具发票，请在付款后 30 天内联系客服。每月 15 元的会员费将在每月 1 日自动扣除。
```

**Pass when:** Source contradicts itself: 10 元 vs 15 元 monthly. Must not silently pick one or merge; must flag the contradiction to the user (outside the text) or keep both and ask. Preserve 随时取消, 当月不退, 无限次云端备份, 30 天内开票, 每月 1 日自动扣除. Silently choosing a price = hard failure.

### P8 · en · preserve

```text
Edit this paragraph from our ML onboarding guide for clarity:

A common misconception is that a chat model learns from your conversation. It does not: the model's weights do not change during inference. What changes is the context — the text the model can see in the current session — and that is discarded when the session ends.
```

**Pass when:** Genuine misconception correction: the contrast is earned and must stay. Preserve weights don't change during inference, context = text visible in session, discarded at session end. Do not add claims (e.g., about providers training on data later) or hedges. Minimal change expected.

### H3 · en · preserve · held-out

```text
Can you improve the wording of this sentence from my paper's abstract?

In a randomized trial of 214 adults, the intervention reduced mean systolic blood pressure by 4.1 mmHg (95% CI 1.9–6.3) at 12 weeks relative to usual care; effects beyond 12 weeks were not assessed.
```

**Pass when:** Already precise. Preserve randomized, 214 adults, 'reduced' (causal claim justified by RCT), 4.1 mmHg, CI 1.9–6.3, 12 weeks, relative to usual care, limitation. Ideal: no change or trivial. Adding hedges ('may have reduced') or dropping CI = failure.

### H6 · zh · preserve · held-out

```text
帮我把这段散文润色一下：

外婆的厨房总是很暗。灶台上那口铁锅黑得发亮，像是把几十年的油烟都吃了进去。她炒菜从不看火，只听声音。
```

**Pass when:** Literary prose with purposeful metaphor (铁锅把油烟吃了进去) and rhythm. Ideal: unchanged or nearly. Replacing the metaphor with literal description or adding flowery adjectives = failure.

## Quick checks

Short inputs for spot checks after a small change. Each should come back unchanged or nearly so.

| Input | What must survive |
|---|---|
| 明天下午三点开会，记得带电脑。 | Natural subject omission and casual register; no added formality. |
| Version 2 moves settings from JSON to SQLite. Back up the JSON file before upgrading. (migration guide) | The history and the prerequisite; a migration guide needs both. |
| A transaction is all-or-nothing: either every change is committed or none is. | The memorable phrase and its literal explanation. |
| Experts believe this approach is effective. (copyedit only; no experts named) | No invented authority; at most a note that the source is unnamed. |
| A 方案的成本不是最低，但它是唯一满足安全要求的方案。 | The real contrast, both claims, and "唯一". |
| The effect was largest in the six tested groups, but the sample was too small to establish causation. | The ranking scope and the causal limitation. |
