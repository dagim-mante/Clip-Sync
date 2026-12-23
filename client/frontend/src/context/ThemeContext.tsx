import { createContext, useCallback, useContext, useEffect, useState, type ReactNode } from "react";

export type Theme = "light" | "dark";
/** "system" follows the OS setting; "light"/"dark" are the user's explicit override. */
export type ThemePreference = Theme | "system";

/** Shared by every window (main and popup) since they load from the same origin. */
export const THEME_STORAGE_KEY = "clipsync:theme";

const media = window.matchMedia("(prefers-color-scheme: dark)");

function readPreference(): ThemePreference {
  const v = localStorage.getItem(THEME_STORAGE_KEY);
  return v === "light" || v === "dark" ? v : "system";
}

function resolve(pref: ThemePreference): Theme {
  if (pref !== "system") return pref;
  return media.matches ? "dark" : "light";
}

type ThemeValue = {
  theme: Theme;
  preference: ThemePreference;
  setPreference: (pref: ThemePreference) => void;
  /** Switches to the other theme (an explicit override). */
  toggle: () => void;
};

const ThemeContext = createContext<ThemeValue | null>(null);

export function ThemeProvider({ children }: { children: ReactNode }) {
  const [preference, setPref] = useState<ThemePreference>(readPreference);
  const [systemDark, setSystemDark] = useState(media.matches);

  const theme: Theme = preference === "system" ? (systemDark ? "dark" : "light") : preference;

  useEffect(() => {
    const onChange = (e: MediaQueryListEvent) => setSystemDark(e.matches);
    // Another window (e.g. the popup) changed the preference.
    const onStorage = (e: StorageEvent) => {
      if (e.key === THEME_STORAGE_KEY) setPref(readPreference());
    };
    media.addEventListener("change", onChange);
    window.addEventListener("storage", onStorage);
    return () => {
      media.removeEventListener("change", onChange);
      window.removeEventListener("storage", onStorage);
    };
  }, []);

  useEffect(() => {
    document.documentElement.dataset.theme = theme;
  }, [theme]);

  const setPreference = useCallback((pref: ThemePreference) => {
    if (pref === "system") localStorage.removeItem(THEME_STORAGE_KEY);
    else localStorage.setItem(THEME_STORAGE_KEY, pref);
    setPref(pref);
  }, []);

  const toggle = useCallback(() => {
    const next: Theme = resolve(readPreference()) === "dark" ? "light" : "dark";
    // Picking what the OS already uses means "follow the system" again.
    setPreference(next === (media.matches ? "dark" : "light") ? "system" : next);
  }, [setPreference]);

  return (
    <ThemeContext.Provider value={{ theme, preference, setPreference, toggle }}>
      {children}
    </ThemeContext.Provider>
  );
}

export function useTheme() {
  const ctx = useContext(ThemeContext);
  if (!ctx) throw new Error("useTheme must be used inside ThemeProvider");
  return ctx;
}
