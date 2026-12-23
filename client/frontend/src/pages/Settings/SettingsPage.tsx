import { useCallback, useEffect, useState } from "react";
import { Events } from "@wailsio/runtime";
import { SettingsService, SETTINGS_CHANGED, type SettingsResult, type SettingsView } from "../../api/settings";
import { useSession } from "../../context/SessionContext";
import { useTheme } from "../../context/ThemeContext";
import { useToast } from "../../context/ToastContext";
import AppShell from "../../components/AppShell";
import Alert from "../../components/Alert";
import Button from "../../components/Button";
import Switch from "../../components/Switch";
import ShortcutRecorder from "../../components/ShortcutRecorder";

const NOTICE_KEY = "clipsync:sync-notice-dismissed";

export default function SettingsPage() {
  const toast = useToast();
  const { status, logout } = useSession();
  const { theme, preference, setPreference } = useTheme();
  const [settings, setSettings] = useState<SettingsView | null>(null);
  const [busy, setBusy] = useState<string | null>(null);
  const [noticeHidden, setNoticeHidden] = useState(() => localStorage.getItem(NOTICE_KEY) === "1");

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

  async function handleLogout() {
    setBusy("logout");
    try {
      await logout();
    } finally {
      setBusy(null);
    }
  }

  function dismissNotice() {
    localStorage.setItem(NOTICE_KEY, "1");
    setNoticeHidden(true);
  }

  return (
    <AppShell>
      <div className="page__head">
        <div>
          <h1 className="page__title">Settings</h1>
          <p className="page__subtitle">ClipSync keeps running in the tray when you close this window.</p>
        </div>
      </div>

      {!noticeHidden && (
        <Alert tone="brand" onDismiss={dismissNotice}>
          Copied text, including passwords, is synced across your devices. You can pause sync anytime from
          here or from the system tray.
        </Alert>
      )}

      {settings && (
        <>
          <section className="settings-section">
            <h2 className="settings-section__title">Clipboard popup</h2>
            <div className="card">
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
            </div>
            {settings.hotkeyError && <Alert>{settings.hotkeyError}</Alert>}
          </section>

          <section className="settings-section">
            <h2 className="settings-section__title">Sync</h2>
            <div className="card">
              <Switch
                id="paused"
                label="Pause sync"
                description="Nothing you copy is uploaded and nothing new arrives until you turn this off. Stays in sync with the tray."
                checked={settings.paused}
                disabled={busy === "paused"}
                onChange={(on) =>
                  change("paused", () => SettingsService.SetPaused(on), on ? "Sync paused" : "Sync resumed")
                }
              />
              <Switch
                id="applyRemote"
                label="Put new clips from my other computers on this clipboard"
                description="When you copy on another device, put it on this computer’s clipboard too. Off by default."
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
            </div>
          </section>
        </>
      )}

      <section className="settings-section">
        <h2 className="settings-section__title">Appearance</h2>
        <div className="card">
          <Switch
            id="darkMode"
            label="Dark mode"
            description={
              preference === "system"
                ? "Use dark surfaces across ClipSync windows and the clipboard popup. Following your system setting."
                : "Use dark surfaces across ClipSync windows and the clipboard popup."
            }
            checked={theme === "dark"}
            onChange={(on) => setPreference(on ? "dark" : "light")}
          >
            {preference !== "system" && (
              <Button variant="ghost" size="sm" onClick={() => setPreference("system")}>
                Use system setting
              </Button>
            )}
          </Switch>
        </div>
      </section>

      {status.user && (
        <section className="settings-section">
          <h2 className="settings-section__title">Account</h2>
          <div className="card">
            <div className="setting">
              <div className="setting__text">
                <span className="setting__label">{status.user.email}</span>
                <p className="setting__description">Signed in on this device</p>
              </div>
              <Button variant="secondary" size="sm" onClick={handleLogout} loading={busy === "logout"}>
                Sign out
              </Button>
            </div>
          </div>
        </section>
      )}
    </AppShell>
  );
}
