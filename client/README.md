# ClipSync desktop client

The ClipSync desktop app syncs your text clipboard history across your
computers. It is a background app: it lives in the system tray, watches the
clipboard, and opens a small history popup from a global shortcut.

It is built with [Wails v3](https://v3.wails.io/): a Go core plus a React and
TypeScript UI rendered in the system webview (WebView2 on Windows, WKWebView on
macOS, WebKitGTK on Linux).

Back to the [project overview](../README.md). Requirements and the full
quickstart are there.

## Contents

- [Running it](#running-it)
- [Using it](#using-it)
- [Architecture](#architecture)
- [Package structure](#package-structure)
- [How sync works](#how-sync-works)
- [Session and tokens](#session-and-tokens)
- [Global shortcut](#global-shortcut)
- [Frontend](#frontend)
- [Building and packaging](#building-and-packaging)
- [Icons](#icons)
- [Development](#development)

## Running it

1. Start the server: `make server/compose-up`, `make server/migrate-up` and
   `make server/run` from the repository root.
2. Set the server address in the root `.env`:

   ```dotenv
   CLIPSYNC_SERVER_URL=http://localhost:3000
   ```

   - The client uses the first `.env` it finds: next to the executable, then
     in the working directory and its parents.
   - Variables already set in the environment win.
   - An address without a scheme gets `https://`.
   - Plain `http://` is only accepted for `localhost`.
3. From `client/`, run `wails3 dev` (or `make client/dev` from the root). It
   runs the Go app and serves the UI from Vite with hot reload.

## Using it

- **Tray icon:**
  - **Click** to open the clipboard popup, or the sign-in window when signed
    out.
  - **The menu** shows:
    - the sync status: *Synced just now*, *Syncing…*, *Offline, retrying*,
      *Paused* or *Signed out*. The tooltip says the same.
    - *Show clipboard* (*Sign in…* when signed out)
    - *Pause sync*
    - *Open ClipSync…*, for sign-in, devices and settings
    - *Quit ClipSync*
  - Closing a window only hides it. *Quit* is the only way to exit.
- **Shortcut:**
  - `Ctrl+Shift+V` (`⌘⇧V` on macOS) opens or closes the popup from any app.
  - Change it under Settings. If another app owns it, Settings says so and the
    tray keeps working.
  - See [Global shortcut](#global-shortcut) for Linux.
- **Popup:**
  - Type to search, and use `↑`/`↓` to select.
  - `Enter` or a click copies the clip to the clipboard.
  - `Shift+Del` or × deletes it on every device.
  - `Esc` closes it.
  - It does not paste for you.
- **Devices:** every computer signed in to your account. Rename them, or remove
  the ones you no longer use. A removed computer is signed out.
- **Settings:**
  - the shortcut
  - *Pause sync*, the same switch as in the tray
  - *Put clips from other devices on this clipboard*: off by default, so new
    clips from other devices only appear in the popup
  - the theme: system, light or dark

Only one copy of the app runs at a time. Launching it again shows the running
one.

## Architecture

```mermaid
flowchart TB
    subgraph Frontend["frontend/ (React, in the webview)"]
        Pages["pages: Login, Register,<br/>Devices, Settings, Popup"]
        FApi["src/api: the only callers<br/>of the generated bindings"]
        Pages --> FApi
    end

    subgraph Go["Go core"]
        Services["internal/services<br/>Auth, Devices, Clip, Settings"]
        Session["internal/session<br/>sign-in state, token refresh"]
        Engine["internal/syncer<br/>watcher + outbox + poller"]
        History["internal/history<br/>in-memory clips"]
        Shell["shell.go<br/>main + popup windows"]
        Tray["internal/tray"]
        Hotkeys["services.Hotkeys +<br/>internal/desktop"]
        API["internal/api, internal/clipsapi<br/>HTTP client"]
    end

    FApi <-->|"bindings (calls)<br/>events (auth, clips, engine, settings)"| Services
    Services --> Session & Engine & History & Shell
    Engine --> History
    Engine -->|reads and writes| Clipboard["OS clipboard"]
    Session --> Keychain["OS keychain"]
    Session & Engine --> API
    API -->|HTTPS| Server["ClipSync server"]
    Tray --> Shell
    Hotkeys --> Shell
```

### Startup (`main.go`)

`run()` wires everything together. The order matters:

1. **`application.New`** comes first. It takes the single-instance lock
   (`com.clipsync.app`).
   - A second launch hands its arguments to the running app and exits here,
     before reading any config.
   - The running app shows its main window, or toggles the popup when the
     arguments contain `--toggle-popup` (see [Global shortcut](#global-shortcut)).
   - On Linux, `desktop.Register` then installs the app's desktop entry and icon
     (see [Icons](#icons)).
2. **Config:**
   - `.env` and `CLIPSYNC_SERVER_URL`, which gives the API client
   - `settings.json` (device ID, last email, shortcut, paused, apply-remote)
3. **Core objects:** the session (with the keychain token store), the in-memory
   history, and the clips API with its 401 handling.
4. **Engine, windows, tray and services.** The Wails services are registered
   here so the frontend can call them.
5. **Event forwarding:**
   - History changes are coalesced through a one-slot channel and emitted as
     `clips:updated`.
   - Engine status goes to the frontend (`engine:status`) and the tray.
   - Session changes start or stop the engine. On sign-out they also clear the
     history.
   - The first time the session settles signed out, the main window opens, so a
     new user sees the sign-in screen and not only a tray icon.
6. **On `ApplicationStarted`:**
   - Bind the shortcut and start the tray.
   - Then **start the session**, which restores the stored sign-in.

   The session has to wait until here. Signing in starts the engine, and its
   clipboard reads go through the UI thread, which doesn't exist before
   `app.Run`.

### Windows (`shell.go`)

| Window | Size | Behaviour |
| --- | --- | --- |
| `main` | 1000×640 (min 760×560) | Sign-in and register, or Devices and Settings once signed in. |
| `popup` | 420×520, frameless, always on top | Clip history. Opening it asks the engine for an immediate sync. |

Both windows are created hidden when the app starts. Closing a window only
hides it. The app is a tray app: on macOS it uses the *accessory* activation
policy (no Dock icon), and on all platforms it keeps running with no windows
open.

## Package structure

```
main.go               startup wiring (see above)
shell.go              the two windows and when to show them
internal/
  api/                HTTP client for /v1: JSON, timeouts (15 s), typed errors
                      (auth and devices routes)
  clipsapi/           clip routes + 401 rules: refresh once and retry,
                      else end the session
  config/             .env loading, server-URL normalization, settings.json
                      (atomic writes)
  desktop/            Linux desktop integration: GNOME shortcut via gsettings,
                      .desktop entry + icon registration (no-ops elsewhere)
  history/            in-memory clip list, newest first, at most 200
  platform/           device name and OS reported at sign-in
  secrets/            refresh token in the OS keychain (service "ClipSync")
  services/           the Wails services bound to the frontend:
                        AuthService      sign in/up/out, session status
                        DevicesService   list, rename, remove devices
                        ClipService      history, copy to clipboard, delete
                        SettingsService  shortcut, pause, apply-remote
                      plus Hotkeys (binds the shortcut) and DeviceNames
                      (device-id → name cache for the popup)
  session/            sign-in state machine, tokens, background refresh loop
  syncer/             the sync engine: watcher loop, outbox and push
                      worker, poller
  tray/               tray icon, menu and status text
  watcher/            clipboard polling, the upload filter and the loop
                      breaker
frontend/             the React app (see Frontend)
build/                icons, platform metadata and the Taskfiles used by
                      wails3 build/package
```

The Go packages don't depend on Wails, except `services`, `tray` and the
wiring. The clipboard, the API and the token store are passed in as
interfaces, so the engine, session and services are tested with fakes.

## How sync works

**Reading the clipboard:**

- The clipboard is read every 500 ms. There is no cross-platform change event.
- Text that is empty, over 100 KB, not valid UTF-8, or contains NUL bytes is
  never uploaded. The server would reject it.
- Whatever is on the clipboard when you sign in is not uploaded.
- **Loop breaker:** text ClipSync writes itself is remembered and never pushed
  back. That covers picking a clip in the popup and a clip arriving from
  another device.

**Uploading (the outbox):**

- New text is queued, up to 50 clips. When the queue is full the oldest is
  dropped.
- One worker pushes the queue with `POST /v1/clips/`.
- Network and server errors are retried with backoff from 1 s to 30 s.
- Text the server rejects (4xx) is dropped.

**Downloading (the poller):**

- **First sync:** `GET /v1/clips/` loads the latest 100 clips and a cursor.
- **Then** every 2 s, and whenever the popup opens, the client calls
  `GET /v1/clips/sync?after=<cursor>`. It follows `hasMore` until it has caught
  up.
- **Overlap:** every poll re-reads the last 20 sequence numbers. A clip's `seq`
  is assigned before its transaction commits, so a smaller `seq` can become
  visible after a larger one. Re-reading a window catches those late commits.
  Clips are merged by ID, so a clip read twice is harmless.
- **Deletions** arrive as tombstones and are removed from the history.
- **Applying remote clips:** if *Put clips from other devices on this
  clipboard* is on, the newest clip from another device is written to the
  clipboard (marked as ours, so it isn't pushed back).
- **Errors** back off from 2 s to 30 s, and the tray and popup show *offline*.

**State:**

- **Paused:** nothing is uploaded or downloaded. Clips still queued when you
  pause are dropped, and copies made during the pause are not uploaded
  afterwards.
- **Session ended:** if the server rejects the session (device removed, token
  invalid), the app signs out, stops the engine and clears the history.
- **Privacy:** clip text is kept in memory only. It is never written to disk or
  to logs, which show only lengths and IDs.

## Session and tokens

`internal/session` owns the sign-in state:

| State | Meaning |
| --- | --- |
| `restoring` | Just started, checking the stored refresh token. |
| `logged_out` | No session. The main window shows the sign-in screen. |
| `logged_in` | A working session. The engine runs. |
| `offline` | A session is stored but the server can't be reached. It keeps retrying. |

- **Storage:**
  - The refresh token is in the OS keychain (`internal/secrets`, go-keyring):
    Credential Manager on Windows, Keychain on macOS, Secret Service on Linux.
  - The access token is in memory only.
- **Refresh:**
  - A background loop refreshes the access token 30 s before it expires.
  - Concurrent refreshes share one request (`singleflight`).
  - Failures retry with backoff from 1 s to 30 s.
- **401s:**
  - `token_expired` makes `clipsapi` refresh once and retry.
  - Any other 401, or a failed refresh, ends the session.
- **Device ID:** the device ID from the server is kept in `settings.json` and
  sent at the next sign-in, so signing in again reuses the same device entry.
- **Signing out** tells the server (`/v1/auth/logout`, 3 s timeout), then
  deletes the token from the keychain.

`settings.json` is in the user config directory: `%AppData%\ClipSync` on
Windows, `~/Library/Application Support/ClipSync` on macOS and
`~/.config/ClipSync` on Linux.

## Global shortcut

`services.Hotkeys` binds the shortcut chosen in Settings (default
`CmdOrCtrl+Shift+V`). Which mechanism it uses depends on the platform
(`desktop.Binder`):

- **Windows, macOS, Linux on X11, and KDE or other non-GNOME desktops:**
  Wails' global shortcut API.
- **GNOME on Wayland:**
  - Why it's different:
    - Wayland doesn't let apps grab keys.
    - GNOME only added the XDG GlobalShortcuts portal in version 48, and
      Ubuntu 24.04 ships 46.
  - Instead, ClipSync writes a **GNOME custom keybinding** with gsettings
    (`org.gnome.settings-daemon.plugins.media-keys`, at
    `…/custom-keybindings/clipsync/`).
  - The keybinding runs `ClipSync --toggle-popup` (the AppImage path when run
    from an AppImage).
  - That second process hands the flag to the running app through the
    single-instance lock and exits.
  - If ClipSync isn't running, the same command starts it and opens the popup
    once signed in.
  - A clash with another custom keybinding is reported in Settings.

Known Linux limits:

- `Ctrl+Shift+V` is also *paste* in GNOME Terminal.
- The GNOME keybinding stays after you uninstall the app. Remove it in
  Settings → Keyboard → Custom Shortcuts.
- On Wayland the popup can't position itself or force always-on-top.

## Frontend

```
frontend/
  index.html            sets data-theme before first paint (no flash)
  bindings/             generated by Wails from the Go services (do not edit)
  src/
    api/                the only files that import the bindings; typed wrappers
    context/            SessionContext (auth state from events), ThemeContext,
                        ToastContext
    pages/              Login, Register, Devices, Settings, Popup
    components/         AppShell (sidebar), AuthLayout, ClipItem, DeviceRow,
                        ShortcutRecorder, Switch, Toaster, …
    hooks/, utils/
    styles/             CSS custom properties per html[data-theme]
  design/               the exported Figma frames the UI is built from
```

- **Routing:** React Router with a `HashRouter`. Both windows load the same
  bundle, and the popup opens at `#/popup`.
- **Data flow:**
  - Pages call `src/api/*`, which calls the Go services.
  - Go pushes changes back as events: `auth:changed`, `clips:updated`,
    `engine:status` and `settings:changed`.
  - The frontend re-reads its data when an event arrives, instead of trusting
    the event's payload for lists.
- **Theme:**
  - *System* (the default) follows `prefers-color-scheme`; *Light* and *Dark*
    override it.
  - The choice is stored in `localStorage` (`clipsync:theme`) and shared
    between the two windows through the `storage` event.
- **Fonts and icons:** Inter and Outfit (self-hosted through `@fontsource`),
  and [lucide-react](https://lucide.dev/) icons.

## Building and packaging

All builds go through the Taskfiles in `build/`. `wails3 build` and
`wails3 package` run them. The output name is `ClipSync` (`APP_NAME` in
`Taskfile.yml`).

| Command (from `client/`) | Output |
| --- | --- |
| `wails3 build` | `bin/ClipSync.exe`, `bin/ClipSync.app` or `bin/ClipSync`, for this computer |
| `wails3 build GOOS=linux` | `bin/ClipSync` for Linux. Built in Docker when not on Linux; run `wails3 task setup:docker` once first. |
| `wails3 build GOOS=darwin` | macOS, cross-compiled in Docker (the same Docker image) |
| `wails3 package` | Windows: NSIS installer. macOS: `.app`. Linux: AppImage, `.deb`, `.rpm` and Arch packages. |

- **Builds run from both shells.** The cross-build tasks work from PowerShell
  and from Git Bash. File moves use PowerShell on Windows and `mkdir`/`mv`
  elsewhere.
- **Linux packages run on Linux.** The AppImage and `.deb`/`.rpm` tasks use
  Linux tools.
- **Linux runtime dependencies:** GTK 4 and WebKitGTK 6.0 (`libgtk-4-1`,
  `libwebkitgtk-6.0-4`). The `.deb`/`.rpm` packages declare them.
- **Product metadata** (name, `com.clipsync.app`, version, description,
  copyright) comes from `build/config.yml`. After changing it, regenerate the
  platform files:

  ```sh
  wails3 update build-assets -name ClipSync -binaryname ClipSync -config build/config.yml -dir build
  ```

  Check the diff before keeping the result. The generator overwrites the
  Windows, macOS and Linux metadata files.

## Icons

| File | Used for |
| --- | --- |
| `build/appicon.svg` → `build/appicon.png` | The source of the app icon (1024×1024). The PNG is also embedded in the binary. |
| `build/windows/icon.ico`, `build/darwin/icons.icns` | Generated from the PNG with `wails3 generate icons`. |
| `build/appicon.icon/` | The macOS Icon Composer source. `build/darwin/Assets.car` is compiled from it, which needs a Mac (`actool`). |
| `internal/tray/icons/` | Tray glyphs, about 64×64 PNG: `tray-light.png` (dark glyph, for light panels), `tray-dark.png` (light glyph, for dark panels), `tray-template.png` (black, the macOS template). macOS uses the template; Linux always uses the light glyph; Windows switches with the theme. |

**On Linux** the window icon doesn't come from the binary. GTK 4 has no API
for it, so the dock or taskbar takes the icon from the `.desktop` entry whose
name matches the app ID.

- The app sets its ID to `com.clipsync.app`.
- On each start, `desktop.Register` writes
  `~/.local/share/applications/com.clipsync.app.desktop` and its icon. It
  rewrites them only when something changed, such as the binary being moved.
- It skips this when a package already installed the entry, and it never
  overwrites an entry you wrote yourself.
- The packaged entry is `build/linux/com.clipsync.app.desktop`.

## Development

| Task | Command (from `client/`) |
| --- | --- |
| Go tests | `go test ./internal/...`. They use fakes for the clipboard, the API and the keychain, with no Wails or display needed. Add `-race` if you have a C compiler (it needs cgo). |
| Linux-only tests on another OS | `GOOS=linux go vet ./internal/desktop`, or run `go test` in the `wails-cross` Docker image. |
| Frontend checks | `cd frontend && npx tsc --noEmit && npm run build` |
| Regenerate bindings after changing a service | `wails3 generate bindings -clean=true -ts -i` |
| Rebuild icons after editing `build/appicon.png` | `wails3 generate icons -input build/appicon.png -windowsfilename build/windows/icon.ico -macfilename build/darwin/icons.icns` |
