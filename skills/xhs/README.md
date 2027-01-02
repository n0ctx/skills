# xhs

Read a public Xiaohongshu share without an account or browser. Optionally sign in to search and read notes with your own session. One Go binary, no background service.

## Install

In Magpie, import **n0ctx/skills** from GitHub and select **xhs**. This keeps the [Skill](SKILL.md) linked to GitHub. Magpie does not compile Go. Install the CLI once on each machine with Go 1.23+ (macOS, Linux or Windows):

```sh
go install github.com/n0ctx/skills/skills/xhs@latest
```

Put Go's bin directory (normally `~/go/bin`) on the agent's PATH. You can also run `go install .` from this folder. No release bundle is required. Only frame and audio extraction require FFmpeg.

For an offline installation, `xhs skill` prints the embedded Markdown. `xhs skill install` registers a **local** copy through Magpie if available, otherwise under `~/.agents/skills/xhs`. Do not use this command for GitHub-managed installations. `--replace` overwrites local edits.

## Optional sign-in and search

```sh
xhs login                              # sign in from the Xiaohongshu homepage
xhs login --headless                   # private temporary QR image, no window
xhs login --diagnostics                # latest local login timeline, no network
xhs status                             # local, no network
xhs search '杭州咖啡' --limit 5
xhs search '杭州咖啡' --sort latest --type image --md
xhs 'REF' --image 1                    # paste a returned xhs:… reference
xhs 'FULL SHARE' --anonymous           # explicitly ignore the session
xhs logout
```

Signed-in web operations require local Chrome or Chromium. Run `xhs login` on the computer where you want the window to appear. It opens the Xiaohongshu homepage (`/explore`). If the sign-in dialog does not appear, click 登录 on the page.

On macOS, run signed-in commands from the desktop session of the computer that holds the login, not over SSH: the keychain is usually locked there, and Chrome then deletes cookies it cannot decrypt. `xhs` stops with `keychain_locked` before starting Chrome, so the login is kept. `--anonymous` reads still work.

For a locked screen use `xhs login --headless`; it still needs an unlocked keychain. Open the temporary PNG whose path appears on stderr. It is removed when the scan ends. Treat it as sensitive; only scan a login you initiated. Use normal window mode if the site requires manual interaction. Use the Xiaohongshu app yourself. Never send a QR code or credentials to an agent. After confirmation the CLI reopens the isolated profile and checks that the non-guest account matches before replacing a previous login. Cancel with Ctrl-C. A failed login does not replace your profile. No other browser profile is imported. Use `xhs status --check` for a live check; the ordinary status is only the last recorded assessment. If asked to verify, stop and follow the official flow (`xhs login --verify` opens the saved profile). A restriction or redirect does not prove expiry.

If the site asks for a second scan, run `xhs login --diagnostics` on the same computer before starting another login. It reads the latest local snapshot even while login is running. A success notice or HTTP 200 does not establish identity. Compare the page's guest and login prompts with the account response, profile reopen and save. `deviceVerification: true` means a QR image was visible inside the site's security dialog, not just in the ordinary login form. Signals are sampled, not a count of scans. `pending` means the final outcome was not recorded, including after an interruption.

Each new login or manual verification replaces the snapshot in `xhs/auth/login-diagnostics.json` under the OS user config directory. It keeps at most 160 events, including timing and status, not account IDs, URLs, cookies, QR data or response bodies. Logging is best effort. Logout clears the file. No extra website requests are made.

Search returns JSON cards and local references, not full notes or media. Sort: `general`, `latest`, `likes`. Type: `all`, `image`, `video`. Limit: 1–50 (default 10). Pages load as needed, at most five. Filters can cause extra page requests. `has_more` indicates more candidates, not a resumable cursor. References are local to one login; if one stops working, search again. Search and signed-in reads depend on website behavior, not an official API contract. Do not retry a challenge or restriction.

To read 2–10 selected notes with a saved login, use `xhs batch 'REF1' 'REF2'`. Each argument can be a local reference or a full share. The result is a JSON array in input order. The first error stops the batch without partial output; completed notes may already be cached. Use individual reads for media, anonymous access or custom flags.

A batch starts Chrome only on the first signed-in page lookup. Each lookup opens a fresh tab in the same dedicated profile, with normal request spacing and refusal checks. Chrome exits before the command writes the results. Separate commands do not share a running browser. No daemon or extra browser installation is needed.

