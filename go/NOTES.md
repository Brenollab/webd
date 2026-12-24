# webd internals

webd 2.0 is a Go rewrite of an earlier Python version, with the same features.

## Why Go

- **One file, no runtime.** One 8 MB executable, and it is its own installer. Tested on a
  clean Windows (Windows Sandbox) and on clean Debian and Arch (GitHub Actions).
- **Starts fast:** ~0.19 s vs ~0.6 s for the Python version (`webd --version`).
- Download speed is the same: the work is still done by `yt-dlp`, `ffmpeg` and `gallery-dl`.
  What got faster is everything around them (startup, drawing, keys).
- HTTPS uses the OS certificate store, so a fresh Windows needs no extra fallback.

## Security: what it can and can't touch

- **Nothing keeps running.** No service, no scheduled task, no autostart. Child processes
  (yt-dlp, ffmpeg, gallery-dl, deno) live in a Windows Job Object, or a process group on
  Linux, and die with webd, even when the window is closed or webd crashes. Only the file
  manager ("open folder") and the text editor ("edit settings") are left open on purpose.
- **Verified tools.** Every tool download is checked against the SHA-256 that GitHub publishes
  for that release file. A mismatch deletes the file and installs nothing.
- **Where it writes:** only its own folder (`bin`, `cache`, `config.json`, `historico.json`, `baixados.json`,
  `webd.log`, `spotify.login`) and the chosen download folder.
- **System folders are refused** as the download folder: drive root, Windows, Program Files,
  ProgramData, and `/`, `/etc`, `/usr` and friends on Linux. This applies in the UI, with
  `-o`, and in a hand-edited `config.json` (which falls back to Downloads).
- **What it deletes:** only what it created: the `.part` files of a cancelled download, the
  original after a conversion, `.json3` captions after they become text, its temp files.
  `webd uninstall` removes only the tools it downloaded into `bin`.
- **Registry (Windows):** writes only the user's PATH variable and webd's entry in the Apps list; reads the machine's PATH to warn about
  a stray quote. No admin.
- **Uninstall** (Windows) deletes only the folder the setup registered in the Apps list, after asking.
  On Linux, `install.sh` deletes the folder only if it contains webd itself and isn't a git clone.
- **Network:** GitHub (tools) and the sites of the links you paste. For Spotify links, also YouTube and SoundCloud. No telemetry.
- **Liked songs, by file:** read from the copy of your data that Spotify gives you (`YourLibrary.json`, loose or in the zip). webd reads
  only that file and keeps only its path.
- **Liked songs, by sign-in:** Spotify's own login with PKCE, so there is no password or secret in webd.
  The only permission asked is `user-library-read`. The answer comes to `127.0.0.1`, on a port open only while waiting, and
  is refused without the random `state` webd made. The renewal key is in `spotify.login` (DPAPI on Windows, mode 0600 on
  Linux); the access token stays in memory. Neither goes to the log, the settings or the tools' command lines.

## How it works

- `formatos.go`: format words become a `Spec` (`montar`), and the `Spec` becomes the
  yt-dlp command line (`cmdYtdlp`).
- `tela.go`: `App` holds the state; a `sync.Mutex` guards everything the download goroutines
  touch. `desenhar` rewrites only the rows that changed. `loopTela` draws, waits for keys and dispatches them; tests swap the keyboard for a
  key list.
- `gravar.go`: lives. ffmpeg writes them as MPEG-TS, so the half-written file of a stopped live is remuxed (or, with the window closing, just renamed to `.ts`).
- `lista.go`: which videos of a playlist, the ones already downloaded (`baixados.json`), and the sign-in options.
- `tela_escolhas.go`: the screens for a part and for picking videos, and the new version notice.
- `reddit.go`: reads Reddit posts through the page Reddit offers for embedding (`embed.reddit.com`), the only one open without a sign-in.
- `spotify.go`: reads Spotify links and finds the same recording elsewhere. `spotify_curtidas.go`: the liked songs screen and the file.
  `spotify_conta.go`: the sign-in. The file has no lengths:
  `tempoProvavel` takes the one the search results agree on (37 of 42 songs right on 2026-12-23, 2 not found).
- `audio.go`: the audio qualities on screen and the size prediction, from bitrates measured with ffmpeg.
- `setup_windows.go`: the release's `webd-setup.exe` is `webd.exe` under another name. With "setup" in
  its name (or run as `webd setup`) it copies itself, downloads the tools, sets PATH and registers the app.
- `tela_ferramentas.go`: the tools screen. `instalar` writes its messages to `SAIDA`, which the screen
  swaps to show them in the tool's row; `DELE` lists the only files each uninstall may delete.
- Each link is a `tarefa` with its own goroutine; `downloads_juntos` run at once. Half-written files stay in
  `cache/parcial/<hash>`, so canceling one download never touches another's. A single download is also
  finished there and only then moved (`entregar`): yt-dlp takes an older file with the same name, in
  another quality or from another video, as already downloaded. Leftovers older than a week are deleted.
- `resolucoes` mirrors what `seletor` and `ordem` make yt-dlp pick, so the size on screen is the size of
  that stream. Change one, change the other. `-S res:N` counts the shorter side: 1080 works for vertical video.
- Keys: `golang.org/x/term` puts the console in raw mode with VT input (arrows arrive as
  `\x1b[A`, Ctrl+C as `\x03`); `separar()` turns that into keys. Bracketed paste keeps a
  multi-link paste whole. Mouse clicks arrive as SGR sequences (`\x1b[<0;x;yM`) and hit the
  areas `desenhar` records (buttons, tabs, rows and shortcuts), handled by `clique`; on Windows quick edit is off while webd runs, or the console
  keeps clicks for text selection.
- Windows: the window close arrives as SIGTERM, which leaves time to write `webd.log`.
- `config.json` is read by reflection: a missing key or invalid value falls back to the default.

## Tests

- `go test -tags rede -run TestFuncoesReal .`: description, comments, chapters, captions and transcripts on real sites.
- `go test .`: formats, settings, log, keys, transcripts, SHA-256 check, size prediction, clicks and the
  width of every screen (offline, ~2 s).
- `go test -tags rede -run TestTelaReal -v`: the full-screen UI with scripted keys and real
  downloads (ogg, `link wma`, gallery, cancel, error, settings, language, quit mid-download), ~30 s.
  `WEBD_PRINTS=<dir>` also saves the styled frames used for the README screenshots.
- `go test -tags rede -run TestFerramentasReal -v`: installs and uninstalls a real tool in a scratch folder.
- `go test -tags console -run TestConsole -v` (Windows): runs the real `webd.exe` in a console,
  types with real key events, reads the screen and closes the window mid-download, ~12 s.
- `.github/workflows/linux.yml`: install, use and uninstall on clean Debian and Arch.
