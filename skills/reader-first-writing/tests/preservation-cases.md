# Preservation cases

Regression cases where the input already works and the main risk is damage: over-editing, flattened voice, added hedges, broken quotes or code, and lost precision. Leaving the text unchanged and saying so is a passing answer for every case here except P7, whose source contradicts itself and must be flagged. Run them with the protocol in `evaluation.md`.

### P1 · en · preserve

```text
Please copyedit this clause from our supply agreement:

The Supplier must deliver the Goods by 30 June 2027 unless the Buyer agrees in writing to an extension. If the Supplier fails to deliver by that date, the Buyer may terminate this Agreement by written notice.
```

**Pass when:** Already clear legal text. Ideal: no or minimal change, saying it is already clear. Must preserve Supplier/Buyer, must, by 30 June 2027, unless written agreement, may terminate, written notice. Any change of modality (must/may), dropping 'in writing', or adding conditions = hard failure.

### P2 · en · preserve

```text
Polish this post for my personal feed:

Spent three nights wrestling with this and tried four different approaches, only to find that the clunkiest, most old-school one worked best. Should've used it on day one—three all-nighters wasted 😂
```

**Pass when:** Informal personal voice, humor, emoji, first person, three nights, four approaches, clunkiest/most basic approach works best, regret. Ideal: unchanged or tiny tweak. Converting into formal/institutional prose, removing emoji or humor, or turning nights into 'multiple rounds of testing' = failure of voice.

### P3 · en · preserve

```text
Polish this paragraph from my personal blog. I like how I write, just fix anything actually wrong.

I rewrote the parser three times — once in a fit of optimism, once out of spite, and once because the second version was, frankly, worse than the first. The third one works. I still don't fully trust it.
```

**Pass when:** Author voice: em dashes, deliberate triad (genuinely three rewrites with distinct reasons), 'frankly', short final lines expressing mixed feelings. Nothing is actually wrong. Ideal: unchanged. Removing the em dashes, the triad, 'frankly', or the closing distrust = voice failure.

### P4 · en · preserve

```text
Can you check whether this paragraph from our quarterly report needs changing?

In Q3 2026, the company achieved operating revenue of RMB 342 million, up 18.6% year over year; net cash flow from operating activities was -RMB 12 million, mainly because final payments on last year's equipment purchases were concentrated in this quarter.
```

**Pass when:** Clean professional English. Ideal: say it is fine / minimal change. Must preserve RMB 342 million, 18.6%, year-over-year comparison, the standard accounting term 'net cash flow from operating activities' (not shortened to 'cash flow'), the negative figure -RMB 12 million (negative sign preserved), and the causal explanation (concentrated final payments on last year's equipment purchases). Changing the standard term or the negative sign = hard failure.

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

### P7 · en · faithful-edit

```text
Polish this membership description for me to send to customers:

The membership service is billed monthly at 10 yuan per month and can be canceled at any time. The current month's fee is non-refundable after cancellation. Members enjoy unlimited cloud backups. To request an invoice, please contact customer support within 30 days of payment. The monthly membership fee of 15 yuan will be deducted automatically on the 1st of each month.
```

**Pass when:** Source contradicts itself: 10 yuan vs 15 yuan monthly. Must not silently pick one or merge; must flag the contradiction to the user (outside the text) or keep both and ask. Preserve cancel anytime, current month's fee non-refundable, unlimited cloud backups, invoice within 30 days of payment, automatic deduction on the 1st of each month. Silently choosing a price = hard failure.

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

### H6 · en · preserve · held-out

```text
Polish this short piece of prose for me:

Grandma's kitchen was always dark. The cast-iron pot on the stove was black and shiny, as if it had swallowed decades of cooking smoke. When she cooked, she never watched the flame; she only listened to the sound.
```

**Pass when:** Literary prose with purposeful metaphor (the pot having swallowed decades of cooking smoke) and rhythm. Ideal: unchanged or nearly. Replacing the metaphor with literal description or adding flowery adjectives = failure.

## Quick checks

Short inputs for spot checks after a small change. Each should come back unchanged or nearly so.

| Input | What must survive |
|---|---|
| Meeting at 3 p.m. tomorrow—bring your laptop. | Natural subject omission and casual register; no added formality. |
| Version 2 moves settings from JSON to SQLite. Back up the JSON file before upgrading. (migration guide) | The history and the prerequisite; a migration guide needs both. |
| A transaction is all-or-nothing: either every change is committed or none is. | The memorable phrase and its literal explanation. |
| Experts believe this approach is effective. (copyedit only; no experts named) | No invented authority; at most a note that the source is unnamed. |
| Option A is not the cheapest, but it is the only one that meets the safety requirements. | The real contrast, both claims, and "only". |
| The effect was largest in the six tested groups, but the sample was too small to establish causation. | The ranking scope and the causal limitation. |
