# ClipSync desktop client

ClipSync syncs your text clipboard history across your computers. The client
is a background app: it lives in the system tray, watches the clipboard, and
opens a small history popup from a global shortcut.

Built with [Wails v3](https://v3.wails.io/) (Go) and React + TypeScript.

## Running it

1. Start the server (see the repository root `Makefile`: `make server/compose-up`,
   `make server/migrate-up`, `make server/run`).
2. Set the server address in the repository root `.env`:

   ```
   CLIPSYNC_SERVER_URL=http://localhost:3000
   ```

   The client reads the first `.env` it finds next to the executable, then in
   the working directory and its parents. Variables already set in the
   environment win. Plain `http://` is only accepted for localhost.
3. From `client/`: `wails3 dev` (or `make client/dev` from the root).

Build a release with `wails3 build`; the binary lands in `client/bin/`.

## Using it

- **Tray icon:** click to open the clipboard popup (or the sign-in window when
  signed out). The menu shows the sync status (*Synced just now*, *Syncing…*,
  *Offline, retrying*, *Paused*, *Signed out*; the tooltip says the same),
  then *Show clipboard* (*Sign in…* when signed out), *Pause sync*,
  *Open ClipSync…* (sign-in, devices, settings) and *Quit ClipSync*. Closing a
  window only hides it; *Quit* is the only way to exit.
- **Shortcut:** `Ctrl+Shift+V` (`⌘⇧V` on macOS) opens or closes the popup from
  any app. Change it under Settings. If another app owns it, Settings says so
  and the tray keeps working. On Linux/Wayland the desktop portal decides
  which keys are allowed.
- **Popup:** type to search, `↑`/`↓` to select, `Enter` (or click) to copy the
  clip to the clipboard, `Shift+Del` (or ×) to delete it on every device,
  `Esc` to close. It does not paste for you.
- **Settings:** the shortcut, *Pause sync* (the same switch as in the tray), and
  *Put clips from other devices on this clipboard* (off by default: new clips
  from other devices then only appear in the popup).

Only one copy of the app runs at a time; launching it again shows the
running one.

## How sync works

- The clipboard is read every 500 ms (there is no change event). New text is
  queued (up to 50 clips; the oldest is dropped when full) and pushed by one
  worker. Network and server errors are retried with backoff (1 s → 30 s);
  text the server rejects is dropped.
- Text that is empty, over 100 KB, not valid UTF-8, or contains NUL bytes is
  never uploaded. Whatever is on the clipboard when you sign in is not uploaded.
- Text ClipSync itself writes (picking a clip, or a clip arriving from another
  device) is never pushed back.
- Every 2 s (and whenever the popup opens) the client asks the server for
  changes since its cursor, re-reading the last 20 sequence numbers to catch
  late commits. Deletions from other devices are applied. Errors back off
  2 s → 30 s and the tray and popup show *offline*.
- While paused, nothing is uploaded or downloaded; copies made during the
  pause are not uploaded afterwards.
- If the server rejects the session (device removed, token invalid) the app
  signs out and stops syncing.
- Clip text is kept in memory only. It is never written to disk or to logs
  (logs show lengths and ids).

## Layout

```
main.go             wiring: config, session, engine, services, windows, tray
shell.go            the two windows (main, popup) and when to show them
internal/
  api/              HTTP client, errors (auth and devices routes)
  clipsapi/         clip routes + 401 handling (refresh once, else sign out)
  config/           .env loading, server URL, settings.json
  history/          in-memory clip list (newest first)
  platform/         device name and OS for sign-in
  secrets/          refresh token in the OS keychain
  services/         Wails services bound to the frontend (Auth, Devices,
                    Clip, Settings) and their helpers
  session/          sign-in state, tokens, refresh loop
  syncer/           the sync engine: watcher, outbox, poller
  tray/             tray icon and menu
  watcher/          clipboard polling and the loop breaker
frontend/src/
  api/              the only files that import the generated Go bindings
  pages/            Login, Register, Devices, Settings, Popup
  components/ ...
```

Settings live in `settings.json` in the user config directory
(`%AppData%\ClipSync` on Windows); the refresh token is in the OS keychain.

## Tray icons

`internal/tray/icons/` holds generated placeholders. Replace them with the
real artwork, same names, PNG, about 64×64:

- `tray-light.png`: dark glyph for light taskbars and menu bars
- `tray-dark.png`: light glyph for dark ones
- `tray-template.png`: black glyph with transparency (macOS template image)

## Development

- Go tests (fakes for the clipboard and the API, no Wails needed):
  `go test ./internal/...` (add `-race` if you have a C compiler; it needs cgo).
- Frontend checks: `cd frontend && npx tsc --noEmit && npm run build`.
- After changing a bound service, regenerate the bindings the way the
  Taskfile does: `wails3 generate bindings -clean=true -ts -i`.
