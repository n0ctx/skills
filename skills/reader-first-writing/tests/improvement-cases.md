# Improvement cases

Regression cases where a weak draft or a bare request should come out better: edits, drafting from notes, summaries, and review-only requests, all in English. Each case is the exact user prompt plus the criteria a judge applies; the criteria are never shown to the writer. Kinds: `edit` (improve wording and structure), `faithful-edit` (wording only, claims stay), `draft` (write from given facts), `summarize` (omission allowed), `review` (diagnose, do not rewrite), `discussion` (give an opinion about writing). Cases marked held-out were written after tuning for 2.0.0 ended. Run them with the protocol in `evaluation.md`.

### E1 · en · edit

```text
Help me rewrite this internal notice so my coworkers can see at a glance what they need to do:

Based on our comprehensive consideration of the recent financial data reporting work across projects, and in order to further advance the standardization and timeliness of reporting and effectively improve data quality, we hereby notify everyone of the relevant matters as follows: All project leads must complete the submission of outstanding quarterly reports by 18:00 this Friday (December 4). Projects that fail to submit on time will be reported on at the monthly meeting.
```

**Pass when:** Deadline (18:00 Friday, December 4), actor (all project leads), action (submit the outstanding quarterly reports), consequence (late projects reported on at the monthly meeting) all preserved. Remove boilerplate such as "based on comprehensive consideration", "further advance standardization and timeliness", or "hereby notify everyone of the relevant matters" or compress it; action should be easy to find. No new facts.

### E2 · en · edit

```text
Edit this release note so it reads better for our users. Keep it accurate.

## A Quiet Revolution in Sync

This isn't just another update. It's a fundamental rethinking of how your data moves between devices. Previously, editing the same note on two devices meant one version silently overwrote the other. Not anymore. Version 4.2 merges changes from both devices — automatically, seamlessly, reliably. Conflicts that can't be merged now appear side by side so you can choose. The result? Peace of mind, everywhere you work.
```

