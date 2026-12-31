# What the offline replay proves

These are **reconstructions**, not saved network responses. No sanitized raw capture was available. The incident evidence dates from 2026-12-31. Payload values, delays, query, people, tokens, media and DOM are synthetic. The search page drives actual Chrome network events, not a mock of the production watcher. Its filter flags are local test controls, not a claim about the site's POST format.

| Independent evidence or requirement | Entry point and observable | Regression to try on a disposable copy |
|---|---|---|
| A standalone login could lead to another login prompt on the homepage | The windowed flow must reach `/explore` directly. A simulated dialog confirmation saves a cookie; only the reopened profile can use it. Headless login still requires `/login`. | Route windowed login through `/login` or serve the headless QR from the feed |
| Login incident (f3ffe4d): QR UI stayed guest after confirmation; account hydration lagged on reopen | `login` receives me.json, reopens the cookie-bearing profile, then another process checks it. A replacement with a different account must fail and leave the old ref usable. | Ignore the account event, reject the first guest frame, or skip reopening |
| Search incident (88b167a): POST to **so.xiaohongshu.com/api/sns/web/v2/search/notes** went unnoticed | `search` must return the two specified image cards in order after both filter actions, scroll and deduplication. A moved endpoint, bad card and HTTP 403 must give distinct errors, never empty success. | Listen only for v1, skip filters, or return the unfiltered video |
| A transient guest frame is not an expiry verdict | Search and detail both wait for identity. A search 401 blocks the next cached read; a challenge must not trigger a public retry. | Treat a guest frame as expiry, or 401 as a temporary failure |
| Skill contract: the chosen ref is local to one login | Pass the exact CLI output to the next process. The detail pages require the right decoded token and default or explicit source. Expect the full caption, not the early preview. After a new login the ref must fail. | Drop the source or serve a preview |
| Mobile shell then desktop login observed in the README; the app share source was confirmed in 40b9da3 | `TestReplayAnonymous` requires mobile → desktop success and a separate primary login redirect with cross-process cooldown. `TestSeparateShell` checks the isolated shell does not block unrelated notes. | Lose the mobile source or turn one shell into a global pause |
| Cache isolation contract | Same URL returns different captions in private and anonymous modes. Same ID with another token may not serve the first copy. Cache-only calls forbid all page and HTTP access. | Share cache roots or ignore tokens |
| Media contract | A cut PNG must leave no album. A cut MP4 must be replaced with the exact local FFmpeg control, with decodable JPEGs and an AAC track. | Skip container validation or directory cleanup |

## Refreshing evidence

After a separately authorized observation, record the date, route without query, event order, field names/types and independently observed outcome. Never commit a HAR, browser profile, headers, QR, real identifiers, text, URLs with signatures or credentials. Reduce a response locally to the needed fields; replace values with invented ones, consistently across files. Keep source and observation separate from simulation. Do not execute copied site scripts. Use the small local HTML drivers here.

Run `sh verify.sh` against the old product first. Check the failing step and its expected output, not just the exit code. Keep the previous shape as a control when adding a variant. Do not generate expected results with the parser under test. A replay can prove compatibility with known shapes only; it cannot establish session lifetime, current server policy or live reference validity.
