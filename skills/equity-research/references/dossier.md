# 研究底稿与跟踪档案

研究底稿是一份 JSON，承担三个用途：调研时作为填写对象，验收时作为检查对象，以后作为续跑的基线。每份底稿都是自包含的：它带着这个标的到当时为止的事实、假设、未到期的预测和证伪条件，所以读最新一份就得到当前状态，不需要另外的状态文件。`scripts/check_dossier.py` 按 `acceptance.md` 的规则检查它，所以字段名和类型要和本文一致。缺失值写 null，不编造。完整的虚构样例见 `examples/dossier.json`。

## 字段
带 * 的字段是所有路线都必须有的；其余字段按路线需要，哪条路线需要哪些字段见 `acceptance.md`。

| 字段 | 类型与内容 |
|---|---|
| `schema_version`* | 固定为 3。旧版本的 2 和 v1 记录只作为历史读取，不再新写 |
| `route`* | `holding_check`、`company`、`industry`、`review` 之一 |
| `base_route` | 仅复查：被复查的那份研究的路线（`holding_check`、`company`、`industry`），验收按它选检查项 |
| `as_of`* | 信息截止时间，ISO 8601，带时区 |
| `instrument`* | `{name, code, market, currency}`。`code` 是交易代码本身，不带市场前缀（如 `600000`、`AAPL`）；`market` 用简短代号（如 `CN`、`HK`、`US`）。行业研究时 `code` 写行业的英文短名（小写，用连字符，如 `humanoid-robot`），`market` 写 `IND` |
| `question`* | `{literal, real_decision}`：用户的原话和真正要做的决定 |
| `user_context` | `{position_pct, cost, horizon, constraints[], assumed[]}`；未知数写 null，参考假设写进 `assumed`。这是用户的私人持仓信息，只留在底稿里，不写进教训、取数经验或任何对外内容 |
| `facts` | 缓慢变化的事实模型，续跑时原样带入再更新：业务和分部结构、定价或合同机制、股权与持股穿透、关键指标时间序列 `series:[{metric, period, value, source}]`。只放下次研究还会用到、并影响结论的事实，因为每次续跑都要读它；超过约 12000 字符时脚本会警告。行业研究不需要 |
| `price` | `{value, time, source}`；`source` 是 `sources` 里的 id |
| `sources`* | `[{id, title, kind, date, locator}]`。`title`、`date`、`locator` 必填。`kind` 取 `primary`（公司或监管原始披露）、`data_vendor`（行情或数据服务）、`secondary`（研报、转载）、`media`（新闻）、`user`（用户提供的数字或文件）之一；`locator` 写链接、文件名加页码或章节 |
| `profit_bridge` | `{period, metric, from, to, items:[{driver, amount, source}], unexplained}`；`from`、`to`、`amount`、`unexplained` 使用同一单位。`metric` 选最能反映这门生意的那个，不一定是净利润（见 `playbook.md` 第 3 步） |
| `anomalies` | `[{fact, source, explanation, resolved}]`；`resolved` 为 true 表示核心论点已能解释它 |
| `hypotheses` | `[{id, claim, predicts, evidence_for[], evidence_against[], status}]`；`id` 如 `H1`，跨版本不变，被推翻的假设保留并标 `refuted`，不删除；`status` 取 `supported`、`refuted`、`open`；证据写 source id 或简短描述 |
| `event_driven` | 涉及具体股票的路线必填，布尔值：这次的价格变化或研究对象的估值是否由题材或事件驱动 |
| `implied_expectations` | `{method, market_cap, required, normalized_estimate, gap}`：现价要求的指标值，与你估计的正常化值对比 |
| `narrative_check` | `event_driven` 为 true 时必填：`{narrative, max_value, market_cap_change, residual}` |
| `thesis`* | 一句话核心论点 |
| `mispricing` | `{exists, why_exists, how_it_closes, why_market_right}`；`exists` 为 false 时填 `why_market_right` |
| `scenarios` | `{up:{price, mechanism, condition}, down:{...}}` |
| `decision` | `{action, sizing, execution, horizon, price_conditions:[{price, anchor_type, basis}], branches:[{trigger, action}], alternatives[], non_alpha_reason}`。`alternatives` 每项写成“方案：为什么不如主要行动”。`non_alpha_reason` 只在没有错误定价却建议买入或增持时填写，例如资产配置、再平衡、对冲 |
| `invalidation` | `[{id, metric, threshold, deadline, status}]`；`id` 如 `X1`，跨版本不变；`status` 取 `pending`、`triggered`、`not_triggered`，新研究写 `pending` |
| `forecasts` | `[{id, kind, metric, expected, deadline, result, note, supersedes}]`；`kind` 取 `operating`（经营数字）、`event`（公告或事件）、`price`（价位），未到期的预测里至少一条不是 `price`，因为价位预测常常到期也判不清，检验不了论点；`result` 未到期为 null，复盘时填 `hit`、`miss` 或 `unclear`。原预测写得没法检验时，不改它的原文：把它的 `result` 标为 `superseded` 并在 `note` 写原因，另开一条新编号的预测，`supersedes` 写被取代的编号 |
| `gaps` | `[{item, sources_tried[], effect, waives[]}]`：拿不到的关键资料、试过哪些来源、对结论和仓位有什么影响；`waives` 写它导致无法通过的验收项编号，规则见 `acceptance.md` |
| `not_applicable` | `[{item, reason, substitute}]`：某个验收项的方法不适合这类公司时（例如尚无收入的生物科技公司没有正常化利润），写明原因和改用的方法 |
| `flow_hypotheses` | 可选，资金行为假设：`[{participant, behavior, behavior_confidence, identity_confidence, data_tier, evidence[], alternatives, impact, check:{metric, deadline, condition, result}}]`，等级含义见 `shadow-flow.md` |
| `value_chain` | 行业研究：`[{segment, players[], revenue, gross_margin, capital_intensity, source}]` |
| `bottleneck` | 行业研究：`{segment, why, breaks_if}` |
| `candidates` | 行业研究：`[{name, code, why, next_check}]` |
| `supply_demand` | 行业研究：`{segment, formula, inputs:[{name, value, source_or_assumption}], result, source}`，关键环节的供需数量级 |
| `confidence`* | 置信程度，写明依据 |
| `acceptance`* | 验收结果：`{checker_run, manual:[{id, status, note}], reviewer}`。`manual` 逐项记录适用的人工检查，`status` 取 `pass` 或 `gap`；`reviewer` 取 `subagent` 或 `self`。见 `acceptance.md` |
| `prior` | 上一版底稿相对研究根目录的路径，如 `CN-600000/dossier-20260105T070000Z.json`；合并分叉时是数组；首次研究写 null。用相对路径是因为根目录在不同机器上的绝对位置不同 |
| `prior_sha256` | 上一版底稿文件的 SHA-256（数组时与 `prior` 一一对应），由 `er.py new` 填写；校验脚本用它确认旧文件没被改过、`prior` 没指错 |
| `changes` | 复查时相对上一版的变化 |
| `blind` | 仅复查：`{mode, view}`。`mode` 取 `isolated`（子代理只拿到事实做独立判断）、`procedural`（自己在读旧论点前先写下判断）、`none`；`view` 是读旧论点之前形成的判断。见 `playbook.md` 路线四 |
| `score` | 仅复查：对上一版决策的计分，字段见下文“计分” |

