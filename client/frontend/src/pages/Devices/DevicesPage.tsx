import { useCallback, useEffect, useState } from "react";
import { DevicesService, type Device, type DeviceResult } from "../../api/devices";
import { State } from "../../api/session";
import { useSession } from "../../context/SessionContext";
import { useToast } from "../../context/ToastContext";
import { RefreshCw } from "lucide-react";
import AppShell from "../../components/AppShell";
import DeviceRow from "../../components/DeviceRow";
import Alert from "../../components/Alert";
import Button from "../../components/Button";

export default function DevicesPage() {
  const { status } = useSession();
  const toast = useToast();
  const [devices, setDevices] = useState<Device[] | null>(null);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);

  const load = useCallback(async () => {
    setLoading(true);
    setError("");
    try {
      const result = await DevicesService.List();
      if (result.ok) setDevices(result.devices);
      else setError(result.message || "Couldn’t load your devices.");
    } catch (err) {
      console.error("list devices:", err);
      setError("Something went wrong. Try again.");
    } finally {
      setLoading(false);
    }
  }, []);

  // Load on mount, and again when the session comes back online.
  useEffect(() => {
    if (status.state === State.StateLoggedIn) load();
  }, [status.state, load]);

  const offline = status.state === State.StateOffline;

  async function call(action: () => Promise<DeviceResult>, failureTitle: string) {
    try {
      const result = await action();
      // Problems with the name or platform show next to the inputs; everything else as a toast.
      const inline = !!(result.fields?.name || result.fields?.platform);
      if (!result.ok && !inline) toast.error(failureTitle, result.message || "Something went wrong. Try again.");
      if (!result.ok && result.code === "not_found") load();
      return result;
    } catch (err) {
      console.error(failureTitle, err);
      toast.error(failureTitle, "Something went wrong. Try again.");
      return { ok: false } as DeviceResult;
    }
  }

  async function handleUpdate(device: Device, values: { name: string; platform: string }) {
    const result = await call(
      () => DevicesService.Update({ id: device.id, name: values.name, platform: values.platform }),
      "Couldn’t save changes",
    );
    if (result.ok) {
      toast.success("Device updated", `Saved as “${values.name.trim()}”.`);
      load();
    }
    return result;
  }

  async function handleRevoke(device: Device) {
    const result = await call(() => DevicesService.Revoke(device.id), "Couldn’t remove device");
    if (result.ok) {
      toast.success("Device removed", `${device.name} was signed out.`);
      setDevices((list) => list?.filter((d) => d.id !== device.id) ?? null);
      load();
    }
    return result;
  }

  return (
    <AppShell>
        <div className="page__head">
          <div>
            <h1 className="page__title">Devices</h1>
            <p className="page__subtitle">
              Computers signed in to your account. Clips you copy on one show up on all of them.
            </p>
          </div>
          <Button variant="secondary" size="sm" onClick={load} disabled={loading || offline}>
            <RefreshCw size={16} strokeWidth={1.75} aria-hidden="true" className={loading ? "spin" : undefined} />
            Refresh
          </Button>
        </div>

        {offline && <Alert tone="info">You’re offline. ClipSync will reconnect automatically.</Alert>}
        {error && !offline && <Alert>{error}</Alert>}

        {loading && devices === null && !offline ? (
          <ul className="card device-list" aria-busy="true">
            {[0, 1, 2].map((i) => (
              <li key={i} className="device device--skeleton">
                <span className="skeleton skeleton--title" />
                <span className="skeleton skeleton--meta" />
              </li>
            ))}
          </ul>
        ) : devices && devices.length > 0 ? (
          <>
            <p className="page__count">
              {devices.length} {devices.length === 1 ? "device" : "devices"}
            </p>
            <ul className="card device-list">
              {[...devices]
                .sort((a, b) => Number(b.current) - Number(a.current))
                .map((d) => (
                  <DeviceRow key={d.id} device={d} onUpdate={handleUpdate} onRevoke={handleRevoke} />
                ))}
            </ul>
          </>
        ) : devices ? (
          <p className="empty">No devices yet.</p>
        ) : null}
    </AppShell>
  );
}
