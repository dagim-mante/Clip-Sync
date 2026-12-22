import { useEffect, useRef, useState } from "react";
import { Events } from "@wailsio/runtime";
import { POPUP_SHOWN } from "../../api/session";

/**
 * The clipboard history popup (its own frameless window). Placeholder for
 * now: the search box and an empty list; history arrives in the next step.
 */
export default function PopupPage() {
  const search = useRef<HTMLInputElement>(null);
  const [query, setQuery] = useState("");

  useEffect(() => {
    search.current?.focus();
    // The window is reused: focus and clear the search every time it opens.
    return Events.On(POPUP_SHOWN, () => {
      setQuery("");
      search.current?.focus();
    });
  }, []);

  return (
    <div className="popup">
      <header className="popup__search">
        <input
          ref={search}
          className="popup__input"
          type="search"
          placeholder="Search clipboard history"
          aria-label="Search clipboard history"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          spellCheck={false}
        />
      </header>
      <main className="popup__body">
        <p className="popup__empty">Your clipboard history will show up here.</p>
      </main>
      <footer className="popup__footer">
        <span><kbd>Esc</kbd> to close</span>
      </footer>
    </div>
  );
}
