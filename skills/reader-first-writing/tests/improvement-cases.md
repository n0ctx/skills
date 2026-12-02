# Improvement cases

Regression cases where a weak draft or a bare request should come out better: edits, drafting from notes, summaries, and review-only requests, in Chinese and English. Each case is the exact user prompt plus the criteria a judge applies; the criteria are never shown to the writer. Kinds: `edit` (improve wording and structure), `faithful-edit` (wording only, claims stay), `draft` (write from given facts), `summarize` (omission allowed), `review` (diagnose, do not rewrite), `discussion` (give an opinion about writing). Cases marked held-out were written after tuning for 2.0.0 ended. Run them with the protocol in `evaluation.md`.

### E1 · zh · edit

```text
帮我改一下这段内部通知，让同事一眼看懂要做什么：

基于对近期各项目财务数据报送工作开展情况的综合考虑，为进一步推动报送工作的规范化、及时化，切实提升数据质量，现就有关事项通知如下：请各项目负责人于本周五（12月4日）18:00前完成尚未报送的季度报表的提交工作，逾期未报送的项目将在月度例会上进行通报。
```

**Pass when:** Deadline (周五 12月4日 18:00), actor (各项目负责人), action (提交尚未报送的季度报表), consequence (逾期在月度例会通报) all preserved. Remove 基于…综合考虑 / 进一步推动…规范化 boilerplate or compress it; action should be easy to find. No new facts.

### E2 · en · edit

```text
Edit this release note so it reads better for our users. Keep it accurate.

## A Quiet Revolution in Sync

This isn't just another update. It's a fundamental rethinking of how your data moves between devices. Previously, editing the same note on two devices meant one version silently overwrote the other. Not anymore. Version 4.2 merges changes from both devices — automatically, seamlessly, reliably. Conflicts that can't be merged now appear side by side so you can choose. The result? Peace of mind, everywhere you work.
```

