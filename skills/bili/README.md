# bili

Read-only Bilibili CLI for AI agents. It helps an agent understand a video through its subtitles, then selected frames or audio. One Go binary, no background service.

Unofficial and not affiliated with Bilibili. It is for personal reading at a human pace, not bulk collection. You are responsible for following Bilibili's terms and the rights of video creators.

## Install and use

macOS or Linux, Go 1.27+. Subtitles need Chrome. Media options need `yt-dlp` and `ffmpeg`.

```sh
go install github.com/n0ctx/skills/skills/bili@latest
bili login                                   # once, in the official window; also status, logout
bili search '杭州咖啡' --limit 5              # --sort latest|plays, --md
bili 'BV…, link or share text'               # subtitles, chapters, details; --part N, --lang, --md, --refresh
bili batch 'VIDEO' 'VIDEO'                   # 2-10 videos
bili 'VIDEO' --at 12:30,15:00                # frames at exact times
bili 'VIDEO' --frames 4 --audio --out DIR    # or --download
```

Put Go's bin directory (normally `~/go/bin`) on the agent's PATH. The [Skill](SKILL.md) installs separately; see the [repository README](../../README.md#install).

- Transcripts over 6,000 characters go to a file in the cache directory, kept for a day.
- Frames are read by seeking in the remote stream, without downloading the whole video.
- Bilibili pads search with loose matches, even for nonsense keywords. Check titles before trusting a result.
- Series, courses and live rooms are unsupported. Media from paid videos is refused.
- Errors are JSON on stderr with a `code`. HTTP 403, 412 or 429 on any path, or a risk-control code, pauses all requests for 10 minutes. Do not work around it.
- Pages are cached for 10 minutes in the OS cache directory under `bili`.

## Over SSH

Subtitles and sign-in need the computer's own desktop session. Over SSH the macOS keychain is usually locked, and Chrome then deletes cookies it cannot decrypt, which loses the sign-in. `bili` checks the keychain first and leaves the session alone. Search, details and media still work.

## How subtitles are read

Bilibili lists subtitles only for signed-in users. `bili` opens the video page in its own headless Chrome profile (OS config directory, `bili/chrome`), takes the subtitle list the page receives, checks that it belongs to the requested video and part, and reads the address the site supplied. It does not export cookies or sign requests. Downloads and frames go through yt-dlp, signed out; yt-dlp handles its own requests.

Opening a page normally adds the video to the account's watch history. `bili` blocks those reports and the video stream.

On 2027-01-02, 6 videos were loaded 23 times this way: every load succeeded and repeats were identical. Subtitle text matched 7 of 7 sampled frames.

## Test

`go vet ./... && go test ./...` runs offline. The browser test uses local Chrome against a fake site.

## License

MIT. Browser control uses [chromedp](https://github.com/chromedp/chromedp); search results are parsed with [goja](https://github.com/dop251/goja).
