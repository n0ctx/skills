# Research dossier and tracking archive

A research dossier is a JSON document with three purposes: a working record during research, the object checked during acceptance, and a baseline for resuming research later. Each dossier is self-contained: it carries the instrument's facts, hypotheses, unexpired forecasts, and invalidation conditions up to that time, so reading the latest one gives the current state without a separate state file. `scripts/check_dossier.py` checks it against `acceptance.md`, so field names and types must match this document. Use null for missing values; do not invent them. See `examples/dossier.json` for a complete fictional example.

## Fields
Fields marked * are required for every route; other fields depend on the route. See `acceptance.md` for route-specific requirements.

| Field | Type and content |
|---|---|
| `schema_version`* | Fixed at 3. Older version 2 and v1 records are read only as history, not newly written |
| `route`* | One of `holding_check`, `company`, `industry`, `review` |
| `base_route` | Review only: the route of the research being reviewed (`holding_check`, `company`, `industry`); selects the acceptance checks |
| `as_of`* | Information cutoff, ISO 8601 with time zone |
| `instrument`* | `{name, code, market, currency}`. `code` is the ticker itself without a market prefix (e.g. `600000`, `AAPL`); `market` is a short code (e.g. `CN`, `HK`, `US`). For industry research, `code` is a short English industry name (lowercase, hyphenated, e.g. `humanoid-robot`) and `market` is `IND` |
| `question`* | `{literal, real_decision}`: the user's own words and the actual decision to be made |
| `user_context` | `{position_pct, cost, horizon, constraints[], assumed[]}`; use null for unknowns and put reference assumptions in `assumed`. This is the user's private position information; keep it only in the dossier, not in lessons, data-source notes, or any external content |
| `facts` | Slowly changing fact model, carried forward verbatim and then updated when resuming research: business and segment structure, pricing or contract mechanisms, ownership and look-through holdings, key metric time series `series:[{metric, period, value, source}]`. Include only facts that affect the conclusion and will be useful next time, because every resumption reads it; the script warns above about 12000 characters. Not required for industry research |
| `price` | `{value, time, source}`; `source` is an id in `sources` |
| `sources`* | `[{id, title, kind, date, locator}]`. `title`, `date`, and `locator` are required. `kind` is one of `primary` (original company or regulator disclosure), `data_vendor` (quotes or data service), `secondary` (research reports, reprints), `media` (news), `user` (user-provided figures or files); `locator` is a link or filename plus page number or section |
| `profit_bridge` | `{period, metric, from, to, items:[{driver, amount, source}], unexplained}`; `from`, `to`, `amount`, and `unexplained` use the same unit. Choose the `metric` that best reflects the business, not necessarily net profit (see step 3 of `playbook.md`) |
| `anomalies` | `[{fact, source, explanation, resolved}]`; `resolved` true means the core thesis can explain it |
| `hypotheses` | `[{id, claim, predicts, evidence_for[], evidence_against[], status}]`; `id` such as `H1` remains stable across versions; retain refuted hypotheses marked `refuted` rather than deleting them; `status` is `supported`, `refuted`, or `open`; evidence is a source id or short description |
| `event_driven` | Required for routes involving individual stocks, Boolean: whether the price move or valuation being studied is driven by a theme or event |
| `implied_expectations` | `{method, market_cap, required, normalized_estimate, gap}`: the metric required by the current price compared with your normalized estimate |
| `narrative_check` | Required when `event_driven` is true: `{narrative, max_value, market_cap_change, residual}` |
| `thesis`* | One-sentence core thesis |
| `mispricing` | `{exists, why_exists, how_it_closes, why_market_right}`; fill `why_market_right` when `exists` is false |
| `scenarios` | `{up:{price, mechanism, condition}, down:{...}}` |
| `decision` | `{action, sizing, execution, horizon, price_conditions:[{price, anchor_type, basis}], branches:[{trigger, action}], alternatives[], non_alpha_reason}`. Write each `alternatives` item as "alternative: why it is inferior to the primary action". Fill `non_alpha_reason` only when recommending a buy or add without mispricing, e.g. asset allocation, rebalancing, or hedging |
| `invalidation` | `[{id, metric, threshold, deadline, status}]`; `id` such as `X1` remains stable across versions; `status` is `pending`, `triggered`, or `not_triggered`; use `pending` for new research |
| `forecasts` | `[{id, kind, metric, expected, deadline, result, note, supersedes}]`; `kind` is `operating` (operating figures), `event` (announcement or event), or `price` (price level). At least one unexpired forecast must not be `price`, because price forecasts are often indeterminate at expiry and cannot test the thesis; `result` is null before expiry, then `hit`, `miss`, or `unclear` at post-mortem. If an original forecast cannot be tested as written, do not change its wording: mark its `result` as `superseded`, explain why in `note`, and create a new forecast with a new ID and the replaced ID in `supersedes` |
| `gaps` | `[{item, sources_tried[], effect, waives[]}]`: key unavailable material, sources tried, and effects on the conclusion and sizing; `waives` lists IDs of acceptance items it prevents from passing; see `acceptance.md` |
| `not_applicable` | `[{item, reason, substitute}]`: when an acceptance item's method is unsuitable for this type of company (e.g. a pre-revenue biotech has no normalized profit), state why and the substitute method |
| `flow_hypotheses` | Optional capital-flow behavior hypotheses: `[{participant, behavior, behavior_confidence, identity_confidence, data_tier, evidence[], alternatives, impact, check:{metric, deadline, condition, result}}]`; see `shadow-flow.md` for tier meanings |
| `value_chain` | Industry research: `[{segment, players[], revenue, gross_margin, capital_intensity, source}]` |
| `bottleneck` | Industry research: `{segment, why, breaks_if}` |
| `candidates` | Industry research: `[{name, code, why, next_check}]` |
| `supply_demand` | Industry research: `{segment, formula, inputs:[{name, value, source_or_assumption}], result, source}`, the scale of supply and demand in the key segment |
| `confidence`* | Confidence level and supporting basis |
| `acceptance`* | Acceptance results: `{checker_run, manual:[{id, status, note}], reviewer}`. `manual` records each applicable manual check, with `status` of `pass` or `gap`; `reviewer` is `subagent` or `self`. See `acceptance.md` |
| `prior` | Path of the previous dossier relative to the research home, e.g. `CN-600000/dossier-20260105T070000Z.json`; an array when merging branches; null for initial research. Paths are relative because the home's absolute location differs between machines |
| `prior_sha256` | SHA-256 of the prior dossier file (one-to-one with `prior` if an array), filled by `er.py new`; the validator uses it to confirm the old file was not changed and `prior` points to the right file |
| `changes` | Changes from the previous version in a review |
| `blind` | Review only: `{mode, view}`. `mode` is `isolated` (a subagent receives only facts for independent judgment), `procedural` (you write your judgment before reading the old thesis), or `none`; `view` is the judgment formed before reading the old thesis. See route 4 of `playbook.md` |
| `score` | Review only: score for the previous decision; fields in "Scoring" below |

