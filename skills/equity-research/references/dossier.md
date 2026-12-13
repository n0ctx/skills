# 研究底稿与跟踪档案

研究底稿是一份 JSON，承担三个用途：调研时作为填写对象，验收时作为检查对象，以后作为复查的基线。`scripts/check_dossier.py` 按 `acceptance.md` 的规则检查它，所以字段名和类型要和本文一致。缺失值写 null，不编造。完整的虚构样例见 `examples/dossier.json`。

## 字段
带 * 的字段是所有路线都必须有的；其余字段按路线需要，哪条路线需要哪些字段见 `acceptance.md`。

| 字段 | 类型与内容 |
|---|---|
| `schema_version`* | 固定为 2 |
| `route`* | `holding_check`、`company`、`industry`、`review` 之一 |
| `base_route` | 仅复查：被复查的那份研究的路线（`holding_check`、`company`、`industry`），验收按它选检查项 |
| `as_of`* | 信息截止时间，ISO 8601，带时区 |
| `instrument`* | `{name, code, market, currency}`。`code` 是交易代码本身，不带市场前缀（如 `600000`、`AAPL`）；`market` 用简短代号（如 `CN`、`HK`、`US`）。行业研究时 `code` 写行业的英文短名（小写，用连字符，如 `humanoid-robot`），`market` 写 `IND` |
| `question`* | `{literal, real_decision}`：用户的原话和真正要做的决定 |
| `user_context` | `{position_pct, cost, horizon, constraints[], assumed[]}`；未知数写 null，参考假设写进 `assumed` |
| `price` | `{value, time, source}`；`source` 是 `sources` 里的 id |
| `sources`* | `[{id, title, kind, date, locator}]`。`title`、`date`、`locator` 必填。`kind` 取 `primary`（公司或监管原始披露）、`data_vendor`（行情或数据服务）、`secondary`（研报、转载）、`media`（新闻）、`user`（用户提供的数字或文件）之一；`locator` 写链接、文件名加页码或章节 |
| `profit_bridge` | `{period, metric, from, to, items:[{driver, amount, source}], unexplained}`；`from`、`to`、`amount`、`unexplained` 使用同一单位。`metric` 选最能反映这门生意的那个，不一定是净利润（见 `playbook.md` 第 3 步） |
| `anomalies` | `[{fact, source, explanation, resolved}]`；`resolved` 为 true 表示核心论点已能解释它 |
| `hypotheses` | `[{claim, predicts, evidence_for[], evidence_against[], status}]`；`status` 取 `supported`、`refuted`、`open`；证据写 source id 或简短描述 |
| `event_driven` | 涉及具体股票的路线必填，布尔值：这次的价格变化或研究对象的估值是否由题材或事件驱动 |
| `implied_expectations` | `{method, market_cap, required, normalized_estimate, gap}`：现价要求的指标值，与你估计的正常化值对比 |
| `narrative_check` | `event_driven` 为 true 时必填：`{narrative, max_value, market_cap_change, residual}` |
| `thesis`* | 一句话核心论点 |
| `mispricing` | `{exists, why_exists, how_it_closes, why_market_right}`；`exists` 为 false 时填 `why_market_right` |
| `scenarios` | `{up:{price, mechanism, condition}, down:{...}}` |
| `decision` | `{action, sizing, execution, horizon, price_conditions:[{price, anchor_type, basis}], branches:[{trigger, action}], alternatives[], non_alpha_reason}`。`alternatives` 每项写成“方案：为什么不如主要行动”。`non_alpha_reason` 只在没有错误定价却建议买入或增持时填写，例如资产配置、再平衡、对冲 |
| `invalidation` | `[{metric, threshold, deadline, status}]`；`status` 取 `pending`、`triggered`、`not_triggered`，新研究写 `pending` |
| `forecasts` | `[{id, metric, expected, deadline, result, note}]`；`result` 未到期为 null，复盘时填 `hit`、`miss` 或 `unclear` |
| `gaps` | `[{item, sources_tried[], effect, waives[]}]`：拿不到的关键资料、试过哪些来源、对结论和仓位有什么影响；`waives` 写它导致无法通过的验收项编号，规则见 `acceptance.md` |
| `not_applicable` | `[{item, reason, substitute}]`：某个验收项的方法不适合这类公司时（例如尚无收入的生物科技公司没有正常化利润），写明原因和改用的方法 |
| `flow_hypotheses` | 可选，资金行为假设：`[{participant, behavior, behavior_confidence, identity_confidence, data_tier, evidence[], alternatives, impact, check:{metric, deadline, condition, result}}]`，等级含义见 `shadow-flow.md` |
| `value_chain` | 行业研究：`[{segment, players[], revenue, gross_margin, capital_intensity, source}]` |
| `bottleneck` | 行业研究：`{segment, why, breaks_if}` |
| `candidates` | 行业研究：`[{name, code, why, next_check}]` |
| `supply_demand` | 行业研究：`{segment, formula, inputs:[{name, value, source_or_assumption}], result, source}`，关键环节的供需数量级 |
| `confidence`* | 置信程度，写明依据 |
| `acceptance`* | 验收结果：`{checker_run, manual:[{id, status, note}], reviewer}`。`manual` 逐项记录适用的人工检查，`status` 取 `pass` 或 `gap`；`reviewer` 取 `subagent` 或 `self`。见 `acceptance.md` |
| `prior` | 上一版底稿的路径或时间戳；首次研究写 null |
| `changes` | 复查时相对上一版的变化 |

