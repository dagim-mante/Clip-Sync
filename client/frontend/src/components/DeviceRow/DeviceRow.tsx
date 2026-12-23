import { useState } from "react";
import { Laptop } from "lucide-react";
import type { Device, DeviceResult } from "../../api/devices";
import { platformLabel, shortDate, timeAgo } from "../../utils/format";
import DeviceEditForm from "../DeviceEditForm";
import Button from "../Button";

type Props = {
  device: Device;
  onUpdate: (device: Device, values: { name: string; platform: string }) => Promise<DeviceResult>;
  onRevoke: (device: Device) => Promise<DeviceResult>;
};

type Mode = "view" | "edit" | "confirm-revoke";

export default function DeviceRow({ device, onUpdate, onRevoke }: Props) {
  const [mode, setMode] = useState<Mode>("view");
  const [revoking, setRevoking] = useState(false);

  const seen = device.current
    ? "Last seen just now"
    : device.last_seen_at
      ? `Last seen ${timeAgo(device.last_seen_at)}`
      : "Never synced";

  async function save(values: { name: string; platform: string }) {
    const result = await onUpdate(device, values);
    if (result.ok) setMode("view");
    return result;
  }

  async function revoke() {
    setRevoking(true);
    const result = await onRevoke(device);
    // On success the row disappears with the reloaded list.
    if (!result.ok) {
      setRevoking(false);
      setMode("view");
    }
  }

  if (mode === "edit") {
    return (
      <li className="device device--editing">
        <DeviceEditForm device={device} onSave={save} onCancel={() => setMode("view")} />
      </li>
    );
  }

  return (
    <li className="device">
      <span className={`device__icon${device.current ? " device__icon--current" : ""}`} aria-hidden="true">
        <Laptop size={20} strokeWidth={1.75} />
      </span>
      <div className="device__info">
        <div className="device__main">
          <span className="device__name">{device.name || "Unnamed device"}</span>
          {device.current && <span className="tag tag--success">This device</span>}
        </div>
        {mode === "confirm-revoke" ? (
          <p className="device__confirm" role="alert">
            Remove this device? It will be signed out and stop syncing clips.
          </p>
        ) : (
          <div className="device__meta">
            <span>{platformLabel(device.platform)}</span>
            <span aria-hidden="true">·</span>
            <span>{seen}</span>
            <span aria-hidden="true">·</span>
            <span>Added {shortDate(device.created_at)}</span>
          </div>
        )}
      </div>

      <div className="device__actions">
        {mode === "confirm-revoke" ? (
          <>
            <Button variant="ghost" size="sm" onClick={() => setMode("view")} disabled={revoking}>
              Cancel
            </Button>
            <Button variant="danger" size="sm" onClick={revoke} loading={revoking} loadingText="Removing…" autoFocus>
              Remove
            </Button>
          </>
        ) : (
          <>
            <Button variant="secondary" size="sm" onClick={() => setMode("edit")} aria-label={`Rename ${device.name}`}>
              Rename
            </Button>
            {!device.current && (
              <Button
                variant="danger-soft" size="sm"
                onClick={() => setMode("confirm-revoke")} aria-label={`Remove ${device.name}`}
              >
                Remove
              </Button>
            )}
          </>
        )}
      </div>
    </li>
  );
}
