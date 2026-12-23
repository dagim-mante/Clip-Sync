<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset=".github/assets/logo-dark.png">
    <source media="(prefers-color-scheme: light)" srcset=".github/assets/logo-light.png">
    <img src=".github/assets/logo-light.png" alt="ClipSync" width="340">
  </picture>
</p>

<p align="center"><b>Your clipboard, on every computer you use.</b></p>

ClipSync keeps a shared history of the text you copy and syncs it across your
Windows, macOS and Linux computers. Copy something on one machine, and it shows up
in the history on the others. Press a shortcut to pick any recent clip and put it
back on your clipboard.

<p align="center">
  <img src=".github/assets/clipsync-demo.gif" width="960" alt="A URL copied on Windows appears in the ClipSync popup on Ubuntu and is pasted there; then a command copied on Ubuntu appears live in the popup on Windows.">
  <br>
  <sub>Copy on Windows, paste on Ubuntu, and back. The popup is the real ClipSync UI with sample data.</sub>
</p>

The project has two parts:

- A small **desktop app**. It runs in the system tray, watches the clipboard and
  opens a history popup from a global shortcut.
- A **sync server**. It stores the clips of each account and hands every
  device the changes it hasn't seen yet.

## Contents

- [Features](#features)
- [Tech stack](#tech-stack)
- [Architecture](#architecture)
- [Repository layout](#repository-layout)
- [Requirements](#requirements)
- [Quickstart](#quickstart)
- [Configuration](#configuration)
- [Common commands](#common-commands)
- [Further documentation](#further-documentation)

## Features

- **Clipboard history on every device.** Text you copy is uploaded and appears on
  your other signed-in computers within a few seconds.
- **Popup from anywhere.** `Ctrl+Shift+V` (`⌘⇧V` on macOS) opens a searchable list
  of recent clips. Pick one to copy it to the clipboard, or delete it everywhere.
- **Runs in the background.** The app lives in the tray, and only one copy runs at
  a time. The tray menu shows the sync status and can pause syncing.
- **Devices.** See every computer signed in to your account, rename them, and sign
  out the ones you no longer use.
- **Private by default.**
  - Clip text is kept in memory on the client and is never written to disk or to
    logs.
  - The sign-in token is kept in the OS keychain.
  - Clips from other devices only replace your clipboard when you turn that on.
- **Light and dark themes**, following the system setting.

<p align="center">
  <img src=".github/assets/clipsync-features.gif" width="860" alt="Signing in to ClipSync, renaming this computer, removing an old device, changing the global shortcut to Ctrl+Alt+V, and switching to dark mode and back.">
  <br>
  <sub>Sign in, rename this computer, remove an old device, change the shortcut, and switch the theme.</sub>
</p>

## Tech stack

| Area | Technology |
| --- | --- |
| Language | Go 1.27 (one [Go workspace](go.work) with three modules) |
| Desktop app | [Wails v3](https://v3.wails.io/) (Go and the system webview) |
| Desktop UI | React 18, TypeScript, Vite, React Router, lucide-react icons |
| OS integration | Wails tray, global shortcuts and single instance; OS keychain via [go-keyring](https://github.com/zalando/go-keyring); GNOME keybindings on Wayland |
| HTTP API | [Echo v5](https://echo.labstack.com/), go-playground/validator |
| Auth | Argon2id password hashing, HS256 JWT access tokens, rotating refresh tokens |
| Database | PostgreSQL 17 via [pgx v5](https://github.com/jackc/pgx) |
| SQL and migrations | [sqlc](https://sqlc.dev/) (type-safe queries), [goose](https://github.com/pressly/goose) (migrations) |
| Tooling | Docker Compose (database), [air](https://github.com/air-verse/air) (server live reload), [Task](https://taskfile.dev/) (client builds), Make |

## Architecture

```mermaid
flowchart LR
    subgraph Desktop["Desktop app (one per computer)"]
        UI["React UI<br/>sign-in, devices, settings, popup"]
        Core["Go core<br/>session, sync engine,<br/>clipboard watcher, tray, shortcut"]
        UI <-->|Wails bindings and events| Core
        Core <--> OS["OS clipboard,<br/>keychain, tray"]
    end

    subgraph Server["Sync server"]
        API["Echo HTTP API<br/>/v1/auth, /v1/devices, /v1/clips"]
        DB[("PostgreSQL<br/>users, devices,<br/>refresh tokens, clips")]
        API --> DB
    end

    Core <-->|"HTTPS + JSON<br/>(shared/protocol types)"| API
```

The three Go modules are tied together by `go.work`:

| Module | What it is |
| --- | --- |
| [`client/`](client/README.md) | The Wails desktop app: Go core plus the React frontend. |
| [`server/`](server/README.md) | The HTTP API and the PostgreSQL schema. |
| [`shared/`](shared/README.md) | The request and response types both sides use, so they can't drift apart. |

### How a clip travels

1. **Copy.** The client reads the clipboard every 500 ms. New text goes into a
   small outbox and is sent with `POST /v1/clips`.
2. **Store.** The server stores the clip and gives it the next number from a
   database sequence (`seq`). The same text copied again keeps its row but gets a
   new `seq`, which moves it back to the top. Deleting a clip clears its text and
   also gets a new `seq`, so the deletion syncs like any other change.
3. **Sync.** Every 2 seconds, each device asks for changes after the highest `seq`
   it has seen (`GET /v1/clips/sync?after=…`). It applies new clips and deletions
   to its in-memory history.
4. **Pick.** In the popup you choose a clip and the client writes it to the
   clipboard. It remembers that it wrote that text, so the clip isn't uploaded
   again as a new copy.

### Sessions

Signing in creates or reuses a **device** for the computer and returns two tokens:

- An **access token**, a JWT that lasts 15 minutes by default.
- A **refresh token**, which lasts 30 days by default and is stored in the OS
  keychain.

The client refreshes the access token shortly before it expires. Each refresh
also returns a new refresh token. Removing a device on the Devices page revokes
its refresh tokens, so that device is signed out the next time it tries to
refresh.

The detailed design is in the module READMEs:

- Sync engine and app structure: [client](client/README.md)
- API, token scheme and database: [server](server/README.md)

## Repository layout

```
.
├── client/                 desktop app (Wails v3 + React), see client/README.md
├── server/                 sync server (Echo + PostgreSQL), see server/README.md
├── shared/                 wire types used by both, see shared/README.md
├── clipsync-collections/   API request collection (OpenCollection / Bruno)
├── go.work                 Go workspace: client, server, shared
├── Makefile                server, database and dev commands
└── .env.example            configuration template for server and client
```

## Requirements

**To run everything locally:**

| Tool | Version | Used for |
| --- | --- | --- |
| [Go](https://go.dev/dl/) | 1.27.4 or newer | all three modules |
| [Docker](https://docs.docker.com/get-docker/) with Compose | recent | the PostgreSQL database |
| [Node.js](https://nodejs.org/) with npm | 20 or newer | the desktop UI |
| [Wails v3 CLI](https://v3.wails.io/getting-started/installation/) | 3.0.0 | running and building the desktop app (includes Task as `wails3 task`) |
| [goose](https://github.com/pressly/goose) | v3 | database migrations |
| [air](https://github.com/air-verse/air) | any | server live reload (`make server/run`) |
| make | any | the root `Makefile`. On Windows, use Git Bash or WSL. |

**Only when you change SQL queries:** [sqlc](https://docs.sqlc.dev/en/latest/overview/install.html).

**Platform dependencies for the desktop app.** Run `wails3 doctor` to check them.

- **Windows:** the WebView2 runtime. It is preinstalled on Windows 10 and 11.
- **macOS:** the Xcode command line tools.
- **Linux:** a C compiler, plus the GTK 4 and WebKitGTK 6.0 development
  packages. On Ubuntu 24.04+ or Debian 13+ these are `libgtk-4-dev` and
  `libwebkitgtk-6.0-dev`.

Install the Go tools with:

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0
go install github.com/pressly/goose/v3/cmd/goose@latest
go install github.com/air-verse/air@latest
```

## Quickstart

All commands run from the repository root unless noted.

**1. Configure.** Copy the template and fill it in:

```sh
cp .env.example .env
```

A working local setup:

```dotenv
# Client: the server the desktop app talks to
CLIPSYNC_SERVER_URL=http://localhost:3000

# Server
HTTP_ADDR=:3000
JWT_SECRET=change-me-to-a-random-string-of-32-chars-or-more
ACCESS_TTL=15m
REFRESH_TTL=720h
DATABASE_URL=postgres://clipsync:clipsync@localhost:5433/clipsync?sslmode=disable

# Migrations (goose)
GOOSE_DRIVER=postgres
GOOSE_DBSTRING=postgres://clipsync:clipsync@localhost:5433/clipsync?sslmode=disable
GOOSE_MIGRATION_DIR=server/migrations

# The database container
POSTGRES_USER=clipsync
POSTGRES_PASSWORD=clipsync
POSTGRES_DB=clipsync
```

Generate a real secret with `openssl rand -base64 48`. The database container
listens on `localhost:5433`, so it won't clash with a local PostgreSQL on 5432.

**2. Start the database and create the tables:**

```sh
make server/compose-up
make server/migrate-up
```

**3. Run the server.** It reloads when Go files change:

```sh
make server/run
```

Check it with `curl http://localhost:3000/health`, which should return `{"status":"ok"}`.

**4. Run the desktop app** in a second terminal:

```sh
make client/dev          # or: cd client && wails3 dev
```

The sign-in window opens. Create an account, then copy some text and press
`Ctrl+Shift+V`. To see syncing, run the app on a second computer, or build it
(below) and sign in to the same account on another machine. Both must point
`CLIPSYNC_SERVER_URL` at the same server.

**5. Build the desktop app:**

```sh
cd client
wails3 build              # for this computer: bin/ClipSync(.exe)
wails3 build GOOS=linux   # Linux, cross-compiled in Docker (run `wails3 task setup:docker` once)
wails3 package            # installer: NSIS on Windows, .app on macOS, AppImage/deb/rpm on Linux
```

## Configuration

Everything is read from the environment, with the root `.env` as a fallback.

- **Server:** `make` exports the `.env` variables, and the server also loads
  `../.env` itself.
- **Client:** it looks for a `.env` next to its executable, then in the working
  directory and its parents.

| Variable | Used by | Default | Meaning |
| --- | --- | --- | --- |
| `CLIPSYNC_SERVER_URL` | client | none | Server address. `https://` is required except for `localhost`. |
| `HTTP_ADDR` | server | `:8080` | Address the API listens on. |
| `JWT_SECRET` | server | none | HMAC key for access tokens. At least 32 characters. |
| `ACCESS_TTL` | server | `15m` | Access-token lifetime (Go duration). |
| `REFRESH_TTL` | server | `720h` | Refresh-token lifetime (Go duration). |
| `DATABASE_URL` | server | none | PostgreSQL connection string. |
| `GOOSE_DRIVER`, `GOOSE_DBSTRING`, `GOOSE_MIGRATION_DIR` | goose | none | Migration settings. Use `postgres`, the same URL as `DATABASE_URL`, and `server/migrations`. |
| `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB` | Docker Compose | none | Credentials for the database container. |

## Common commands

| Command | What it does |
| --- | --- |
| `make server/compose-up` / `compose-down` | Start or stop the PostgreSQL container. |
| `make server/compose-psql` | Open `psql` in the database. |
| `make server/migrate-up` / `migrate-down` | Apply or roll back migrations. |
| `make server/migrate-create name=add_x` | Create a new SQL migration in `GOOSE_MIGRATION_DIR`. |
| `make server/sqlc` | Regenerate `server/internal/db` from `server/queries`. |
| `make server/run` | Run the server with live reload. |
| `make client/dev` | Run the desktop app in dev mode with frontend hot reload. |
| `go test ./client/... ./server/... ./shared/...` | Run all Go tests. |

## Further documentation

- **[Client](client/README.md):** how the desktop app is built. Covers the
  startup wiring, sync engine, session and token refresh, tray, shortcut
  (including GNOME on Wayland), frontend structure, builds and packaging.
- **[Server](server/README.md):** package structure, request pipeline, the full
  API reference, the auth and token design, the database schema and the sync
  model.
- **[Shared](shared/README.md):** the wire types, JSON conventions and how to
  change the protocol safely.
- **API collection:** `clipsync-collections/` holds ready-made requests for every
  route. Open it in [Bruno](https://www.usebruno.com/) or another
  OpenCollection client.
