# ClipSync shared protocol

`github.com/dagim-mante/Clip-Sync/shared` holds the wire contract between the
desktop client and the server: the Go structs that every request and response
body is encoded from and decoded into. Both modules import it through the
workspace (`go.work`), so a field renamed here breaks the build on both sides
instead of failing at runtime.

The module has no dependencies other than the standard library. It contains
types and `validate` tags only, with no logic.

Back to the [project overview](../README.md). See also the
[server API reference](../server/README.md#api-reference) and the
[client](../client/README.md).

## Package `protocol`

| File | Types | Used by |
| --- | --- | --- |
| `auth.go` | `RegisterReq`, `LoginReq`, `RefreshReq`, `LogOutReq`, `AuthResp`, `MeResp`, `User` | `/v1/auth/*`, `/v1/me` |
| `devices.go` | `Device`, `UpdateDeviceReq`, `UpdateDeviceResp` | `/v1/devices/*` |
| `clips.go` | `Clip`, `CreateClipReq`, `HistoryResp`, `SyncResp` | `/v1/clips/*` |
| `errors.go` | `APIError` | every error response |

### Validation tags

The `validate:"…"` tags are read by the server
([go-playground/validator](https://github.com/go-playground/validator), through
`server/internal/httpx`). They are the single source of the input rules:

| Type | Field rules |
| --- | --- |
| `RegisterReq` | `name` required, ≤100 · `email` required, valid, ≤254 · `password` 10–128 · `deviceName` ≤100 · `platform` empty or `windows`/`macos`/`linux` |
| `LoginReq` | `email` required, valid, ≤254 · `password` required, ≤128 (no minimum, so a stricter policy later can't lock out existing users) · `deviceName` ≤100 · `platform` as above · `deviceId` empty or a UUID |
| `RefreshReq`, `LogOutReq` | `refresh_token` required, ≤200 |
| `UpdateDeviceReq` | `deviceName` required, ≤100 · `platform` as above |
| `CreateClipReq` | `kind` required, `text` · `content` required |

Some rules aren't expressible as tags, and the server services check them in
code:

- clip content ≤100 KB, valid UTF-8, no NUL bytes
- email normalization (trimmed, lowercased)

The client checks the clip content rules before uploading, so it never sends
text the server would reject.

### JSON conventions

The field names are part of the protocol. Change them only together with both
sides.

- **Naming is mostly camelCase.** For example `deviceId`, `accessToken` and
  `hasMore`. Three places are snake_case:
  - `RefreshReq` and `LogOutReq` use `refresh_token`.
  - `Device` uses `user_id`, `created_at` and `last_seen_at`.
  - `Clip.DeleteAt` is serialized as `deletedAt`.
- **Times** are `time.Time`, which encodes as RFC 3339 with a time zone.
- **Optional times** are pointers: `Device.LastSeenAt` is `null` for a device
  that hasn't been seen, and `Clip.DeleteAt` is left out on live clips.
- **IDs** are UUID strings. `seq` and `cursor` are 64-bit integers.
- **`APIError.Fields`** is left out unless validation failed. It maps a JSON
  field name to a message.

## Changing the protocol

1. **Edit the struct here** and run `go build ./...` from the repository root. The
   workspace builds the client and the server, and the compiler points at
   everything that needs updating.
2. **Server:** update the handlers and services that fill or read the type.
   Update the validation messages in `server/internal/httpx/validator.go` if you
   use a new tag.
3. **Client:**
   - Update `client/internal/api` and `client/internal/clipsapi`.
   - If the type reaches the UI through a Wails service, regenerate the bindings
     (`wails3 generate bindings -clean=true -ts -i`, from `client/`) and update
     `client/frontend/src/api`.
4. **Stay compatible.** Installed clients don't update together with the server.
   - Prefer adding optional fields over renaming or removing them.
   - A new required field breaks old clients until they update.
