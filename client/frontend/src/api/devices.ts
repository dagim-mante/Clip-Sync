export {
  DevicesService,
  type DevicesResult,
  type DeviceResult,
  type UpdateDeviceInput,
} from "../../bindings/github.com/dagim-mante/Clip-Sync/client/internal/services";
export type { Device } from "../../bindings/github.com/dagim-mante/Clip-Sync/shared/protocol";

/** Platforms the server accepts; "" means unknown. */
export const PLATFORM_OPTIONS = [
  { value: "windows", label: "Windows" },
  { value: "macos", label: "macOS" },
  { value: "linux", label: "Linux" },
  { value: "", label: "Unknown" },
];
