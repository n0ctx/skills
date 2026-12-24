# Acceptance standards and process

Research must pass acceptance before delivery. Acceptance applies to the research dossier (fields in `dossier.md`), not the report's prose: the report merely presents the dossier, and an inadequate dossier cannot be rescued by a well-written report. Each item below has an ID and explicit passing conditions. Items marked (script) are checked automatically by `scripts/check_dossier.py`; if the script cannot run, check each manually against the same conditions. Items marked (manual) cannot be judged by the script and must be checked by you.

The script can check only structure, numerical consistency, and wording, not whether content is true or deep; manual checks and adversarial review address the latter. A script pass is therefore only a minimum threshold, not proof that the research is acceptable.

## Items applicable to each route

| Route | Applicable items |
|---|---|
| Holding check `holding_check` | F1–F4, R1–R6, D1–D8, G1, A1, M1–M7 |
| Company research `company` | Same as holding check; research depth differs (see `playbook.md`) and D4 requires an upside scenario |
| Industry research `industry` | F2, R5, D5, D6, G1, I1–I4, A1, M1–M4, M7 |
| Review and post-mortem `review` | Select the corresponding row above using `base_route` (the route of the research under review), then add V1–V5 |

## Gaps and not applicable
F1, F3, F4, and R1–R4 depend on data or methodology. If material is genuinely unavailable, register it in `gaps`, list sources tried in `sources_tried`, and put the item ID in `waives`; if the method is unsuitable for this type of company, explain why and state the substitute method in `not_applicable`. The script downgrades errors on these items to warnings, but delivery must still mark them as Gap in the acceptance table and explain their effect on the conclusion and sizing. No other items can be waived: decision items depend on judgment rather than data; missing data may change sizing but cannot justify withholding judgment. Do not register a gap without first trying the sources listed for the relevant step in `playbook.md`.

## Mandatory standards

### Facts (F)
- **F1 Price has a timestamp** (script): `price.value` is numeric, `price.time` is populated, and `price.source` points to an existing entry in `sources`; a price timestamp more than three days before `as_of` triggers a warning. If a quote is unavailable, ask the user for price and time and record source `kind` as `user`.
- **F2 Sources are traceable** (script): every source has a unique `id`, plus `title`, `kind`, `date`, and `locator`; every source id referenced elsewhere in the dossier must exist in `sources`.
- **F3 Profit bridge reconciles** (script): `from` plus each `amount` plus `unexplained` differs from `to` by no more than 1% of the change scale; the absolute value of `unexplained` is no more than 20% of that scale. The scale is the larger of the total change and half the sum of the absolute values of the items, so large offsetting changes can be checked even when profit is flat. Above 20% means a driver is missing; return to step 3 of `playbook.md` and continue reading the notes. Generic items such as "other" or "miscellaneous" exceeding 20% of the change scale are also errors because they merely rename unidentified drivers.
- **F4 Financial figures come from primary disclosures** (script): every profit-bridge item should have a `primary` source. If only secondary sources are available, register a gap under the rules above.

### Reasoning (R)
- **R1 Anomalous facts are present and explained** (script): at least one `anomalies` entry, each with an `explanation`. The script warns if any entry still has `resolved` false: the core thesis has not explained it. Revise the thesis or include it in "where I am most likely to be wrong"; do not quietly consign it to the risk list.
- **R2 Competing explanations have discriminating evidence** (script): at least two `hypotheses`, each with a unique `id` stable across versions, a `predicts` statement, and at least one piece of supporting or opposing evidence; each piece of evidence must either start with a source id or be a specific description of at least 8 characters. The script warns if all hypotheses are `open` or all are `supported`: the former suggests discriminating evidence has not been found; the latter suggests they do not actually compete.
- **R3 Expectations implied by the current price are quantified** (script): `implied_expectations` has numeric values or text containing numbers for `required`, `normalized_estimate`, and `gap`, and specifies `method`.
- **R4 Narrative reconciliation is complete** (script): `event_driven` must be true or false. If true, `narrative_check` must include `narrative`; `max_value`, `market_cap_change`, and `residual` must be numeric; and `residual` must approximately equal `market_cap_change` minus `max_value`.
- **R5 Thesis is one sentence** (script): `thesis` is nonempty, at most 150 characters, and contains none of the vague expressions listed in D8; fewer than 15 characters triggers a warning because it usually states only direction, not mechanism.
- **R6 Mispricing and action are consistent** (script): if `mispricing.exists` is true, specify `why_exists` and `how_it_closes`; if false, specify `why_market_right`, and the action cannot be `buy` or `add`, because adding exposure without mispricing is simply betting on price. An exception is a purchase for asset allocation, rebalancing, or hedging that does not rely on mispricing for profit: explain in `decision.non_alpha_reason`, and the script downgrades the error to a warning.