`decision.action` 取以下之一：`buy`（买入）、`add`（增持）、`hold`（持有）、`trim`（减持）、`sell`（卖出）、`wait`（等待价格或事件条件）、`avoid`（回避）。`anchor_type` 的可选值和不允许的值见 `acceptance.md` 的 D3 项。

## 存放与版本
能写文件时，用用户指定的目录。用户没有指定时，用当前工作目录下的 `research/`；如果当前目录是一个软件项目的代码仓库，先问用户存到哪里，因为研究文件不该混进别人的代码。第一次存档时告诉用户存放位置，以后每次研究都用同一个位置。

每个标的一个子目录，命名为 `<market>-<code>`，例如 `research/CN-600000/`、`research/US-AAPL/`、`research/IND-humanoid-robot/`。每次研究写一份新文件 `dossier-<时间戳>.json`，时间戳用 UTC，格式为 `YYYYMMDDTHHMMSSZ`（例如 `dossier-20260115T070000Z.json`），这样按文件名排序就是按时间排序，而且在各操作系统上都是合法文件名。报告与底稿同名，扩展名为 `.html` 或 `.md`。不覆盖旧文件，因为复盘必须看到当时写下的预测原文。

开始任何研究前，先在上述位置查找这个标的的最新底稿；用户提供了别的路径或粘贴了底稿时，以用户提供的为准。遇到本 skill 旧版本留下的 `research/<市场-代码>/<时间戳>/record.json` 时，把它当作上一版：读出其中的论点、行动、预测和证伪条件，作为复查的基线，新底稿的 `prior` 写它的路径。

复查写新底稿时，把旧底稿的 `forecasts` 和 `invalidation` 原样复制进来，只填写 `result` 和 `status`，不改动原来的预测内容；新的预测追加在后面，用新的 id。

不能写文件时，在回复末尾以 JSON 代码块给出完整底稿，并提醒用户保存；下次请用户把它粘贴回来，作为复查的基线。

## 计分表
复盘时向 `research/scorecard.jsonl` 追加一行，每行对应一次被评估的决策：

```json
{"dossier":"research/CN-600000/dossier-20260105T070000Z.json","code":"600000","market":"CN","decided_at":"2026-01-05T07:00:00Z","action":"trim","price_then":10.0,"scored_at":"2026-04-05T07:00:00Z","price_now":8.8,"benchmark":"沪深300","benchmark_change":-0.02,"forecasts_hit":2,"forecasts_total":3,"verdict":"决策正确：卖出部分避开了 12% 的跌幅，同期基准跌 2%"}
```

每份被复盘的底稿写一行，不论其中有几条预测到期。`verdict` 要比较“照建议做”和“什么都不做”的结果，并说明这是推理正确还是运气。计分表的作用是让用户积累到足够样本后，判断这套研究在哪类问题上值得信任；所以未命中的条目同样要记，不能挑着记。不能写文件时，把这一行附在复盘回复的末尾。
