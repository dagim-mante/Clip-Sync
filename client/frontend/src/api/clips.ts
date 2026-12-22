export {
  ClipService,
  type ClipView,
  type ClipList,
  type ClipActionResult,
} from "../../bindings/github.com/dagim-mante/Clip-Sync/client/internal/services";

/** Emitted by the Go side (main.go) whenever the clipboard history changes. */
export const CLIPS_UPDATED = "clips:updated";
