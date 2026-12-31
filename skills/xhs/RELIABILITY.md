# Request coordination: design and offline evidence

The safety boundary is one OS user, one machine, one configuration directory.
No coordination data travels between machines. Use one machine for a shared
workload. Two independent installations cannot enforce an account-wide limit.
Never fail over to another machine on refusal.

## Decisions from upstream implementations

- [xiaohongshu-mcp #872](https://github.com/xpzouying/xiaohongshu-mcp/commit/3517d63afe7ed0299559a8007060d57b1a20ae6b)
  fixed delayed verification redirects that looked like timeouts. Keep checking
  the page as it hydrates, and cancel the page action on document or relevant
  API refusals, even when Chrome exposes only extra response headers.
- [ReaJason/xhs #105](https://github.com/ReaJason/xhs/issues/105) and its
  [fix](https://github.com/ReaJason/xhs/commit/96c78a0b2) establish 461 as
  well as 471 as verification signals. Keep both, not the verification IDs.
  Neither a guest placeholder nor a redirect proves session expiry.
- [docs-mcp-server #600](https://github.com/arabold/docs-mcp-server/pull/600/files)
  shows how independent retries plus browser fallback multiply a single 429.
  Share the pause across modes rather than just across workers for one host.
  [Scrapy's latency controller](https://github.com/scrapy/scrapy/blob/master/scrapy/extensions/throttle.py)
  avoids speeding up after fast errors, but [issue #6660](https://github.com/scrapy/scrapy/issues/6660)
  illustrates why delay, concurrency and retry policy are separate. Sparse
  CLI operations do not justify a latency estimator.
- [urllib3 Retry](https://github.com/urllib3/urllib3/blob/main/src/urllib3/util/retry.py)
  handles seconds and HTTP dates; [#3743](https://github.com/urllib3/urllib3/commit/13f0bfd55)
  bounds sleeping on extreme inputs. Persist deadlines and return immediately
  instead of sleeping a worker for the server delay. A 503 without Retry-After
  gets one delayed public-page retry; no second device variant on exhaustion.
- [Go singleflight](https://github.com/golang/sync/blob/master/singleflight/singleflight.go)
  shares in-flight results only within one process. Here an OS lock and a
  post-lock cache check work across CLI exits. [Bottleneck's Redis backend](https://github.com/SGrondin/bottleneck/blob/master/src/RedisDatastore.coffee)
  adds cluster coordination but also a service, heartbeat and partition policy.
  Do not synchronize lock files, profiles, tokens or cookies.
- [requests-cache](https://github.com/requests-cache/requests-cache/blob/main/requests_cache/session.py)
  separates stale-on-error from background refresh. Keep explicitly dated
  stale note fallback only; never spawn a background refresh, serve a stale
  search or store partial search results. Cache one search per profile, not
  every query or downloaded file. Media outputs belong to the caller.

## Failure boundaries

| Point | Durable evidence and recovery |
| --- | --- |
| Before admission | Lock acquisition and atomic pending write must succeed. Corrupt state blocks traffic. Local cache hits do not use the network. |
| In flight or acknowledgement lost | The OS releases the dead owner's lock. An active marker under that lock means an unknown outcome. The next caller records a two-minute pause, not an immediate repeat. |
| Response received | Save the outcome before releasing the lock. A failed replacement reports storage failure. A surviving pending marker cannot reconstruct a lost Retry-After header. |
| Publishing results | The note or session lock spans cache publication. Missing references invalidate a search hit. Readers can share results published during their command, including overlapping refreshes. |
| After publication | Reopening the CLI needs neither a daemon nor a recovery command. Cache lifetime is a reuse limit, not a deletion guarantee. |

This is operation-level serialization, not a wire-level rate guarantee.
A browser may already have requests in flight. A long transfer can occupy the
queue beyond another caller's wait budget. The clock must be trustworthy.
Atomic renames protect against process interruption, not sudden loss of power.
The CLI cannot prove whether a server processed an interrupted request.

## Reproduction

Use `sh verify.sh`. The fixture transport rejects unexpected HTTP access;
the browser replay intercepts requests in disposable profiles. Do not set a
live URL. Against base `525c5f6`, run the same fixture sequences with the
test transport and counting harness only. These are synthetic observations,
not measured platform quotas.

| Scenario | Base | Revised | Test |
| --- | ---: | ---: | --- |
| Five separate processes refresh the same signed note, HTTP GETs | 5 | 1 | TestProcessRefresh |
| Two identical filtered searches, browser launches excluding sign-in | 2 | 1 | TestSearchReuseProcess |
| GETs after a media 403, including an explicit follow-up | 3 | 0 | TestMediaStopAcrossCommands |
| GETs after a media 429 or 461, per case | 1 | 0 | TestMediaStopAcrossCommands |
| Persistent public-page 503 without Retry-After, GETs | 4 | 2 | TestTransientBudget |
| Corrupt web-state, GETs | 1 | 0 | TestUnavailableGate |

TestBrowserServerDelay and TestRetryAcrossProcesses exercise one-hour pauses
without waiting an hour. TestKilledOperation kills the CLI after the fake
transport records a request and restarts twice. TestLateRecoveryAndStorageFailure
advances the state past expiry. TestFailedPublication forces a rename failure;
it does not fill a real disk. TestKilledBrowserOwner covers macOS browser cleanup.
No live account, long-running cross-machine workload or power cut was tested.
