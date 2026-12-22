export {
  SettingsService,
  type SettingsView,
  type SettingsResult,
} from "../../bindings/github.com/dagim-mante/Clip-Sync/client/internal/services";

/** Emitted by the Go side (main.go) after any settings change, e.g. from the tray. Payload: SettingsView. */
export const SETTINGS_CHANGED = "settings:changed";
