import type { Device } from "../../api/devices";
import { platformLabel, shortDate, timeAgo } from "../../utils/format";

export default function DeviceRow({ device }: { device: Device }) {
  const seen = device.current
    ? "Active now"
    : device.last_seen_at
      ? `Active ${timeAgo(device.last_seen_at)}`
      : "Never synced";

  return (
    <li className="device">
      <div className="device__main">
        <span className="device__name">{device.name || "Unnamed device"}</span>
        {device.current && <span className="tag">This device</span>}
      </div>
      <div className="device__meta">
        <span>{platformLabel(device.platform)}</span>
        <span aria-hidden="true">·</span>
        <span>{seen}</span>
        <span aria-hidden="true">·</span>
        <span>Added {shortDate(device.created_at)}</span>
      </div>
    </li>
  );
}
