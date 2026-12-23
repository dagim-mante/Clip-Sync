package desktop

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// GNOME on Wayland gives apps no way to grab keys, and its GlobalShortcuts
// portal only exists from GNOME 48 (Ubuntu 24.04 ships 46). GNOME's own
// "custom shortcuts" (Settings → Keyboard) work everywhere, so ClipSync keeps
// its shortcut there: one entry that runs `clipsync --toggle-popup`.
const (
	mediaKeysSchema  = "org.gnome.settings-daemon.plugins.media-keys"
	customListKey    = "custom-keybindings"
	customItemSchema = "org.gnome.settings-daemon.plugins.media-keys.custom-keybinding"
	customItemPath   = "/org/gnome/settings-daemon/plugins/media-keys/custom-keybindings/clipsync/"
)

// gsettingsRunner runs `gsettings args...` and returns its trimmed output.
type gsettingsRunner func(args ...string) (string, error)

// gnomeBinder keeps the popup shortcut in GNOME's custom keybindings. The
// callback passed to Register is not used: GNOME launches the command, and the
// single-instance hand-off delivers ToggleArg to the running app.
type gnomeBinder struct {
	run     gsettingsRunner
	command string // what GNOME runs, e.g. '/opt/clipsync/clipsync' --toggle-popup
}

func (g *gnomeBinder) Register(accel string, _ func()) error {
	binding, err := gnomeAccelerator(accel)
	if err != nil {
		return err
	}
	paths, err := g.customPaths()
	if err != nil {
		return err
	}
	// GNOME silently ignores the second of two identical custom shortcuts.
	for _, p := range paths {
		if p == customItemPath {
			continue
		}
		other, err := g.run("get", customItemSchema+":"+p, "binding")
		if err == nil && strings.EqualFold(parseGVariantString(other), binding) {
			return fmt.Errorf("%s is already a custom shortcut in GNOME Settings", accel)
		}
	}

	item := customItemSchema + ":" + customItemPath
	for _, kv := range [][2]string{{"name", "ClipSync: clipboard history"}, {"command", g.command}, {"binding", binding}} {
		if _, err := g.run("set", item, kv[0], gvariantString(kv[1])); err != nil {
			return fmt.Errorf("setting the GNOME shortcut's %s: %w", kv[0], err)
		}
	}
	for _, p := range paths {
		if p == customItemPath {
			return nil
		}
	}
	if _, err := g.run("set", mediaKeysSchema, customListKey, gvariantStringList(append(paths, customItemPath))); err != nil {
		return fmt.Errorf("adding the GNOME shortcut: %w", err)
	}
	return nil
}

// Unregister clears the keys but keeps the entry: the next Register reuses it.
func (g *gnomeBinder) Unregister(string) error {
	_, err := g.run("set", customItemSchema+":"+customItemPath, "binding", gvariantString(""))
	return err
}

func (g *gnomeBinder) customPaths() ([]string, error) {
	out, err := g.run("get", mediaKeysSchema, customListKey)
	if err != nil {
		return nil, fmt.Errorf("reading GNOME's custom shortcuts: %w", err)
	}
	return parseGVariantStringList(out), nil
}

// toggleCommand is the command line GNOME runs for the shortcut. Inside an
// AppImage the executable lives on a mount that changes every launch, so the
// AppImage file itself is used.
func toggleCommand() (string, error) {
	exe := os.Getenv("APPIMAGE")
	if exe == "" {
		var err error
		if exe, err = os.Executable(); err != nil {
			return "", err
		}
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			exe = resolved
		}
	}
	return shellQuote(exe) + " " + ToggleArg, nil
}

// gnomeAccelerator turns a Wails accelerator ("CmdOrCtrl+Shift+V") into GTK
// syntax ("<Control><Shift>v").
func gnomeAccelerator(accel string) (string, error) {
	parts := strings.Split(accel, "+")
	if len(parts) < 2 {
		return "", fmt.Errorf("shortcut %q needs a modifier", accel)
	}
	var b strings.Builder
	for _, m := range parts[:len(parts)-1] {
		switch strings.ToLower(strings.TrimSpace(m)) {
		case "cmdorctrl", "ctrl", "control", "cmd", "command":
			b.WriteString("<Control>")
		case "alt", "option", "optionoralt":
			b.WriteString("<Alt>")
		case "shift":
			b.WriteString("<Shift>")
		case "super", "meta":
			b.WriteString("<Super>")
		default:
			return "", fmt.Errorf("unknown modifier %q in %q", m, accel)
		}
	}
	key := strings.TrimSpace(parts[len(parts)-1])
	switch {
	case len(key) == 1:
		b.WriteString(strings.ToLower(key))
	case strings.EqualFold(key, "space"):
		b.WriteString("space")
	case len(key) >= 2 && (key[0] == 'F' || key[0] == 'f'):
		b.WriteString("F" + key[1:])
	default:
		return "", fmt.Errorf("unsupported key %q in %q", key, accel)
	}
	return b.String(), nil
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// gvariantString renders s as a GVariant string literal for `gsettings set`.
func gvariantString(s string) string {
	return "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(s) + "'"
}

func gvariantStringList(items []string) string {
	quoted := make([]string, len(items))
	for i, s := range items {
		quoted[i] = gvariantString(s)
	}
	return "[" + strings.Join(quoted, ", ") + "]"
}

// parseGVariantString reads `gsettings get` output for a string key.
func parseGVariantString(out string) string {
	out = strings.TrimSpace(out)
	if len(out) >= 2 && (out[0] == '\'' || out[0] == '"') && out[len(out)-1] == out[0] {
		out = out[1 : len(out)-1]
	}
	return strings.NewReplacer(`\'`, `'`, `\\`, `\`).Replace(out)
}

// parseGVariantStringList reads `gsettings get` output for an "as" key:
// "@as []" or "['/a/', '/b/']". Paths never contain quotes or commas.
func parseGVariantStringList(out string) []string {
	out = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(out), "@as"))
	out = strings.TrimSuffix(strings.TrimPrefix(out, "["), "]")
	var items []string
	for _, f := range strings.Split(out, ",") {
		if s := parseGVariantString(f); s != "" {
			items = append(items, s)
		}
	}
	return items
}