`decision.action` is one of `buy` (initiate a position), `add` (increase a position), `hold` (keep the current position), `trim` (reduce part of the position), `sell` (exit the position), `wait` (wait for a price or event condition), or `avoid` (do not take a position). See D3 in `acceptance.md` for allowed and prohibited `anchor_type` values.

## Storage and versions
All research lives in one fixed research home, independent of the current working directory: many agent environments change working directories every session, so searching by working directory would miss previous research. Determine the home in this order, using the first match: a path supplied by the user in conversation; environment variable `EQUITY_RESEARCH_HOME`; pointer file `~/.equity-research.json` (content `{"home": "<path>"}`; macOS GUI apps cannot read environment variables set in the shell, so this file is needed); default `~/EquityResearch`. On Windows, `~` is the user directory. The home contains the user's position information and must be private.

```
<research-home>/
  CN-600000/
    dossier-20260105T070000Z.json     One per research session; immutable after writing
    dossier-20260105T070000Z.html     Matching report
    attachments/20260105T070000Z/     Original materials downloaded for this research (optional)
  _lessons/                           Cross-instrument methodological lessons, one file per event
  _sources/                           Data-source notes, one file per note
```

Each instrument has a subdirectory named `<market>-<code>`, matching `instrument`, e.g. `CN-600000`, `US-AAPL`, `IND-humanoid-robot`. Dossier filenames use UTC timestamps in `YYYYMMDDTHHMMSSZ` format, so filename order is chronological. All writes create new files and leave old files unchanged: post-mortems must see the original text, and new files do not overwrite one another when multiple machines sync the same home.

When Python is available, use `scripts/er.py` to operate on the home rather than constructing paths manually:

