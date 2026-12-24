# Research playbook

This playbook specifies the research steps for each route, where to look, what to find, and which dossier fields to fill. The materials in the tables primarily concern A-shares, with US and Hong Kong equivalents; for other markets, find equivalent local regulatory and exchange disclosures. See `dossier.md` for field definitions and `acceptance.md` for what makes each field acceptable. The order of steps is mandatory: later steps depend on earlier outputs. For example, without a profit bridge you cannot identify genuinely anomalous facts, and without anomalous facts there are no hypotheses worth testing. Within each step, decide how to search and which documents to read first based on available material.

## Common steps (all routes involving individual stocks)

### Step 1 Frame the question → `question`, `user_context`, `route`
Write down the user's literal question and the real decision. The real decision is usually whether this position is still worth holding or buying at the current price, and how much to hold. Record position size, cost, horizon, and constraints; put missing user inputs into `user_context.assumed` as reference assumptions. Cost affects the decision only through real constraints such as taxes and fees; it is not a price anchor.

### Step 2 Price and time → `price`
Obtain the latest traded price and time. Prefer exchange or broker quotes, then financial website quote pages; record the source and time. If a real-time quote is unavailable, use the latest close and label it "closing price, not real-time". Without internet access, ask the user for the price and time and record the source as user-provided. Also obtain total shares outstanding, market capitalization, and net cash or net debt for subsequent valuations.

### Step 3 Fact base → `sources`, `profit_bridge`
Open the original latest periodic report (annual, semiannual, and quarterly reports for A-shares; 10-K and 10-Q for US stocks; annual and interim reports for Hong Kong stocks), and the complete list of announcements from the past 90 days (also review 8-Ks and proxy statements for US stocks). Find the following in the reports:

| What to find | Where it usually appears |
|---|---|
| Revenue, gross profit, expenses, operating profit, net profit attributable to shareholders, net profit attributable to shareholders excluding non-recurring items (see the non-GAAP reconciliation for US stocks), operating cash flow | Key financial data tables, income statement, cash flow statement |
| Revenue and gross profit by product, geography, and segment | Management discussion and analysis (MD&A, Item 7 for US stocks), segment reporting notes |
| Non-recurring items: fair-value changes, asset disposals, government grants, investment income | Non-recurring items schedule, investment income and fair-value change notes |
| Changes in consolidation: acquisitions, disposals, ownership consolidated | Notes on changes in consolidation scope, major asset restructuring announcements |
| Leading indicators: contract liabilities, customer advances, inventory, construction in progress, orders or backlog | Balance sheet notes, management discussion |
| Customer and supplier concentration, related-party transactions | Top five customers and suppliers, related-party transaction notes |
| Share capital and dilution: convertible bonds, equity incentives, private placements, additional share issues (including ATM offerings in the US) | Share capital changes, convertible bond and incentive announcements |

Build a profit bridge from these figures. First choose a metric: for most companies, recurring net profit attributable to parent or operating profit; for banks, pre-provision profit, with drivers split into interest-earning asset size, net interest margin, fees, and provisions; for insurers, value of new business or operating profit; for loss-making companies, operating loss or operating cash flow; for pre-revenue companies (such as development-stage biotech), cash burn and months of cash runway. For the last category, use pipeline or liquidation value in step 6 and explain this in `not_applicable`. Then decompose the latest period's change in the metric against the prior-year period (or previous period) into volume, price, cost, expenses, one-offs, consolidation changes, and other drivers. Give an amount and source for each; the items should sum to the total change. Put any unreconciled amount in `unexplained`; if it exceeds 20% of the total change, a driver is still missing, so continue reading the notes. Use original company disclosures as the authority for financial figures; financial summaries on quote websites are only for cross-checking.

### Step 4 Anomalous facts → `anomalies`
List and examine facts that conflict with a "normal" situation. Common anomalies include revenue and profit moving in opposite directions or by vastly different amounts; divergence between profit and operating cash flow; a price decline after good news, or a sharp rise without an announcement; an obvious mismatch between valuation and earnings; and changes in a segment or customer far larger than the overall change. Put the one or two most consequential for the decision first, and explain each mechanism using the figures from step 3.

### Step 5 Competing explanations and discriminating evidence → `hypotheses`
For the leading anomalous facts or the current price move, write at least two competing explanations. For each, state what else should be observable if it is true, then seek the evidence that best distinguishes them. Common sources include:

| Proposition to test | Where to look |
|---|---|
| Orders or demand are genuinely growing | Company-announced contracts, customer financial reports and capital expenditure guidance, government tender platforms, industry association monthly data |
| Product prices are rising or costs falling | Industry price indices, upstream company reports, commodity prices, company price-adjustment announcements |
| Capacity is expanding or contracting | Environmental impact assessment notices (environmental or construction permits in other markets), construction-in-progress notes, progress on projects funded by offerings, peer expansion announcements |
| A theme or partnership is genuine | Company clarification or unusual-movement announcements, exchange inquiry letters and responses (SEC comment letters in the US), partner announcements |
| Shareholders or capital are buying or selling | Shareholding change and buyback announcements, block trades, margin financing and securities lending balances, shareholder lists in periodic reports; Form 4, 13F, and short interest in the US; disclosure of interests in Hong Kong (see `shadow-flow.md` for market data) |
| Management's stated position | Earnings presentation minutes, investor relations activity records, earnings call transcripts |

One piece of evidence republished by several media outlets still counts as one. Ultimately label each explanation supported, refuted, or open, and give the basis.

### Step 6 What the current price implies → `implied_expectations`, `narrative_check`
Use reverse valuation to translate the current price into numbers the market must believe: market capitalization ÷ reasonable P/E = required normalized profit (or use price/sales, EV/EBITDA, or price/book, whichever fits the business). Compare that with the normalized profit calculated in step 3 to determine the gap. If profit is distorted by fair-value changes, impairments, or consolidation, normalize it before comparing.

If this price move is driven by a theme or event, perform a narrative reconciliation: what is the maximum value the business or stake could bring shareholders, and how does that compare with the change in market capitalization? See section 10 of `reasoning-models.md` for the method.

### Step 7 Thesis and mispricing → `thesis`, `mispricing`
Write the core thesis in one sentence; it must explain all anomalous facts from step 4. Explain where the market is wrong, why, and through what event and on what timeline the error will close. If no mispricing is found, set `mispricing.exists` to false and explain why the market is right and which variables you checked.