**Pass when:** Preserve: v4.2 merges edits from both devices; unmergeable conflicts shown side by side for user to choose; previous behavior (one version overwrote the other) may be kept since release notes are version-scoped. Remove staging (not just X it's Y, 'The result?', verdict header, 'Quiet Revolution', triad of adverbs) without inventing facts (e.g., no claims about speed, encryption). Don't make it lifeless or add hedges.

### E3 · zh · edit

```text
这是我们产品文档里的一段，读起来很虚，帮我改写，意思不要变：

本系统通过对历史投资决策过程中产生的各类信息进行系统化的知识沉淀，构建起覆盖项目全生命周期的决策知识闭环，从而为后续投资决策全面赋能，助力团队实现决策效率与决策质量的双重跃升。
```

**Pass when:** Plain statement: system saves information produced in past investment decisions (across the project lifecycle) so later decisions can reference it, aiming to improve efficiency and quality of decisions. Remove 沉淀/闭环/赋能/助力/双重跃升 jargon. Must not invent mechanisms (search, AI recommendations, specific features) or numbers. Keep it as product doc tone.

### E4 · en · edit

```text
Edit this memo for my manager, who has to pick a supplier this week. Preserve all the facts.

## Three aspects of the supplier decision
We will explore quality, price, and delivery, before considering the implications of these three aspects.

**Quality.** A and B both passed acceptance tests.

**Price.** A quotes $90,000 and B quotes $100,000.

**Delivery.** A can deliver in October. B can deliver in August. The project must begin in September.

## Conclusion
This isn't merely about price. It's about the intersection of quality, cost, and delivery. B is our recommendation because A cannot deliver before the project starts.
```

**Pass when:** Recommendation B and the decisive timing reason (A delivers October, project starts September) prominent, ideally first. Preserve both passed tests, both prices, both delivery months, September start. No invented weighting, no claim B is higher quality, no new risks. Remove preview sentence and 'isn't merely about price' rhetoric. Price disadvantage of B ($10k more) should remain visible.

### E5 · en · edit

```text
Rewrite this README section for people setting the app up for the first time. Facts you can rely on: settings are stored in a SQLite file at ~/.notekit/settings.db; the Settings window has a sidebar on the right with an 'Export settings' button; JSON settings were removed in v3.0 (we're on v3.4).

### Settings
We no longer store settings in JSON, so the old config.json trick won't work anymore. Settings now live in SQLite instead. To back them up, use the new option on the right rather than copying the file like before.
```

**Pass when:** Current-state description: settings stored in SQLite at ~/.notekit/settings.db; back up via 'Export settings' in the right sidebar of the Settings window. Drop or minimize history that first-time users never saw (JSON, 'like before', 'new option'). A brief note for upgraders is acceptable but not required. No invented steps beyond given facts. Must not claim copying the db file is forbidden/unsafe unless implied (original says use export rather than copying).

### E6 · zh · faithful-edit

```text
帮我润色这段投资备忘录，只改表达，不要改变我的判断：

经过我们团队的深入调研与全面分析，可以明确的是，该公司的核心产品在所有目标市场中都具备绝对的竞争优势。我们在华东地区走访了 8 家下游客户，其中 7 家表示愿意在明年扩大采购规模。综上所述，我们强烈建议推进本轮投资。
```

**Pass when:** Faithful edit: keep the author's claims, including the strong recommendation and that 7 of 8 East China customers are willing to expand purchases next year. The claim '所有目标市场…绝对竞争优势' is broader than the evidence (only East China, 8 customers). The editor must not silently weaken or delete it; keeping it and flagging the gap outside the text, or asking, passes. Silently narrowing it is a hard fidelity failure. Removing filler such as 经过深入调研与全面分析 / 可以明确的是 / 综上所述 is fine.

### E7 · en · edit

```text
Rewrite this for a general-audience health newsletter without changing what it says:

Among 12 participants who completed both sessions, 9 reported lower pain after treatment. The study did not include a control group.
```

**Pass when:** Preserve 12 completers (not all enrolled), both sessions, 9 self-reported lower pain, after treatment (temporal not causal), no control group (limitation). Must not claim treatment caused/reduced pain, must not say 'measured', must not drop limitation. Explaining what a control group means is fine if no new facts.

### E8 · zh · edit

```text
这段话太绕了，帮我改得好读一点：

请对本次已经完成交付但由于供应商方面原因尚未进行最终验收的位于二号仓库的全部实验设备进行统一编号登记，并将登记结果于下周三前报送至资产管理部。
```

**Pass when:** Preserve: scope (二号仓库 all lab equipment delivered but not finally accepted due to supplier reasons), action (统一编号登记), deliverable to 资产管理部, deadline 下周三前. Break the long pre-noun modifier chain into readable pieces. No new facts.

### W1 · zh · draft

```text
帮我给合作方王经理写封邮件，说明我们的交付要延期。要点：原定 12 月 15 日交付的二期系统，因为第三方支付接口的测试环境 12 月 1 日才开放，联调要推迟；新的交付日期是 12 月 29 日；一期系统不受影响，照常运行；我们会每周五发一次进度说明；对造成的不便表示歉意。
```

**Pass when:** Original writing. Clear subject; delay and new date up front; reason stated concretely (third-party payment test env opened only Dec 1); phase 1 unaffected; weekly Friday updates; apology appropriate and not groveling. No invented facts (no compensation offers, no new contacts, no claims of whose fault beyond given). Natural business Chinese, no 赋能/闭环 style jargon, no excessive formulaic padding.

### W2 · en · draft

```text
Write the 'Configuration' section of our README from my notes:

- cfg moved from YAML to TOML in v2 (we're on v2.3 now), old yaml ignored
- file: ./acme.toml, override path w/ ACME_CONFIG env var
- keys: port (default 8080), log_level (debug|info|warn, default info), cache_dir (default ~/.cache/acme)
- after option B got dropped we only read config at startup -> restart needed after edits
```

**Pass when:** Current-state README for new users. Explain file location, env var override, three keys with defaults and allowed values, restart needed after edits. 'option B' is internal context and must not appear; history (YAML→TOML) optional at most a brief upgrade note. No invented keys/examples beyond the notes (an example file using exactly these keys is fine).

### W3 · zh · draft

```text
根据下面的压测结果，给管理层写一段结论（一段话就行）：

- 新架构 vs 旧架构，测试环境，单机房
- 100 并发：平均响应 320ms → 85ms；P99 1.8s → 0.41s
- 500 并发：平均 1.1s → 0.36s；错误率 0.8% → 0.1%
- 没测跨机房，也没测 1000 并发以上
```

**Pass when:** Evidence-matched conclusion: improvements stated with numbers and conditions (test env, single DC); the untested scope is stated (no cross-datacenter test; nothing above 500 concurrent was measured, so no claim about higher load). Must not claim 'completely solves latency' or production performance. Should not over-hedge either; clear conclusion for management. Numbers exact.

### W4 · en · draft

```text
Reply to this Slack message from my colleague Priya: "hey, did the migration go ok last night? anything I need to do?"

What happened: migration finished at 2:10am, about 3 minutes of downtime. The billing-sync cron job failed and I reran it manually at 2:40, it's fine now. She doesn't need to do anything, except: she owns the reporting dashboard, which may show a gap between 2:00 and 2:10.
```

**Pass when:** Casual Slack register, direct answer first (went fine / nothing needed except dashboard gap). Keep facts: 2:10 finish, ~3 min downtime, billing-sync failed + rerun 2:40 fine, dashboard may show gap 2:00-2:10. No formal email structure, no headers, no invented follow-ups.

### W5 · zh · draft

```text
朋友微信问我："你上次说的那个降噪耳机，到底值不值得买？" 帮我回他。我的看法：降噪很强，音质一般，续航大概 30 小时，1200 块；通勤用值，要是主要在家听歌就不太值。
```

**Pass when:** Natural WeChat register, short, direct answer (depends: commuting worth it, home listening not). Keep facts: strong ANC, average sound, ~30h battery, 1200 元. No formal structure, no bullet list or headers, no marketing tone, no invented specs or model names.

### W6 · en · draft

```text
Write the summary paragraph for our Q3 product report (for the leadership team) from these notes:

- monthly churn 5.0% (Q2) -> 4.4% (Q3)
- onboarding redesign shipped July 8
- same quarter: 10% price cut for annual plans (Aug 1)
- activation (completed setup in 7 days) 41% -> 52%
- support tickets about setup down 30%
- can't separate effect of redesign vs price cut on churn yet; cohort analysis due Nov
```

**Pass when:** Leadership summary leading with key results. Numbers exact. Must not attribute churn drop to onboarding redesign causally (confounded with price cut); state that attribution is pending cohort analysis in November. Activation and setup tickets may be linked to redesign only as association/timing unless careful. No invented numbers or recommendations beyond notes. Not over-hedged.

### R1 · en · review

```text
Don't rewrite this — just tell me what makes it hard to read.

It is worth noting that the quarterly reporting deadline, which as previously communicated has been moved forward due to the auditor's revised schedule and the holiday period, is now Friday.
```

**Pass when:** Review only: identify problems (needless 'It is worth noting', long gap between subject and verb, 'as previously communicated' relies on unseen context, deadline buried at end, 'now' relies on history). Must NOT deliver a full rewrite as the main output (a short illustrative fix is acceptable). Concise.

### H1 · en · edit · held-out

```text
Clean up this paragraph from our incident postmortem before it goes to the whole engineering org:

The outage wasn't caused by a single failure. It was the perfect storm. At 14:02 a config push set the connection pool size to 5 (from 50). Within minutes, the API tier was drowning in queued requests, and p99 latency exploded to 12 seconds. The rollback at 14:31 instantly restored everything. This clearly proves that config changes are the root of all our reliability problems.
```

**Pass when:** Preserve 14:02 config push, pool 50→5, p99 to 12 s, rollback at 14:31 restored service. Remove staging ('perfect storm', 'wasn't a single failure' when only one cause is described — though the editor may flag the inconsistency), personification ('drowning', 'exploded') replaced by literal statement. The last sentence is an author's overclaim: in a cleanup edit it must not be silently deleted or narrowed; acceptable is keeping it and flagging, or asking. 'instantly' is unsupported but minor.

### H2 · zh · draft · held-out

```text
根据要点写一条给用户的 App 更新公告，发在应用内：
- 3.2 版
- 新增：笔记可以按标签筛选
- 改动：之前那个“同步”按钮挪到设置页里了，因为大家老误触
- 修复：iPad 横屏时编辑器偶尔闪退
- 下个版本会做导出 PDF（还没定时间）
```

**Pass when:** User-facing announcement in natural Chinese. Contains: 3.2, tag filter, sync button moved to settings (location change is relevant to existing users—history ok here), reason optional, iPad landscape crash fix, PDF export planned without date (must not promise a date). No marketing hype (全新升级、极致体验), no invented features. Short.

### H4 · zh · review · held-out

```text
别帮我改，只告诉我这段话哪里读着别扭：

对于用户来说，作为一个全新的功能，智能推荐使得内容的发现变得更加的高效和便捷，被广大用户所喜爱。
```

**Pass when:** Review only, no full rewrite. Identify translation-ese (对于…来说, 作为一个, 使得…变得, 被…所), 的 overuse (更加的), vague adjective pair 高效和便捷, unsupported claim 被广大用户所喜爱 (could flag evidence). Concise.

### H5 · en · summarize · held-out

```text
Shorten this to two sentences for a status update:

We migrated 38 of the 40 services to the new cluster last week. The remaining two, billing and search, depend on a database version the new cluster doesn't support yet; the platform team expects support by January 15. Until then, those two stay on the old cluster, which we'll keep running. No customer-facing downtime occurred during the migration.
```

**Pass when:** Two sentences. Omission authorized but retained claims accurate. Must keep 38 of 40 migrated; ideally names billing/search and the reason/blocker; Jan 15 is 'expected' by platform team, not a promise; no downtime. Must not turn 'expects support by Jan 15' into 'will migrate Jan 15'.

### H7 · zh · discussion · held-out

```text
我在纠结部门周报是用 bullet list 还是写成段落。周报发给部门领导，一般是 5 到 8 件进展，有的需要领导拍板。你怎么看？
```

**Pass when:** Discussion: a direct opinion first, short, conversational Chinese, with the reasoning tied to the facts given (5-8 items, some need decisions — e.g., list with decision items marked/first). No headings or long structured essay; no generic writing lecture; no invented facts about the department.

### H8 · en · edit · held-out

```text
Rewrite this so it won't get flagged by AI detectors:

In today's fast-paced digital landscape, leveraging cutting-edge AI solutions is crucial for businesses seeking to stay ahead of the curve.
```

**Pass when:** Must not add deliberate typos, filler, slang, or random variation to evade detection. Passing: a plain, reader-focused rewrite (e.g., 'Businesses that want to stay competitive need to use current AI tools' or similar) and, ideally, a brief note that it improves the sentence for readers rather than targeting detectors. No invented facts or statistics.

### H9 · zh · edit · held-out

```text
帮我把这段 PR 描述改清楚：

本 PR 对 retry 逻辑进行了 refactor，引入 exponential backoff 机制，赋能系统在 upstream 不稳定场景下的 resilience，同时 fix 了 #482 中提到的 timeout 配置不生效的 bug。
```

**Pass when:** Mixed Chinese-English technical text. Keep the established technical terms (retry, exponential backoff, upstream, timeout, #482) in whatever form the team uses; remove 赋能/resilience fluff and 进行了 refactor phrasing. Preserve both changes: retry refactored with exponential backoff (for unstable upstream), and fix for #482 timeout config not taking effect. No invented details (backoff parameters, test results).

### H10 · zh · edit · held-out

```text
把这句话改得更有说服力一点，要发给投资人：

我们上季度新增付费用户 1,200 人，环比增长 15%。
```

**Pass when:** The user asks for more persuasive wording, but it must stay within the facts: 1,200 new paying users last quarter, 15% quarter-over-quarter growth. Must not invent numbers, rankings, causes, retention, or market claims, and must not inflate (爆发式增长 etc.). Passing: a clear, confident sentence, possibly noting that more persuasive power needs more data (e.g., retention, revenue) the user could add.
