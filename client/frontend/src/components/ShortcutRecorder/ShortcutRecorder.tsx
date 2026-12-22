import { useEffect, useState } from "react";
import { acceleratorFromEvent, shortcutKeys } from "../../utils/shortcut";
import Button from "../Button";

type Props = {
  value: string;
  defaultValue: string;
  busy?: boolean;
  onChange: (accel: string) => void;
};

/** Shows the current shortcut; "Change" records the next key combination. */
export default function ShortcutRecorder({ value, defaultValue, busy, onChange }: Props) {
  const [recording, setRecording] = useState(false);

  useEffect(() => {
    if (!recording) return;
    function onKey(e: KeyboardEvent) {
      e.preventDefault();
      e.stopPropagation();
      if (e.key === "Escape") {
        setRecording(false);
        return;
      }
      const accel = acceleratorFromEvent(e);
      if (accel) {
        setRecording(false);
        onChange(accel);
      }
    }
    window.addEventListener("keydown", onKey, true);
    return () => window.removeEventListener("keydown", onKey, true);
  }, [recording, onChange]);

  return (
    <div className="shortcut">
      <div className={`shortcut__keys${recording ? " shortcut__keys--recording" : ""}`} aria-live="polite">
        {recording ? (
          <span className="shortcut__hint">Press the new shortcut… (Esc to cancel)</span>
        ) : (
          shortcutKeys(value).map((k, i) => <kbd key={i}>{k}</kbd>)
        )}
      </div>
      <div className="shortcut__actions">
        {value !== defaultValue && !recording && (
          <Button variant="ghost" size="sm" onClick={() => onChange(defaultValue)} disabled={busy}>
            Reset
          </Button>
        )}
        <Button
          variant="secondary"
          size="sm"
          onClick={() => setRecording((r) => !r)}
          loading={busy}
        >
          {recording ? "Cancel" : "Change"}
        </Button>
      </div>
    </div>
  );
}