### Decisions (D)
Decision items cannot be registered as gaps: missing data may change sizing but cannot justify withholding judgment.
- **D1 One primary action** (script): `decision.action` is one of the seven values listed in `dossier.md`; `sizing`, `execution`, and `horizon` are nonempty. Mentioning technical indicators or position cost in `execution` triggers a warning: they may determine how to place an order, not whether to act.
- **D2 At most three conditional branches** (script): every branch has an observable `trigger` and corresponding `action`; triggers cannot be technical indicators or position cost. More than three branches usually means judgment has not been made but deferred to future price action.
- **D3 Price anchors have real constraints** (script): each price in `price_conditions` must use one of these `anchor_type` values:

  | Value | Meaning |
  |---|---|
  | `valuation` | Price derived from a valuation model |
  | `issuance_price` | Private placement, rights issue, or other issue price |
  | `buyback` | Buyback price ceiling |
  | `incentive_price` | Equity incentive exercise price |
  | `block_trade` | Block trade execution price |
  | `pledge_line` | Share-pledge liquidation line |
  | `financing_cost` | Approximate cost of financed or leveraged positions |
  | `book_value` | Book value per share or liquidation value |
  | `deal_price` | Acquisition, tender offer, or privatization price |
  | `conversion_price` | Convertible bond conversion price |
  | `cost_curve` | Industry cash cost curve: below it, some capacity is forced to shut down |
  | `traded_price` | Price actually traded on a specific trading day; `basis` states the date and price type (daily low, average traded price, or gap boundary) |
  | `other_constraint` | Another real constraint; `basis` states who is forced or willing to trade at that price and why |
  | `event` | Triggered by an event rather than a price |

  Do not base `basis`, a scenario's `mechanism`, or a branch's `trigger` on technical indicators (moving averages, Bollinger Bands, chip distribution, support/resistance levels, MACD, etc.) or the user's position cost; the script flags these as errors. State only positive rationale in `basis`, not negative sentences such as "no moving average", because the `TA_TEXT` keyword check matches them. See step 8 of `playbook.md` for the reason. The script warns if there are no price conditions.