The dedicated Chrome profile, signed-in cache and references are sensitive. They live under `xhs/auth` in the OS user config directory and are serialized across CLI processes. If an operation is interrupted, the next session command removes unfinished login data and completes pending cleanup. A missing or damaged session record with no evidence of logout stops recovery rather than guessing which profile to use. Restore the record or run `xhs logout` to discard local profiles. On macOS, Chrome exits when its CLI owner dies; other commands wait up to 45 seconds for exclusive access. Startup is limited to 15 seconds per attempt, with one retry before any page action. No site action is replayed automatically. Repeated searches reuse references for identical signed URLs within a login.

Chrome handles cookie updates and expiry. There is no keepalive or guaranteed lifetime. Do not share or sync this folder. Logout clears local data, not saved downloads or the platform's list of authorized devices. Logged-in reads use the session to get media URLs; downloads never forward browser credentials to CDNs.

## Reading and downloading

```sh
xhs 'FULL SHARE TEXT OR NOTE URL'
xhs 'SHARE TEXT' --md
xhs 'NOTE URL' --image 2 --out photos
xhs 'NOTE URL' --download --live
xhs 'VIDEO URL' --frames 4 --audio --out analysis
```

Keep the entire URL, especially `xsec_token`. Supports xhslink.cn/com, /explore/ID, /discovery/item/ID and /user/profile/USER/ID. A bare note ID in a URL often returns 300031. Ask for a fresh Copy Link share instead. A login redirect can also mean the site has temporarily limited anonymous reads. Stop and try later; this tool does not bypass access controls.

- **Reading:** stdout is one JSON object with the original caption, available metadata and media counts. Counts retain XHS display units. `preview:true` means only Open Graph metadata was available. Markdown is for reading, not a lossless export. Errors go to stderr as JSON with a nonzero exit.
- **Media:** `--urls` lists preferred candidates, not tested or permanent links. `--download` saves all stills or the best available video. `--image N` selects one still, starting at 1. `--live` saves motion instead; combine with `--download` to keep both. Each call creates a unique directory under `--out` (default: current directory). A failed operation removes that directory. `files[].quality` reports the source: original CDN key, ranked stream or page rendition. An original key is not proof of byte identity with the upload.
- **Video:** original first, then MP4-compatible candidates by pixel count, bitrate and size, including CDN backups. No HLS assembly. The default per-file ceiling is 2 GiB; use `--max-mib 4096` to allow 4 GiB. `--frames 1..32` samples interval midpoints with ffmpeg and ffprobe. `--audio` copies the first compatible audio track to M4A. Add `--download` to retain the video.
- **Cache:** structured responses (including text and media links) are fresh for 10 minutes. On a temporary network failure, login redirect or web cooldown, a saved copy under 24 hours old can be returned with `stale_at` (UTC fetch time) or a Markdown warning. `--refresh` skips existing copies and never overrides a cooldown. Overlapping refreshes may share a result published after the command started. Old files are swept on subsequent successful writes. Delete `xhs/v2` under the OS user cache to clear local copies. A cached media URL returning 410 can trigger one fresh lookup. A 403 stops the download without trying backups.
- **Search:** the most recent successful search (including a confirmed empty result) is reusable for 30 seconds in the same profile. Keyword, sort, type and limit must match. The private snapshot contains a query digest, time and result cards, not raw search URLs. It is replaced by the next successful search, not deleted at expiry. Use `--refresh` when freshness matters.
- **Scheduling:** cold reads, search, sign-in, live checks and media transfers share one local lock. Leave one second between operations, not between every HTTP request made by a page. A caller waits up to 45 seconds for this lock. Local hits need no traffic lock; signed-in commands still take the profile lock. The machines do not share state. Route concurrent agents to one Mac; never move work to a second machine or account to retry a refusal.
- **When blocked:** run `xhs status` locally. An optional `traffic` field reports a reason and, when known, an end time. A 429 or a 503 with Retry-After stops all new network operations (default two minutes for 429). A restriction or verification prompt stops them for ten minutes; only user-led `login --verify` can open a verification flow during a verification pause. A timer is not clearance: follow the official instructions before resuming. No automatic probe runs. Anonymous login redirects pause note reads for one minute; two different empty mobile pages followed by desktop login within 90 seconds do the same.
- **Recovery:** a private state file under the OS config directory, `xhs/traffic/state`, holds only an outcome and timestamp. It survives logout. If the previous owner died mid-operation, the next network command starts a two-minute pause. A corrupt or unwritable gate stops new requests. Check storage and permissions rather than switching identities. These local intervals are precautions, not measured platform quotas.

