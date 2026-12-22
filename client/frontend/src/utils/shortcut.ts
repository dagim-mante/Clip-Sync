const isMac = /mac/i.test(navigator.userAgent);

/** "CmdOrCtrl+Shift+V" → ["Ctrl", "Shift", "V"] (["⌘", "⇧", "V"] on macOS). */
export function shortcutKeys(accel: string): string[] {
  return accel.split("+").map((part) => {
    switch (part.toLowerCase()) {
      case "cmdorctrl":
      case "cmd":
      case "command":
        return isMac ? "⌘" : "Ctrl";
      case "ctrl":
        return isMac ? "⌃" : "Ctrl";
      case "alt":
      case "option":
      case "optionoralt":
        return isMac ? "⌥" : "Alt";
      case "shift":
        return isMac ? "⇧" : "Shift";
      case "super":
        return isMac ? "⌘" : "Win";
      case "space":
        return "Space";
      default:
        return part.length === 1 ? part.toUpperCase() : part;
    }
  });
}

/**
 * Turns a key press into a Wails accelerator ("CmdOrCtrl+Alt+V"), or null
 * while only modifiers are held or the key can't be used. A shortcut needs
 * Ctrl/⌘ or Alt: Shift plus a letter is just typing.
 */
export function acceleratorFromEvent(e: KeyboardEvent): string | null {
  const mods: string[] = [];
  if (e.ctrlKey || e.metaKey) mods.push("CmdOrCtrl");
  if (e.altKey) mods.push("Alt");
  if (e.shiftKey) mods.push("Shift");
  if (!mods.includes("CmdOrCtrl") && !mods.includes("Alt")) return null;

  const code = e.code;
  let key: string | null = null;
  if (/^Key[A-Z]$/.test(code)) key = code.slice(3);
  else if (/^Digit[0-9]$/.test(code)) key = code.slice(5);
  else if (/^F([1-9]|1[0-2])$/.test(code)) key = code;
  else if (code === "Space") key = "Space";
  return key ? [...mods, key].join("+") : null;
}