- **D4 Scenarios bracket the current price** (script): `scenarios.down.price` is less than `price.value`, which is less than `scenarios.up.price`; both scenarios specify `mechanism` and `condition`. A holding check may provide only the downside scenario, but must provide that scenario.
- **D5 Invalidation conditions are testable** (script): at least one `invalidation`, each with a unique `id`, `metric`, and `threshold`; `deadline` is a date; if supplied, `status` is one of `pending`, `triggered`, or `not_triggered`.
- **D6 At least one scoreable forecast** (script): at least one `forecasts` deadline is no earlier than `as_of` (the same day's close is acceptable for a short-term holding check); forecast IDs are unique; every forecast specifies `kind`; at least one unexpired forecast is not `price`; an unexpired forecast's `result` must be null or `superseded`; and when a forecast has `supersedes`, the replaced forecast must be in this dossier and marked `superseded`. A price forecast due within three days triggers a warning. An `expected` value without a number or a comparison word such as "above", "below", "up", "down", or "breaks above/below" triggers a warning, because it may be impossible to judge the outcome at expiry.
- **D7 Alternatives have been compared** (script): `alternatives` is a list of at least one item, such as "keep the current position", "switch to cash", or another instrument; write each as "alternative: why it is inferior to the primary action".
- **D8 No language that avoids judgment** (script): `decision`'s `sizing`, `execution`, and `horizon`, and branch `action` fields must not contain phrases such as "opportunities and risks coexist", "recommend watching", "continue watching", "continue monitoring", "cautiously optimistic", "remain on watch", "stay on the sidelines", "wait and see", "buy on dips", "depends on the situation", "according to your risk appetite", the paired cliché "short term, watch sentiment; long term, watch fundamentals", or "for reference only". The complete list is in the script's `HEDGES`. Rejected alternatives recorded in `alternatives` are exempt from this item.

### Gaps (G)
- **G1 Gaps state what was tried** (script): every `gaps` entry has nonempty `sources_tried` and `effect`; `waives` may contain only IDs permitted in "Gaps and not applicable" above. Every `not_applicable` entry specifies `reason` and `substitute`.

### Industry research (I)
- **I1 Value chain has numerical anchors** (script): `value_chain` has at least three segments, each with at least one company, at least one of revenue or gross margin, and a source.
- **I2 Bottleneck has a rationale and breaking conditions** (script): `bottleneck` has nonempty `segment`, `why`, and `breaks_if`.
- **I3 Candidate list is actionable** (script): `candidates` has three to five companies, each with `why` and `next_check`.
- **I4 Supply and demand are sized** (script): `supply_demand` specifies the segment, formula, input parameters, and a numerical result.

### Review and post-mortem (V)
- **V1 Prior version is referenced** (script): `prior`, `prior_sha256`, and `changes` are nonempty.
- **V2 Due items are updated** (script): forecasts with deadlines on or before `as_of` have non-null `result`; expired invalidation conditions no longer have `status` of `pending`. Copy old forecasts and invalidation conditions verbatim from the prior version; see `dossier.md`.
- **V3 Original forecast wording is unchanged** (script): find the old dossier referenced by `prior` under the research home; its hash must equal `prior_sha256`. Unexpired forecasts and invalidation conditions from the old dossier must appear in the new one, with `metric`, `expected` or `threshold`, and `deadline` identical character for character. If the old dossier cannot be found or is a v1 record, the script only warns; manually compare each item against the original.
- **V4 Decision is scored** (script): `score` contains all fields marked required in `dossier.md`.
- **V5 Independent judgment comes first** (script): `blind.mode` is `isolated`, `procedural`, or `none`; the first two require `blind.view`; `none` triggers a warning.

### Acceptance records (A)
- **A1 Manual checks and adversarial review are recorded** (script): `acceptance.manual` contains every M item applicable to the route, with `status` restricted to `pass` or `gap`; `acceptance.reviewer` is `subagent` or `self`. The script can confirm only that records exist, not that checks were actually performed; truthful recording is your responsibility.

## Manual standards
- **M1 Figures are verifiable** (manual): select the five figures in the dossier most consequential to the conclusion and check each against the original source for value, units, period, and measurement basis (single quarter or cumulative, consolidated or parent-only, inclusion or exclusion of non-recurring items).
- **M2 Thesis explains all anomalous facts** (manual): check each `anomalies` entry and confirm that `thesis` explains every one, not just the most convenient.
- **M3 Mechanism is fully traced** (manual): repeatedly ask why about the core thesis until it reaches specific payment relationships, constraints, or numbers rather than stopping at terms such as "sentiment", "theme", or "flows".
- **M4 Report matches dossier** (manual): every figure, action, and price in the report and reply matches the dossier; the report contains no argument absent from the dossier.
- **M5 All seven questions are answered** (manual): check each question in the `SKILL.md` Output contract for a clear answer in the report or reply.
- **M6 Counterfactual buy test** (manual; routes involving individual stocks only): for an existing holding, ask: if I held an equivalent amount in cash now, would I buy the same-sized position at the current price? The answer must align with the action; if not, explain the specific reason to keep holding.
- **M7 Independent adversarial review** (manual): complete the process below.

## Acceptance process
1. **Dossier check**. If Python 3 is available, run `python3 scripts/check_dossier.py <dossier.json>` (on Windows the command may be `python` or `py`; `scripts/` is in the skill directory, alongside the parent directory of this file). Fix every ERROR by returning to the corresponding step in `playbook.md` and doing additional research, not by rewriting wording to pass; exceptions are items waivable under "Gaps and not applicable". Address every WARN: fix it or explain in `acceptance.manual` why it is acceptable. If the script cannot run, check each item marked (script) manually against the conditions above and state "manually checked" in the acceptance table.
2. **Manual checks**. Complete each applicable M item and record the results in `acceptance.manual`.
3. **Independent adversarial review (M7)**. If a subagent is available, delegate to a reviewer. Provide the research question, user constraints, `sources` list, and price, but not your thesis or action, and give it the following brief:

   > You are an independent reviewer of this investment decision and did not participate in the prior research. Using only the question, constraints, and materials below, independently answer four questions: what most likely explains the current price; what action would you take and why; what is the strongest evidence or mechanism that could overturn "{primary action}"; and what missing information could change the conclusion? Cite a source for each judgment. Conduct research and review only; do not trade or modify any files.

   Fill `{primary action}` with the action from the primary research when issuing the brief. Compare the results item by item. If a reviewer finding would change direction, sizing, or execution, return to research for evidence and then revise the conclusion or explain why it remains unchanged; record disagreements that do not change the decision. Without a subagent, write the strongest argument for the action opposite to the primary action, then respond to each point. Record the review method in `acceptance.reviewer` as `subagent` or `self`.
4. **Deliver the acceptance table**. Append a table to the report or reply listing every item with a Gap result and the adversarial review conclusion; the final row states "All other N items passed". Keep full item-by-item records in the dossier's `acceptance` field. Each table result must be either Pass or Gap: record manual results in `acceptance.manual`, and record script-item gaps in `gaps[].waives` or `not_applicable`, as appropriate; do not deliver while any item remains failed—return to step 1 first. Record environment limitations (for example, no browser run, or manual checks instead of the script) in one line beneath the table.

Example acceptance table (fictional):

| Item | Result | Note |
|---|---|---|
| F4 Primary source | Gap | Third-quarter report notes PDF could not be downloaded despite trying the exchange and company websites; used a quote website summary for segment gross margin, reduced confidence, and halved the position-size cap |
| M7 Adversarial review | Pass | Subagent review. The reviewer thought repricing could be delayed by one quarter; forecast deadline extended, action unchanged |
| All other 25 items | Pass | Item-by-item records are in the dossier |

Note: The check script was run; no browser was run, so the HTML received static checks only.
