import { useCallback, useEffect, useRef, useState } from "react";
import { Events } from "@wailsio/runtime";
import {
  ClipService,
  CLIPS_UPDATED,
  ENGINE_STATUS,
  EngineState,
  type ClipView,
  type EngineStatus,
} from "../../api/clips";
import { POPUP_SHOWN, State } from "../../api/session";
import { useSession } from "../../context/SessionContext";
import { useToast } from "../../context/ToastContext";
import { ArrowUpDown, CloudOff, Pause, RefreshCw, Search } from "lucide-react";
import { timeAgo } from "../../utils/format";
import ClipItem from "../../components/ClipItem";
import Logo from "../../components/Logo";
import ThemeToggle from "../../components/ThemeToggle";

/** The clipboard history popup, in its own frameless window. */
export default function PopupPage() {
  const { status } = useSession();
  const toast = useToast();
  const search = useRef<HTMLInputElement>(null);
  const listRef = useRef<HTMLUListElement>(null);
  const [query, setQuery] = useState("");
  const [clips, setClips] = useState<ClipView[]>([]);
  const [total, setTotal] = useState(0);
  const [selected, setSelected] = useState(0);
  const [engineStatus, setEngineStatus] = useState<EngineStatus>({ state: EngineState.StateSyncing, lastSync: null });
  const engine = engineStatus.state;
  const latest = useRef(0); // drops answers to outdated searches

  const load = useCallback(async (q: string) => {
    const id = ++latest.current;
    try {
      const list = await ClipService.List(q);
      if (id !== latest.current) return;
      const items = list.clips ?? [];
      setClips(items);
      setTotal(list.total);
      setSelected((s) => Math.min(s, Math.max(items.length - 1, 0)));
    } catch (err) {
      console.error("list clips:", err);
    }
  }, []);

  // Re-read on every search change.
  useEffect(() => {
    setSelected(0);
    load(query);
  }, [query, load]);

  // The window is reused: reset each time it opens, refresh on history changes.
  const queryRef = useRef(query);
  queryRef.current = query;
  useEffect(() => {
    search.current?.focus();
    const offShown = Events.On(POPUP_SHOWN, () => {
      setQuery("");
      setSelected(0);
      load("");
      search.current?.focus();
    });
    const offUpdated = Events.On(CLIPS_UPDATED, () => load(queryRef.current));
    const offEngine = Events.On(ENGINE_STATUS, (ev) => setEngineStatus(ev.data as EngineStatus));
    ClipService.Status()
      .then(setEngineStatus)
      .catch((err) => console.error("engine status:", err));
    return () => {
      offShown();
      offUpdated();
      offEngine();
    };
  }, [load]);

  // Keep the selected row in view.
  useEffect(() => {
    listRef.current
      ?.querySelector<HTMLElement>(`[data-index="${selected}"]`)
      ?.scrollIntoView({ block: "nearest" });
  }, [selected]);

  async function use(clip: ClipView | undefined) {
    if (!clip) return;
    const r = await ClipService.Use(clip.id);
    if (!r.ok) toast.error("Couldn’t copy", r.message);
  }

  async function remove(clip: ClipView) {
    const r = await ClipService.Delete(clip.id);
    if (!r.ok) toast.error("Couldn’t delete", r.message);
    search.current?.focus();
  }

  function onKeyDown(e: React.KeyboardEvent) {
    switch (e.key) {
      case "ArrowDown":
        e.preventDefault();
        setSelected((s) => Math.min(s + 1, clips.length - 1));
        break;
      case "ArrowUp":
        e.preventDefault();
        setSelected((s) => Math.max(s - 1, 0));
        break;
      case "Enter":
        e.preventDefault();
        use(clips[selected]);
        break;
      case "Delete":
        if (e.shiftKey && clips[selected]) {
          e.preventDefault();
          remove(clips[selected]);
        }
        break;
    }
  }

  const signedOut = status.state === State.StateLoggedOut || status.state === State.StateRestoring;
  const offline = status.state === State.StateOffline || engine === EngineState.StateOffline;
  const badge = signedOut
    ? null
    : offline
      ? { icon: CloudOff, label: "Offline" }
      : engine === EngineState.StatePaused
        ? { icon: Pause, label: "Paused" }
        : engine === EngineState.StateSyncing
          ? { icon: RefreshCw, label: "Syncing" }
          : null;
  const footerStatus = signedOut
    ? { tone: "idle", text: "Signed out" }
    : offline
      ? { tone: "warn", text: "Offline, retrying" }
      : engine === EngineState.StatePaused
        ? { tone: "idle", text: "Sync paused" }
        : engine === EngineState.StateSyncing
          ? { tone: "busy", text: "Syncing…" }
          : {
              tone: "ok",
              text: engineStatus.lastSync ? `Synced ${timeAgo(engineStatus.lastSync)}` : "Synced",
            };

  return (
    <div className="popup" onKeyDown={onKeyDown}>
      <header className="popup__head">
        <div className="popup__bar">
          <Logo height={24} />
          <div className="popup__bar-end">
            {badge && (
              <span className="popup__status">
                <badge.icon size={18} strokeWidth={1.75} aria-hidden="true" />
                {badge.label}
              </span>
            )}
            <ThemeToggle variant="bare" />
          </div>
        </div>
        <div className="popup__search">
          <Search className="popup__search-icon" size={18} strokeWidth={2} aria-hidden="true" />
          <input
            ref={search}
            className="popup__input"
            type="search"
            placeholder="Search clipboard history"
            aria-label="Search clipboard history"
            aria-controls="clip-list"
            aria-activedescendant={clips[selected] ? `clip-${clips[selected].id}` : undefined}
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            spellCheck={false}
            autoComplete="off"
            disabled={signedOut}
          />
        </div>
      </header>

      <main className="popup__body">
        {signedOut ? (
          <p className="popup__empty">Sign in to ClipSync to see your clipboard history.</p>
        ) : clips.length > 0 ? (
          <ul id="clip-list" className="clip-list" role="listbox" aria-label="Clipboard history" ref={listRef}>
            {clips.map((c, i) => (
              <ClipItem
                key={c.id}
                clip={c}
                index={i}
                selected={i === selected}
                onHover={() => setSelected(i)}
                onUse={() => use(c)}
                onDelete={() => remove(c)}
              />
            ))}
          </ul>
        ) : total === 0 && engine === EngineState.StateSyncing ? (
          <p className="popup__empty">Loading your clipboard history…</p>
        ) : total > 0 ? (
          <p className="popup__empty">No clips match “{query.trim()}”.</p>
        ) : (
          <p className="popup__empty">Nothing here yet. Copy some text and it shows up on all your devices.</p>
        )}
      </main>

      <footer className="popup__footer">
        <span className={`popup__sync popup__sync--${footerStatus.tone}`}>
          <span className="popup__dot" aria-hidden="true" />
          <span className="popup__sync-text">{footerStatus.text}</span>
        </span>
        <span className="popup__keys">
          <span><kbd aria-label="Up or down arrow"><ArrowUpDown size={13} strokeWidth={2} aria-hidden="true" /></kbd> select</span>
          <span><kbd>Enter</kbd> copy</span>
          <span><kbd>Esc</kbd> close</span>
        </span>
      </footer>
    </div>
  );
}