| Command | Purpose |
|---|---|
| `er.py where` | Where the home is, how it was determined, and whether it is writable |
| `er.py find <market> <code>` | Summary of the instrument's latest dossier: thesis, action, unexpired forecasts, and whether branches exist; `--blind` outputs only facts and sources |
| `er.py new <market> <code> --out <draft>` | Generate the next draft, carrying forward `facts`, `hypotheses`, unexpired `forecasts` and `invalidation`, and filling `prior` and `prior_sha256` |
| `er.py save <draft> [--report <report>]` | Validate first, then save to the home if successful; the script determines the name and never overwrites |
| `er.py due [--within <days>]` | Due or soon-to-be-due, unscored forecasts and invalidation conditions across all instruments |
| `er.py adopt <path>...` | Copy research left elsewhere (an old `research/` directory or files in session directories) into the home, leaving originals untouched |
| `er.py scorecard` | Aggregate `score` from all review dossiers |
| `er.py lesson add/list`, `er.py note add/list` | Record and read lessons and data-source notes |

Drafts may be written in the workspace or a temporary directory; only `save` writes to the home. If `save` reports that the home is not writable (some sandboxes prohibit writing outside the workspace), use `--home` to save under the workspace's `research/`, and explicitly tell the user: this research has not entered the shared home and must be brought back by running `er.py adopt <that research directory>` in an environment that can write to the home. Do not silently change location.

Before starting any research, run `er.py find`. If the user supplies another path or pastes a dossier, use the user's material. `find` lists dossiers for the same instrument under the current workspace's `research/` in `outside_home`; these indicate research has not entered the home, so `adopt` it first. If `find` reports a fork (two sessions each produced a version from the same prior dossier), the next version must read both; `new` puts both in `prior`.

If Python cannot run, operate manually under the rules above: find the most recent filename in the instrument directory under the home that is not referenced by another dossier's `prior`; manually carry forward facts, hypotheses, and unexpired forecasts and invalidation conditions into the new dossier without changing a character; set `prior_sha256` to null and disclose this in the acceptance table.

If files cannot be written, provide the complete dossier in a JSON code block at the end of the reply and remind the user to save it; next time ask the user to paste it back as the baseline.

## Scoring
Each review dossier records one score for the previous decision in `score`; `er.py scorecard` aggregates these into a scorecard. Recording scores in review dossiers rather than a shared file prevents duplicate scoring of the same decision and avoids multi-machine sync conflicts. Fields follow (`dossier` is the old dossier being scored). `decided_at`, `action`, `price_then`, `price_now`, `benchmark`, `benchmark_change`, `forecasts_hit`, `forecasts_total`, and `verdict` are required by V4; `dossier`, `code`, `market`, and `scored_at` are also recorded in the example so the scorecard is self-describing:

```json
{"dossier":"CN-600000/dossier-20260105T070000Z.json","code":"600000","market":"CN","decided_at":"2026-01-05T07:00:00Z","action":"trim","price_then":10.0,"scored_at":"2026-04-05T07:00:00Z","price_now":8.8,"benchmark":"CSI 300","benchmark_change":-0.02,"forecasts_hit":2,"forecasts_total":3,"verdict":"Correct decision: selling part avoided a 12% decline while the benchmark fell 2%"}
```

Every review must include `score`, regardless of how many forecasts in the old dossier have expired. `verdict` must compare the results of following the recommendation with doing nothing and explain whether the outcome reflected sound reasoning or luck. The scorecard lets the user, once enough cases accumulate, judge which kinds of questions this research can be trusted on; misses must also be recorded, not cherry-picked. `forecasts_hit` and `verdict` are distinct: a decision may be right even if every forecast misses, and vice versa; record both truthfully.

## Lessons and data-source notes
If an error or omission found in a review is attributable to methodology rather than just the specifics of one stock, record a lesson: `er.py lesson add --scope method --text "<lesson>" --evidence <relative dossier path>`. If another review encounters the same problem, add a case with `--type support --id <id>`; use `--type counter` for a counterexample. Lesson status is calculated by the script, not written manually: `active` only with three independent cases (different instruments, or different months for the same instrument) and no counterexamples; `contested` if there is a counterexample; otherwise `candidate`. At the start of each research session, run `er.py lesson list` and treat `active` lessons as a checklist; `candidate` entries are only prompts, with too few cases to establish a pattern.

When you find a hard-to-locate data source or discover anti-scraping measures or measurement-basis traps in a source, record it with `er.py note add --market CN --source <source> --text "<how to obtain it and what to watch for>"`; read notes at the start of research with `er.py note list --market <market>`. Entries not verified for more than 180 days are marked `stale`; verify them before use.