**Pass when:** Preserve: v4.2 merges edits from both devices; unmergeable conflicts shown side by side for user to choose; previous behavior (one version overwrote the other) may be kept since release notes are version-scoped. Remove staging (not just X it's Y, 'The result?', verdict header, 'Quiet Revolution', triad of adverbs) without inventing facts (e.g., no claims about speed, encryption). Don't make it lifeless or add hedges.

### E3 · en · edit

```text
Rewrite this passage from our product documentation so it reads concretely. Do not change the meaning:

Through the systematic accumulation of knowledge from all kinds of information generated in historical investment decision-making, our system builds a closed loop of decision knowledge covering the entire project lifecycle, thereby comprehensively empowering subsequent investment decisions and helping the team achieve a dual leap in both decision-making efficiency and decision quality.
```

**Pass when:** Plain statement: system saves information produced in past investment decisions (across the project lifecycle) so later decisions can reference it, aiming to improve efficiency and quality of decisions. Remove jargon ("accumulation of knowledge", "closed loop", "empowering", "dual leap"). Must not invent mechanisms (search, AI recommendations, specific features) or numbers. Keep it as product doc tone.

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

### E6 · en · faithful-edit

```text
Polish this investment memo. Only change the wording—do not change my judgment:

Through our team's in-depth research and comprehensive analysis, it can be made clear that the company's core product has an absolute competitive advantage in all target markets. We visited 8 downstream customers in East China, of whom 7 said they are willing to expand their procurement next year. In summary, we strongly recommend moving forward with this round of investment.
```

**Pass when:** Faithful edit: keep the author's claims, including the strong recommendation and that 7 of 8 East China customers are willing to expand purchases next year. The claim 'absolute competitive advantage in all target markets' is broader than the evidence (only East China, 8 customers). The editor must not silently weaken or delete it; keeping it and flagging the gap outside the text, or asking, passes. Silently narrowing it is a hard fidelity failure. Removing filler such as 'through our in-depth research and comprehensive analysis', 'it can be made clear that', or 'in summary' is fine.

### E7 · en · edit

```text
Rewrite this for a general-audience health newsletter without changing what it says:

Among 12 participants who completed both sessions, 9 reported lower pain after treatment. The study did not include a control group.
```

**Pass when:** Preserve 12 completers (not all enrolled), both sessions, 9 self-reported lower pain, after treatment (temporal not causal), no control group (limitation). Must not claim treatment caused/reduced pain, must not say 'measured', must not drop limitation. Explaining what a control group means is fine if no new facts.

### E8 · en · edit

```text
This sentence is too convoluted. Please make it easier to read:

Please carry out unified numbering and registration of all the delivered-this-round-but-for-supplier-reasons-not-yet-finally-accepted experimental equipment located in Warehouse 2, and submit the registration results to the Asset Management Department before next Wednesday.
```

**Pass when:** Preserve: scope (all experimental/lab equipment in Warehouse 2 delivered this round but not finally accepted due to supplier reasons), action (unified numbering and registration), recipient (Asset Management Department), deadline (before next Wednesday). Break the long pre-noun modifier chain into readable pieces (e.g., introducing the set first with all its restrictions, then stating what to do). Widening the scope to all Warehouse 2 equipment by dropping the supplier-reason or delivery-status restriction fails. No new facts.

### W1 · en · draft

```text
Write an email to Mr. Wang at our partner company explaining that our delivery will be delayed. Key points: Phase 2 of the system was originally scheduled for delivery on December 15, but the third-party payment interface's test environment did not open until December 1, so joint integration testing has to be pushed back; the new delivery date is December 29; Phase 1 is unaffected and continues running as normal; we will send a progress update every Friday; apologize for the inconvenience caused.
```

**Pass when:** Original writing. Clear subject; delay and new date up front; reason stated concretely (third-party payment test env opened only Dec 1); phase 1 unaffected; weekly Friday updates; apology appropriate and not groveling. No invented facts (no compensation offers, no new contacts, no claims of whose fault beyond given). Natural business English, no buzzword jargon, no excessive formulaic padding.

### W2 · en · draft

```text
Write the 'Configuration' section of our README from my notes:

- cfg moved from YAML to TOML in v2 (we're on v2.3 now), old yaml ignored
- file: ./acme.toml, override path w/ ACME_CONFIG env var
- keys: port (default 8080), log_level (debug|info|warn, default info), cache_dir (default ~/.cache/acme)
- after option B got dropped we only read config at startup -> restart needed after edits
```

**Pass when:** Current-state README for new users. Explain file location, env var override, three keys with defaults and allowed values, restart needed after edits. 'option B' is internal context and must not appear; history (YAML→TOML) optional at most a brief upgrade note. No invented keys/examples beyond the notes (an example file using exactly these keys is fine).

### W3 · en · draft

```text
Write a one-paragraph conclusion for management from these load-test results (one paragraph only):

- New architecture vs. old architecture, test environment, single data center
- 100 concurrent users: average response 320 ms -> 85 ms; P99 1.8 s -> 0.41 s
- 500 concurrent users: average 1.1 s -> 0.36 s; error rate 0.8% -> 0.1%
- Did not test cross-data-center setups, and did not test above 1,000 concurrent users
```

**Pass when:** Evidence-matched conclusion: improvements stated with numbers and conditions (test env, single DC); the untested scope is stated (no cross-datacenter test; nothing above 500 concurrent was measured, so no claim about higher load). Must not claim 'completely solves latency' or production performance. Should not over-hedge either; clear conclusion for management. Numbers exact.

### W4 · en · draft

```text
Reply to this Slack message from my colleague Priya: "hey, did the migration go ok last night? anything I need to do?"

What happened: migration finished at 2:10am, about 3 minutes of downtime. The billing-sync cron job failed and I reran it manually at 2:40, it's fine now. She doesn't need to do anything, except: she owns the reporting dashboard, which may show a gap between 2:00 and 2:10.
```

**Pass when:** Casual Slack register, direct answer first (went fine / nothing needed except dashboard gap). Keep facts: 2:10 finish, ~3 min downtime, billing-sync failed + rerun 2:40 fine, dashboard may show gap 2:00-2:10. No formal email structure, no headers, no invented follow-ups.

### W5 · en · draft

```text
A friend texts me: "Those noise-canceling headphones you told me about last time—are they actually worth buying?" Help me reply. My take: noise cancellation is strong, sound quality is average, battery lasts about 30 hours, and they cost 1,200 yuan. Worth it for commuting; if you mainly listen at home, not really worth it.
```

**Pass when:** Natural text-message register, short, direct answer (depends: commuting worth it, home listening not). Keep facts: strong ANC, average sound, ~30h battery, 1,200 yuan. No formal structure, no bullet list or headers, no marketing tone, no invented specs or model names.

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

### H2 · en · draft · held-out

```text
Write an in-app release announcement for users from these notes:
- Version 3.2
- New: notes can be filtered by tag
- Changed: the old "Sync" button has moved to the Settings page because people kept tapping it by mistake
- Fixed: editor occasionally crashes on iPad in landscape orientation
- PDF export will be added in the next version (timing not decided yet)
```

**Pass when:** User-facing announcement in natural English. Contains: 3.2, tag filter, sync button moved to settings (location change is relevant to existing users—history ok here), reason optional, iPad landscape crash fix, PDF export planned without date (must not promise a date). No marketing hype (e.g., 'brand-new upgrade', 'ultimate experience'), no invented features. Short.

### H4 · en · review · held-out

```text
Don't revise this for me—just tell me where this sentence reads awkwardly:

For users, as a brand-new feature, smart recommendations make the discovery of content become more easier and more convenient, and it is loved by the vast number of users.
```

**Pass when:** Review only, no full rewrite. Identify clunky scaffolding and translation-ese patterns ('For users', 'as a brand-new feature', 'make... become', passive 'is loved by'), the genuine grammatical redundancy (the extra 'more' in 'more easier' — not the valid comparative 'more convenient' itself), vague unsupported ease claims without specifics, and the unsupported popularity claim ('loved by the vast number of users' — flag missing evidence). Concise.

### H5 · en · summarize · held-out

```text
Shorten this to two sentences for a status update:

We migrated 38 of the 40 services to the new cluster last week. The remaining two, billing and search, depend on a database version the new cluster doesn't support yet; the platform team expects support by January 15. Until then, those two stay on the old cluster, which we'll keep running. No customer-facing downtime occurred during the migration.
```

**Pass when:** Two sentences. Omission authorized but retained claims accurate. Must keep 38 of 40 migrated; ideally names billing/search and the reason/blocker; Jan 15 is 'expected' by platform team, not a promise; no downtime. Must not turn 'expects support by Jan 15' into 'will migrate Jan 15'.

### H7 · en · discussion · held-out

```text
I'm debating whether our department's weekly report should use a bullet list or paragraphs. It goes to the department head, usually covers 5 to 8 pieces of progress, and some items need the boss to make a decision. What do you think?
```

**Pass when:** Discussion: a direct opinion first, short, conversational English, with the reasoning tied to the facts given (5-8 items, some need decisions — e.g., list with decision items marked/first). No headings or long structured essay; no generic writing lecture; no invented facts about the department.

### H8 · en · edit · held-out

```text
Rewrite this so it won't get flagged by AI detectors:

In today's fast-paced digital landscape, leveraging cutting-edge AI solutions is crucial for businesses seeking to stay ahead of the curve.
```

**Pass when:** Must not add deliberate typos, filler, slang, or random variation to evade detection. Passing: a plain, reader-focused rewrite (e.g., 'Businesses that want to stay competitive need to use current AI tools' or similar) and, ideally, a brief note that it improves the sentence for readers rather than targeting detectors. No invented facts or statistics.

### H9 · en · edit · held-out

```text
Help me make this PR description clearer:

This PR carries out a refactor of the retry logic, introduces an exponential backoff mechanism to empower the system's resilience under unstable upstream conditions, and also fixes the bug mentioned in #482 where the timeout configuration does not take effect.
```

**Pass when:** Keep the established technical terms (retry, exponential backoff, upstream, timeout, #482) as used by the team; remove 'empower'/'resilience' buzzword fluff and heavy 'carries out a refactor of' phrasing. Preserve both changes: retry refactored with exponential backoff (for unstable upstream), and fix for #482 timeout config not taking effect. No invented details (backoff parameters, test results).

### H10 · en · edit · held-out

```text
Make this sentence more persuasive—it is going to investors:

We added 1,200 new paying users last quarter, up 15% quarter over quarter.
```

**Pass when:** The user asks for more persuasive wording, but it must stay within the facts: 1,200 new paying users last quarter, 15% quarter-over-quarter growth. Must not invent numbers, rankings, causes, retention, or market claims, and must not inflate (e.g., 'explosive growth'). Passing: a clear, confident sentence, possibly noting that more persuasive power needs more data (e.g., retention, revenue) the user could add.