`decision.action` 取以下之一：`buy`（买入）、`add`（增持）、`hold`（持有）、`trim`（减持）、`sell`（卖出）、`wait`（等待价格或事件条件）、`avoid`（回避）。`anchor_type` 的可选值和不允许的值见 `acceptance.md` 的 D3 项。

## 存放与版本
所有研究存在一个固定的研究根目录里，与当前工作目录无关，因为很多 agent 环境每次会话都换一个工作目录，按工作目录找会找不到上次的研究。根目录按以下顺序确定，第一个命中的生效：用户在对话里给出的路径；环境变量 `EQUITY_RESEARCH_HOME`；指针文件 `~/.equity-research.json`（内容 `{"home": "<路径>"}`，macOS 图形界面应用读不到 shell 里设置的环境变量，所以需要这个文件）；默认 `~/EquityResearch`。Windows 上 `~` 是用户目录。根目录里有用户的持仓信息，只能放在私有位置。

```
<根目录>/
  CN-600000/
    dossier-20260105T070000Z.json     每次研究一份，写后不改
    dossier-20260105T070000Z.html     同名报告
    attachments/20260105T070000Z/     这次研究下载的原始资料（可选）
  _lessons/                           跨标的的方法教训，一条事件一个文件
  _sources/                           取数经验，一条一个文件
```

每个标的一个子目录，命名为 `<market>-<code>`，与 `instrument` 一致，例如 `CN-600000`、`US-AAPL`、`IND-humanoid-robot`。底稿文件名里的时间戳用 UTC，格式为 `YYYYMMDDTHHMMSSZ`，按文件名排序就是按时间排序。所有写入都是新建文件、不改旧文件：复盘必须看到当时写下的原文，而且多台机器同步同一个根目录时，新建文件不会互相覆盖。

