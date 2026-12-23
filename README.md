# webd

> **Windows:** open [webd-setup.exe](https://github.com/Brenollab/webd/releases/latest/download/webd-setup.exe) once. It installs
> everything in `C:\Users\<you>\AppData\Local\Programs\webd`. webd has no icon or window of its own: open
> **cmd** and type `webd`.

**A lightweight video, audio, subtitle and image downloader for the terminal, written in Go.**
One 8 MB executable: no Python, no Node, no admin. Paste a link, pick a format, done.
Runs on **Windows** and **Linux (Arch, Debian/Ubuntu)**, in English or Portuguese.

![webd: paste a link, pick mp3, and the song is in your Downloads folder](docs/demo.gif)

| pick a quality and a format | subtitles, transcripts, covers… |
|---|---|
| ![video formats](docs/video.png) | ![extras](docs/extras.png) |
| **several at once** | **settings** |
| ![several downloads](docs/varios.png) | ![settings](docs/ajustes.png) |

- **1800+ sites** through [yt-dlp](https://github.com/yt-dlp/yt-dlp): YouTube, X, Instagram, TikTok, SoundCloud…
- **13 video and 19 audio formats**, plus subtitles, transcripts, thumbnails, comments and image galleries.
- **Up to three downloads at once**, each with its own format and file name.
- **Shows the video size before you download**, by resolution and format (except formats that need re-encoding, like wmv and gif).
- **Records live streams:** Esc stops the recording and keeps the file.
- **Just a part of a video** (`1:20-2:45`), or just some videos of a playlist. Run the same playlist again and it only gets what's new.
- **Fetches its own tools** (yt-dlp, ffmpeg, gallery-dl, deno) and checks each one's SHA-256.
- **Leaves nothing behind:** one folder, nothing running in the background, a clean uninstall.

> **webd does not break DRM.** It never decrypts, unlocks or records DRM-protected content. For Spotify links, it reads only the
> song info (name, artist, length) and looks for the same song on open sites, YouTube and SoundCloud. Not found there,
> not downloaded.

## Install

**Windows:** download [webd-setup.exe](https://github.com/Brenollab/webd/releases/latest/download/webd-setup.exe)
and open it (no admin). It installs webd and its tools (yt-dlp, ffmpeg, gallery-dl, deno; about 500 MB)
in `%LOCALAPPDATA%\Programs\webd`. Then open a **new** cmd or PowerShell and type `webd`.

The exe isn't signed, so Windows SmartScreen may warn about it. The release page shows its SHA-256.

The same thing in one line, from PowerShell:

```powershell
irm https://raw.githubusercontent.com/Brenollab/webd/main/install.ps1 | iex
```

**Linux** (Arch, Debian, Ubuntu and derivatives, x86_64, no sudo), in `~/Downloads/webd`:

```sh
curl -fsSL https://raw.githubusercontent.com/Brenollab/webd/main/install.sh | sh
```

Everything stays in that one folder: the program, its tools, settings, history and caches. Closing
the window stops everything webd started.

**Update:** run the installer again. Tools, settings and history are kept.

**Uninstall** removes that folder and the PATH entry; your downloads stay. On Windows: Settings › Apps ›
webd › Uninstall. On Linux:

```sh
sh ~/Downloads/webd/install.sh --uninstall
```

On Linux, install `wl-clipboard` or `xclip` to paste from the clipboard.

## Use

`webd` on its own opens the screen above. Almost everything works with the mouse (buttons, tabs, and the
shortcuts at the bottom) or with the keys: `^p` settings, `^l` language, `↑` history, `Backspace` held down clears the link. To select text on that screen, hold Shift while dragging.

On the format list, a click selects and a double click downloads (you can turn that off in the
settings). The rows under it are the container (mp4, mkv, webm…, or `Tab` / `Shift+Tab`) and `n` renames
the file. `converts: slow` marks the ones ffmpeg has to redo, so their size is only known at the end.

The last row is the audio quality, for music and for the sound of a video: click `320`, `192`,
`128`… (or press `q`) and every predicted size changes with it. `original` is what the site has: asking
for more than that makes a bigger file, not a better one.

The format screen opens on what the link is: a song on audio (mp3), a video on video (mp4), photos on the gallery.
What needs a tool you removed (ffmpeg, gallery-dl…) is red: pick it and webd offers to install the tool, then goes on with the download.
While something downloads, Enter adds another link: three run at once and the rest wait in line.
Click one to select it, `x` cancels the selected one, `Esc` cancels them all. A file with the same name is never lost: the new one gets a `(2)`.

### Spotify

Paste a song, album, artist or playlist link: the whole list downloads at once, into a folder with its name. webd does not
touch Spotify's audio, which is locked. It reads the name, artist and length on the public page and looks for the same
recording on YouTube, then SoundCloud (2 seconds of tolerance; covers, remixes and live versions are refused). What isn't
surely the same song is listed at the end instead of downloaded, and `t` retries only the missing ones. Sending the list
again gets only what is new.

**Liked songs:** press `^s`. They are private, so Spotify asks you to sign in, and that needs a Premium account. The first time:

1. On [Spotify's developer site](https://developer.spotify.com/dashboard), create an app. In Redirect URIs put
   `http://127.0.0.1:43821/callback`, check Web API and save.
2. Paste the app's Client ID in webd, press `Enter` and accept in the browser.

Your password stays on Spotify's site. webd only gets permission to read your liked songs, and keeps it on your computer in
`spotify.login`: encrypted by Windows, readable only by your user on Linux. It goes to nobody but Spotify. To sign out:
`^p`, audio, "Spotify account". You can also remove the app in your [Spotify account](https://www.spotify.com/account/apps/).

Limits: Spotify's page shows the first 100 songs of a playlist, private playlists don't open, the sign-in lasts 180 days, and
YouTube may stop answering for a while after many songs.

```
webd LINK                     best video (mp4)
webd LINK mp3 320k            format by words
webd LINK1 LINK2 -j 2         two at once
webd LINK -o D:\Music flac    another folder, this time only
webd LINK 1:20-2:45           just that part (also 1:20- or -0:30)
webd LINK mp3 1-5,8           those videos of a playlist
webd LINK -c cookies.txt      with a sign-in exported from your browser
webd LINK -F                  formats the site offers
webd formats                  every format word
webd tools                    versions of yt-dlp, ffmpeg, gallery-dl and deno
webd update | uninstall       those tools only, not webd itself
webd path                     put webd on PATH (Windows)
```

| kind | words |
|---|---|
| video | `4k` `1080` `720` … · `mp4` `mkv` `webm` `mov` `gif` … · `av1` `h264` `60fps` |
| audio | `mp3` `m4a` `opus` `ogg` `flac` `wav` … · `320k` `128k` · `audio` (original) · `1080 mp4 128k` for a video's sound |
| text | `transcript [txt\|md\|json]` · `subs [srt\|vtt]` · `info` `description` `comments` |
| image | `thumb [jpg\|png]` · `gallery [zip\|cbz]` (photos and albums, via gallery-dl) |
| extras | `playlist` `+subs` `+thumb` `nosponsor` · `chrome` `firefox`… use your browser login |

Words combine (`4k av1 60fps`, `mp3 320k +thumb`, `transcript txt 720`), and a typo gets a
suggestion (`mp33` → `mp3`). Portuguese words work too.

Settings (`^p`): a double click (or Enter) changes the selected row.

| tab | what it has |
|---|---|
| general | folder, files with the same name, which tab opens first (by the link, video or audio), skip the format screen, sound and folder when done, history, new version notice |
| video | default format and quality, subtitles and their language, chapters, sponsor segments |
| audio | default format and kbps, cover and tags |
| network | downloads at the same time, parallel fragments, speed limit, sign in via browser or cookies.txt |
| language, tools | English or Portuguese; install, update or uninstall each tool |

Settings live in a plain `config.json` you can also edit by hand. An invalid value falls back to the
default.

## Good to know

- **`webd` works in PowerShell but not in cmd?** The Windows PATH probably has a stray `"`: cmd ignores
  every folder after it. Run `webd path` in PowerShell and it names the broken entry.
- **New versions:** when it opens, webd asks GitHub for the latest version number and only tells you. Turn it off in settings, general.
- **DRM services don't work** (Netflix, Prime Video): the content is encrypted, and webd doesn't break that. For Spotify links it
  only looks for the same song on other sites.
- If `yt-dlp.exe` vanishes right after download, Windows Defender removed it (a known false
  positive). Add the `bin` folder to its exclusions.
- **Reddit** works without signing in: videos, pictures and galleries. Adult posts need your browser login, and
  for a gallery paste the full link, not the short one (`redd.it`, `/s/`).
- **Browser login on Windows:** use Firefox. Chrome, Edge, Brave and Opera lock their cookies, so webd can't read them.
  A `cookies.txt` exported from any browser (Netscape format) works too. It holds your sign-in: never share that file.
- **Cutting a part** keeps the original quality in mp4. webm may start a few seconds early, and embedded subtitles are left out.
- Links that failed or didn't finish are listed in `webd.log`, in webd's folder.

## Build

With Go 1.27+, in the `go` folder:

```powershell
go build -trimpath -ldflags "-s -w" -o webd.exe .
$env:CGO_ENABLED=0; $env:GOOS="linux"; go build -trimpath -ldflags "-s -w" -o webd-linux .
```

`go test .` runs the unit tests. Internals, security notes and the other tests are in
[go/NOTES.md](go/NOTES.md).

## License and use

The look (layout and a few labels) is inspired by [yoinks](https://github.com/pablostanley/yoinks), by Pablo Stanley, which is
free to use under the MIT license. webd is a separate project with its own code, not affiliated with yoinks or endorsed by it.
It isn't affiliated with Spotify, YouTube or any other site either.

Only download what you have the right to: your own content, free content, or with the
publisher's permission.