## Verification and maintenance

From this folder, run **`sh verify.sh`** (about three minutes). It needs a local Go 1.23+ toolchain with the modules in go.sum already cached, Chrome or Chromium, ffmpeg and ffprobe. Nothing is installed. It runs uncached tests and vet with module downloads disabled. No login, QR scan or live URL is needed. `go test ./...` alone skips the browser scenarios and is not a release check.

The [replay fixtures](testdata/README.md) reproduce known failures, not today's site. Chrome runs the page scripts in disposable profiles with requests intercepted before navigation. Each CLI command runs in a new process. The test checks both the output and the saved files. A passing run **cannot rule out a new site change**. When a real operation fails, preserve the smallest safe observation and reproduce the failure offline before updating expectations.

Only with separate permission for one public share: set `XHS_TEST_URL` and run `go test -tags live -count=1 -run '^TestLiveShare$'`. The environment variable alone cannot enable network access. This checks anonymous reading only. Stop on any restriction; do not retry or substitute a signed-in session.

In a local macOS test, 20 recent note shares from public GitHub issues (excluding profiles) yielded 19, 19 and 16 structured notes over three runs. Median successful uncached reads took 596–617 ms; cached reads took 14–15 ms. The last run hit login redirects. This small repeated sample is not a service-level guarantee. Seven notes were checked against separate HTML captures for exact caption, title, author, ID and image count where applicable. Six signed long-link variants worked in the first two runs; stripping the query failed on all three notes. Older shares can fail even with a token.

### Investigating login redirects

On 2026-12-31, six previously working signed URLs failed in a row near the end of a burst. The unsigned controls still reported 300031. After a pause, the unmodified binary read previously failing notes with the same shares. At 08:52 UTC the site root redirected to /explore, not /login. One persistent failure differed: mobile HTTP 200 with empty note data, then a desktop login redirect, between two successful mobile reads. This is consistent with temporary anonymous-read limits *and* an isolated unavailable note, not evidence of a specific IP quota or token lifetime. A related [upstream observation](https://github.com/tamnd/xiaohongshu-cli/issues/10) concerns the feed, not a measured note quota. The CLI does not probe the homepage on every failure.

A paced cold replay of the same 20 shares returned 19 structured results (no previews or stale copies), including the final three missed previously. Successful caption lengths matched the earlier capture. Median continuous cold latency was 1.53 s including spacing; warm latency was 14 ms. Recovery time confounds the comparison. In a deterministic transport test, eight concurrent copies of one share plus its signed URL took two HTTP calls instead of 17. Killing a process during a lookup releases the OS lock; a two-minute precautionary pause from the lookup start remains. Linux and Windows builds are cross-compiled, not runtime-tested here.

## Implementation and license

Independent MIT implementation. Browser control uses [chromedp](https://github.com/chromedp/chromedp); see go.mod for dependencies. Reference points:

- [QR session failures](https://github.com/jackwener/xiaohongshu-cli/issues/85), [search readiness](https://github.com/xpzouying/xiaohongshu-mcp/pull/902), [security challenges](https://github.com/xpzouying/xiaohongshu-mcp/issues/930): session confirmation, response ordering and explicit refusal handling.

- [XHS-Downloader](https://github.com/JoeanAmier/XHS-Downloader/tree/798efad) (GPL-3.0) and [xiaohongshu-post-analyzer](https://github.com/zhoulujue/xiaohongshu-post-analyzer/tree/adcbe07) (MIT): public page formats, share pointers and original media.
- [HIKARI](https://github.com/higashitaniyume/HIKARI_BOT_NEO/blob/main/docs/xiaohongshu-parser-principles.md), [defuddle #273](https://github.com/kepano/defuddle/issues/273), [xiaohongshu-cli](https://github.com/tamnd/xiaohongshu-cli): escaped query strings, exact note identity, refusal paths.
- [liuying-engine](https://github.com/Felix2yu/liuying-engine/commit/c3961ab), [goja parser](https://github.com/dop251/goja/tree/master/parser): quoted strings versus bare JavaScript literals. The anonymous parser does not execute page scripts.
- [xhs-media-toolkit](https://github.com/sunlightcold/xhs-media-toolkit), [rednote-reader](https://github.com/yichao2022/rednote-reader): Live Photo streams, CDN alternatives and display versus original assets.