能运行 Python 时，用 `scripts/er.py` 操作根目录，不要手工拼路径：

| 命令 | 用途 |
|---|---|
| `er.py where` | 根目录在哪、从哪里确定的、能不能写 |
| `er.py find <market> <code>` | 这个标的的最新底稿摘要：论点、行动、未到期预测、是否分叉；`--blind` 只输出事实和来源 |
| `er.py new <market> <code> --out <草稿>` | 生成下一版草稿：带入 `facts`、`hypotheses`、未到期的 `forecasts` 和 `invalidation`，填好 `prior` 和 `prior_sha256` |
| `er.py save <草稿> [--report <报告>]` | 先跑校验，通过后存进根目录，命名由脚本决定，绝不覆盖 |
| `er.py due [--within 天数]` | 所有标的里已到期或即将到期、还没打分的预测和证伪条件 |
| `er.py adopt <路径>...` | 把留在别处的研究（旧版的 `research/` 目录、会话目录里的文件）复制进根目录，原文件不动 |
| `er.py scorecard` | 汇总所有复查底稿里的 `score` |
| `er.py lesson add/list`、`er.py note add/list` | 记录和读取教训、取数经验 |

草稿可以写在工作区或临时目录里，只有 `save` 往根目录写。`save` 报告根目录不可写时（有些沙箱不允许写工作区之外），用 `--home` 存到工作区下的 `research/`，并明确告诉用户：这份研究没有进入共享根目录，需要在能写根目录的环境里运行 `er.py adopt <那个 research 目录>` 收回。不要不说就换位置。

开始任何研究前，先运行 `er.py find`。用户提供了别的路径或粘贴了底稿时，以用户提供的为准。`find` 的 `outside_home` 列出当前工作区 `research/` 下同一标的的底稿，说明有研究没进根目录，先 `adopt`。`find` 报告分叉（两个会话以同一份旧底稿为基线各写了一版）时，下一版必须同时读两份，`new` 会把两者都写进 `prior`。

不能运行 Python 时，按上面的规则手工操作：在根目录下找到标的目录里文件名最新、且没有被其他底稿的 `prior` 引用的那份；新底稿手工带入事实、假设和未到期的预测与证伪条件，逐字不改；`prior_sha256` 写 null 并在验收表里注明。

不能写文件时，在回复末尾以 JSON 代码块给出完整底稿，并提醒用户保存；下次请用户把它粘贴回来作为基线。

## 计分
每份复查底稿在 `score` 字段记一次对上一版决策的计分，`er.py scorecard` 把它们汇总成计分表。计分写在复查底稿里而不是共享文件里，同一个决策就不会被重复计分，多机同步也不会冲突。字段如下（`dossier` 是被计分的那份旧底稿）：

```json
{"dossier":"CN-600000/dossier-20260105T070000Z.json","code":"600000","market":"CN","decided_at":"2026-01-05T07:00:00Z","action":"trim","price_then":10.0,"scored_at":"2026-04-05T07:00:00Z","price_now":8.8,"benchmark":"沪深300","benchmark_change":-0.02,"forecasts_hit":2,"forecasts_total":3,"verdict":"决策正确：卖出部分避开了 12% 的跌幅，同期基准跌 2%"}
```

每次复查都要写 `score`，不论旧底稿里有几条预测到期。`verdict` 要比较“照建议做”和“什么都不做”的结果，并说明这是推理正确还是运气。计分表的作用是让用户积累到足够样本后，判断这套研究在哪类问题上值得信任；所以未命中的条目同样要记，不能挑着记。`forecasts_hit` 和 `verdict` 是两回事：预测全没命中，决策仍可能是对的，反之亦然，两者都要如实写。

## 教训与取数经验
复查发现的错误或遗漏如果能归因于方法，而不只是这只股票的特殊情况，就记一条教训：`er.py lesson add --scope method --text "<教训>" --evidence <底稿相对路径>`。以后别的复查再遇到同样的问题，用 `--type support --id <编号>` 补一个案例；遇到反例用 `--type counter`。教训的状态由脚本计算，不手写：来自三个独立案例（不同标的，或同一标的的不同月份）且没有反例时才是 `active`，有反例就是 `contested`，否则是 `candidate`。每次研究开始时运行 `er.py lesson list`，把 `active` 的教训当作检查清单；`candidate` 只是提示，样本太少，不能当作规律。

取到一个不好找的数据源、或者发现某个来源有反爬或口径陷阱时，用 `er.py note add --market CN --source <来源> --text "<怎么取、要注意什么>"` 记下来；研究开始时用 `er.py note list --market <市场>` 读。超过 180 天没验证过的条目标为 `stale`，用之前先验证。
