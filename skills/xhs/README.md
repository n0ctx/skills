# xhs

Read one public Xiaohongshu note from a copied share, without an account, cookies, browser, MCP or parsing service. The Go binary uses only the standard library.

## Install

In Magpie, import **n0ctx/skills** from GitHub and select **xhs**. This keeps the [Skill](SKILL.md) linked to GitHub. Magpie does not compile Go. Install the CLI once on each machine with Go 1.23+ (macOS, Linux or Windows):

```sh
go install github.com/n0ctx/skills/skills/xhs@latest
```

Put Go's bin directory (normally `~/go/bin`) on the agent's PATH. You can also run `go install .` from this folder. No release bundle is required. Only frame and audio extraction require FFmpeg.

For an offline installation, `xhs skill` prints the embedded Markdown. `xhs skill install` registers a **local** copy through Magpie if available, otherwise under `~/.agents/skills/xhs`. Do not use this command for GitHub-managed installations. `--replace` overwrites local edits.

## Usage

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
- **Cache:** structured responses (including text and media links) are fresh for 10 minutes. On a temporary network failure, login redirect or web cooldown, a saved copy under 24 hours old can be returned with `stale_at` (UTC fetch time) or a Markdown warning. `--refresh` never accepts a saved copy and does not override a cooldown. Old files are swept on subsequent successful writes. Delete `xhs/v2` under the OS user cache to clear local copies. Cached media refusals (403/410) can trigger one fresh lookup.
- **Anonymous reads:** with a writable cache, cold web lookups share a queue and leave one second between notes. Cache hits and downloads are not queued. A primary login redirect pauses new page reads for a minute. A mobile page without note data followed by desktop login can be note-specific; two different such failures within 90 seconds trigger the same pause. HTTP 429 and 503 with `Retry-After` respect the server delay (two minutes by default for 429). These local intervals are precautions, not measured platform quotas. Use only for content you may access and save.

## Verification and maintenance

Run `go test ./...` and `go vet ./...`. To check for upstream changes without depending on a permanently live fixture, set `XHS_TEST_URL` to a known public share and run `go test -count=1 -run TestLiveShare`. A preview is not a pass. Check against a second fresh share before concluding the parser broke.

In a local macOS test, 20 recent note shares from public GitHub issues (excluding profiles) yielded 19, 19 and 16 structured notes over three runs. Median successful uncached reads took 596–617 ms; cached reads took 14–15 ms. The last run hit login redirects. This small repeated sample is not a service-level guarantee. Seven notes were checked against separate HTML captures for exact caption, title, author, ID and image count where applicable. Six signed long-link variants worked in the first two runs; stripping the query failed on all three notes. Older shares can fail even with a token.

### Investigating login redirects

On 2026-12-31, six previously working signed URLs failed in a row near the end of a burst. The unsigned controls still reported 300031. After a pause, the unmodified binary read previously failing notes with the same shares. At 08:52 UTC the site root redirected to /explore, not /login. One persistent failure differed: mobile HTTP 200 with empty note data, then a desktop login redirect, between two successful mobile reads. This is consistent with temporary anonymous-read limits *and* an isolated unavailable note, not evidence of a specific IP quota or token lifetime. A related [upstream observation](https://github.com/tamnd/xiaohongshu-cli/issues/10) concerns the feed, not a measured note quota. The CLI does not probe the homepage on every failure.

A paced cold replay of the same 20 shares returned 19 structured results (no previews or stale copies), including the final three missed previously. Successful caption lengths matched the earlier capture. Median continuous cold latency was 1.53 s including spacing; warm latency was 14 ms. Recovery time confounds the comparison. In a deterministic transport test, eight concurrent copies of one share plus its signed URL took two HTTP calls instead of 17. Killing a process during a lookup releases the OS lock; a two-minute precautionary pause from the lookup start remains. Linux and Windows builds are cross-compiled, not runtime-tested here.

## Implementation and license

Independent MIT implementation, no copied upstream code or bundled third-party libraries. Reference points:

- [XHS-Downloader](https://github.com/JoeanAmier/XHS-Downloader/tree/798efad) (GPL-3.0) and [xiaohongshu-post-analyzer](https://github.com/zhoulujue/xiaohongshu-post-analyzer/tree/adcbe07) (MIT): public page formats, share pointers and original media.
- [HIKARI](https://github.com/higashitaniyume/HIKARI_BOT_NEO/blob/main/docs/xiaohongshu-parser-principles.md), [defuddle #273](https://github.com/kepano/defuddle/issues/273), [xiaohongshu-cli](https://github.com/tamnd/xiaohongshu-cli): escaped query strings, exact note identity, refusal paths.
- [liuying-engine](https://github.com/Felix2yu/liuying-engine/commit/c3961ab), [goja parser](https://github.com/dop251/goja/tree/master/parser): quoted strings versus bare JavaScript literals. No page code is evaluated.
- [xhs-media-toolkit](https://github.com/sunlightcold/xhs-media-toolkit), [rednote-reader](https://github.com/yichao2022/rednote-reader): Live Photo streams, CDN alternatives and display versus original assets.
