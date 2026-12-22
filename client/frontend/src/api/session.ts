export { State, type Status } from "../../bindings/github.com/dagim-mante/Clip-Sync/client/internal/session";

/** Emitted by the Go side (main.go) whenever the session changes. Payload: Status. */
export const AUTH_CHANGED = "auth:changed";

/** Emitted by the Go side (shell.go) each time the popup window is shown. */
export const POPUP_SHOWN = "popup:shown";

/** Status.reason when the server rejected the session (session.ReasonSessionExpired). */
export const REASON_SESSION_EXPIRED = "session_expired";
