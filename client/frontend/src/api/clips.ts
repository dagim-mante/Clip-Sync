export {
  ClipService,
  type ClipView,
  type ClipList,
  type ClipActionResult,
} from "../../bindings/github.com/dagim-mante/Clip-Sync/client/internal/services";
export {
  State as EngineState,
  type Status as EngineStatus,
} from "../../bindings/github.com/dagim-mante/Clip-Sync/client/internal/syncer";

/** Emitted by the Go side (main.go) whenever the clipboard history changes. */
export const CLIPS_UPDATED = "clips:updated";

/** Emitted by the Go side (main.go) when the sync engine's state changes. Payload: EngineStatus. */
export const ENGINE_STATUS = "engine:status";