### Step 8 Scenarios and price anchors → `scenarios`, `decision.price_conditions`
Write upside and downside scenarios, each with a price, underlying mechanism, and observable conditions. Every price used in an action must be a price at which someone faces a real constraint: a price derived from a valuation model, private placement or issue price, buyback price ceiling, equity incentive exercise price, block trade price, share-pledge liquidation line, book value per share or liquidation value, or a price actually traded on a specific trading day (that day's low, average traded price, or gap boundary). Moving averages, Bollinger Bands, chip distribution, and the user's position cost cannot be price anchors, because nobody is forced or willing to trade at those prices on that basis. See D3 in `acceptance.md` for the complete list of anchor types.

### Step 9 Decision → `decision`, `invalidation`, `forecasts`
Choose exactly one primary action using `decision-framework.md`, specifying position size or adjustment, execution, and primary horizon, and compare it with doing nothing and at least one alternative (cash or another instrument). Add at most three conditional branches, each with an observable trigger; more often indicates that judgment has not yet been made. Write each invalidation condition as a metric, threshold, and deadline. Write at least one forecast with a deadline for future post-mortem scoring. Forecast deadlines must suit the primary horizon, and at least one forecast must monitor operating figures or an announcement event: forecasts tracking only a price over one or two days are often impossible to score when conditions do not trigger, and cannot test the thesis.

## Route 1: Holding check
Use when a holding rises or falls sharply or issues an announcement and the user needs to decide what to do.

First find the stock's old dossier. If one exists, use it as the baseline and handle the event through the review route; perform the steps below only to fill gaps in the old dossier.

Without an old dossier, complete all common steps, but they may be narrower: in step 3 read only the latest report and announcements from the past 90 days; in step 5 focus only on this price move; in step 6 a theme-driven move requires narrative reconciliation. The route must answer one core question: has the event changed the profit bridge or the expectations implied by the current price? If neither has changed, the price move is only flows and sentiment; action follows position risk, not the move itself.

Reply format, in order:
1. One-sentence action: what to do, how much, at what price conditions, and over what primary horizon.
2. Three to five sentences forming an argument from anomalous fact to mechanism to what the market is pricing, ending with why to take the action; also state potential gain and loss (upside and downside prices and corresponding percentages).
3. At most three conditional branches and the invalidation conditions.
4. One sentence stating where the judgment is most likely wrong and the confidence level.

Keep the main text to roughly 400 words or less, covering the seven questions in the Output contract. Follow it with the acceptance table; if files cannot be written, also append a JSON code block containing the complete dossier. Neither counts toward the length limit. Generate HTML separately only when the user requests it or the argument requires charts.

## Route 2: Company research
Complete all common steps in full. In step 3 read the complete annual report and latest two periodic reports, covering all segments; in step 5 seek discriminating evidence for every key assumption in the core thesis, not just one issue; in step 6 perform at least one reverse valuation and sensitivity-test the two parameters most consequential to the conclusion. Also find two or three comparable companies and compare them on a consistent basis. Deliver an HTML report as specified in `report-design.md`.

## Route 3: Industry research
The goal is to find the segments with the greatest profit concentration and most likely mispricing, then narrow the field to a few companies worth researching in depth.

Before starting, complete common step 1 and register all materials used in `sources`.

1. Map the value chain → `value_chain`. Starting with what end customers pay, list each segment's offering, major listed companies, revenue scale, gross margin, and capital intensity (capital expenditure as a proportion of revenue). Use segment reports from representative companies and industry association materials; anchor each segment with segment data from at least one listed company.
2. Find profit pools and bottlenecks → `bottleneck`. Compare aggregate gross profit and return on capital across segments; identify where scarce resources or bargaining power lie, why that segment retains profit, and what could break the position: expansion cycles, technological substitution, or customers bringing production in-house.
3. Size supply and demand → `supply_demand`. Select the single most important segment and calculate the supply-demand shortfall or surplus over the next two or three years using "number of customers × usage × price" or "capacity × utilization × unit profit"; cite a source or assumption for each parameter.
4. Candidate list → `candidates`. Select three to five companies from the bottleneck and beneficiary segments; explain why each was selected, roughly what its current price implies, and what to verify next.
5. Thesis and monitoring → `thesis`, `invalidation`, `forecasts`, `confidence`. State the industry thesis in one sentence: which segment will capture profit, why, and whether the market already recognizes it. Invalidation conditions and forecasts monitor industry-level metrics such as prices, capacity additions, and penetration, with deadlines.
6. Close. Industry research itself does not recommend buying or selling specific stocks, so the dossier has no `decision`; when the user wants a decision on a company, conduct separate company research and create a new dossier.

Deliverable: if files can be written, generate an HTML report organized as value chain → profit pools and bottlenecks → supply and demand → candidates; otherwise, write a Markdown report with the same structure in the reply. Append an acceptance table.

## Route 4: Review and post-mortem
The greatest risk when resuming research is anchoring: once you have read the old thesis, it is easy to defend it rather than reassess it. Form an independent judgment first, then compare it with the old conclusion.

1. Prepare. Run `er.py new <market> <code> --out <draft>` to generate a draft that carries forward facts, hypotheses, unexpired forecasts, and invalidation conditions, and fills in `prior`. Set `route` to `review` and `base_route` to the route of the research being reviewed. If scripts cannot run, carry these forward manually per `dossier.md`.
2. Update facts. Obtain the current price, read all announcements and new periodic reports since the old dossier's `as_of`, and update `facts` and sources. Redo only the parts that have changed.
3. Independent judgment → `blind`. Before reading the old thesis, action, and forecasts, write your judgment using only the updated facts. If a subagent is available, give it the output of `er.py find <market> <code> --blind` and the new material, and have it independently give its judgment and reasons; record `mode` as `isolated`. The subagent cannot see the old conclusion, which is genuine isolation. Without a subagent, write your own judgment before reading on and set `mode` to `procedural`. If the prior action was to hold unchanged and no new periodic report or major announcement has appeared in the meantime, this step may be skipped; set `mode` to `none`.
4. Compare and score. Open the old thesis and forecasts. Check each invalidation condition and change `status` to triggered or not triggered; score each due forecast as hit, miss, or unclear and record the basis in `note`. Score reasoning using only information available at the time, not hindsight; also distinguish luck from skill. Do not change a single character of the original forecasts and invalidation conditions: the script compares them verbatim with the old file. If an original forecast cannot be tested as written, create a separate one under the `supersedes` rule in `dossier.md`.
5. Decide again. Compare the independent judgment and old thesis side by side; disagreements are the points most in need of explanation in this review. Explain what actually changed and whether the original thesis was confirmed, refuted, or unchanged; then decide anew at the current price rather than defending the old view.
6. Archive. Describe changes in `changes`, score the prior decision in `score`, append at least one new forecast, and archive using `er.py save`. Record methodological problems exposed by the review as lessons per `dossier.md`.

Delivery format: open with one sentence stating the new action and how it changed from last time; then use a table for the outcomes of old forecasts and invalidation conditions; explain whether the thesis is confirmed, refuted, or unchanged and why; finish with the decision score and acceptance table. If the research reviewed was originally company or industry research and the conclusion changed, update the HTML report as well.

## When to stop researching
Stop when all three conditions are met: all mandatory checklist items have passed or been recorded as gaps with sources tried; the strongest opposing case has been tested; and further information is unlikely to materially change direction, sizing, or execution. Research depth is not report length.
