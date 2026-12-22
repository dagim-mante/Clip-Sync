import { useCallback, useEffect, useState } from "react";
import { DevicesService, type Device } from "../../api/devices";
import { State } from "../../api/session";
import { useSession } from "../../context/SessionContext";
import AppHeader from "../../components/AppHeader";
import DeviceRow from "../../components/DeviceRow";
import Alert from "../../components/Alert";
import Button from "../../components/Button";

export default function DevicesPage() {
  const { status } = useSession();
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

  return (
    <div className="app">
      <AppHeader />
      <main className="page">
        <div className="page__head">
          <div>
            <h1 className="page__title">Devices</h1>
            <p className="page__subtitle">
              Computers signed in to your account. Clips you copy on one show up on all of them.
            </p>
          </div>
          <Button variant="ghost" size="sm" onClick={load} disabled={loading || offline}>
            Refresh
          </Button>
        </div>

        {offline && <Alert tone="info">You’re offline. ClipSync will reconnect automatically.</Alert>}
        {error && !offline && <Alert>{error}</Alert>}

        {loading && devices === null && !offline ? (
          <ul className="device-list" aria-busy="true">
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
            <ul className="device-list">
              {[...devices]
                .sort((a, b) => Number(b.current) - Number(a.current))
                .map((d) => <DeviceRow key={d.id} device={d} />)}
            </ul>
          </>
        ) : devices ? (
          <p className="empty">No devices yet.</p>
        ) : null}
      </main>
    </div>
  );
}
