import { useCallback, useEffect, useState } from "react";
import { Events } from "@wailsio/runtime";
import { SettingsService, SETTINGS_CHANGED, type SettingsResult, type SettingsView } from "../../api/settings";
import { useToast } from "../../context/ToastContext";
import AppHeader from "../../components/AppHeader";
import Alert from "../../components/Alert";
import Switch from "../../components/Switch";
import ShortcutRecorder from "../../components/ShortcutRecorder";

export default function SettingsPage() {
  const toast = useToast();
  const [settings, setSettings] = useState<SettingsView | null>(null);
  const [busy, setBusy] = useState<string | null>(null);

  useEffect(() => {
    SettingsService.Get()
      .then(setSettings)
      .catch((err) => console.error("settings:", err));
    // Changes made elsewhere (the tray's "Pause sync") show up here too.
    return Events.On(SETTINGS_CHANGED, (ev) => setSettings(ev.data as SettingsView));
  }, []);

  const change = useCallback(
    async (what: string, call: () => Promise<SettingsResult>, success: string) => {
      setBusy(what);
      try {
        const r = await call();
        setSettings(r.settings);
        if (!r.ok) toast.error("Couldn’t change that", r.message);
        else if (r.message) toast.info(success, r.message);
        else toast.success(success);
      } catch (err) {
        console.error(what, err);
        toast.error("Couldn’t change that", "Something went wrong. Try again.");
      } finally {
        setBusy(null);
      }
    },
    [toast],
  );

  const setHotkey = useCallback(
    (accel: string) => change("hotkey", () => SettingsService.SetHotkey(accel), "Shortcut updated"),
    [change],
  );

  return (
    <div className="app">
      <AppHeader />
      <main className="page">
        <div className="page__head">
          <div>
            <h1 className="page__title">Settings</h1>
            <p className="page__subtitle">ClipSync keeps running in the tray when you close this window.</p>
          </div>
        </div>

        {settings && (
          <>
            <section className="settings-section">
              <h2 className="settings-section__title">Clipboard popup</h2>
              <div className="setting">
                <div className="setting__text">
                  <span className="setting__label">Shortcut</span>
                  <p className="setting__description">Opens your clipboard history from any app.</p>
                </div>
                <ShortcutRecorder
                  value={settings.hotkey}
                  defaultValue={settings.defaultHotkey}
                  busy={busy === "hotkey"}
                  onChange={setHotkey}
                />
              </div>
              {settings.hotkeyError && <Alert>{settings.hotkeyError}</Alert>}
            </section>

            <section className="settings-section">
              <h2 className="settings-section__title">Sync</h2>
              <Switch
                id="paused"
                label="Pause sync"
                description="Nothing you copy is uploaded and nothing new arrives until you turn this off. Copies made while paused stay on this computer."
                checked={settings.paused}
                disabled={busy === "paused"}
                onChange={(on) =>
                  change("paused", () => SettingsService.SetPaused(on), on ? "Sync paused" : "Sync resumed")
                }
              />
              <Switch
                id="applyRemote"
                label="Put clips from other devices on this clipboard"
                description="When you copy on another device, put it on this computer’s clipboard too. Otherwise pick it from the popup."
                checked={settings.applyRemote}
                disabled={busy === "applyRemote"}
                onChange={(on) =>
                  change(
                    "applyRemote",
                    () => SettingsService.SetApplyRemote(on),
                    on ? "Clips from other devices will be put on your clipboard" : "Turned off",
                  )
                }
              />
            </section>
          </>
        )}
      </main>
    </div>
  );
}
