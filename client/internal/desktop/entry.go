package desktop

import (
	"os"
	"path/filepath"
	"strings"
)

// Entry describes the app to the Linux desktop (a freedesktop .desktop file).
// GNOME and others match a running window to the entry whose file name is the
// window's app id, and take the dock/taskbar icon from it: GTK 4 has no way
// to set a window icon from the app itself.
type Entry struct {
	AppID   string // e.g. com.clipsync.app; also the .desktop file name
	Name    string
	Comment string
	Exec    string // absolute path of the executable
	Icon    string // icon name or absolute path
}

// managedKey marks entries ClipSync wrote itself, so it only ever rewrites
// its own file and never one a package or the user put there.
const managedKey = "X-ClipSync-Managed"

// Render returns the .desktop file contents.
func (e Entry) Render() string {
	var b strings.Builder
	b.WriteString("[Desktop Entry]\n")
	b.WriteString("Type=Application\n")
	b.WriteString("Version=1.0\n")
	b.WriteString("Name=" + escapeValue(e.Name) + "\n")
	b.WriteString("Comment=" + escapeValue(e.Comment) + "\n")
	b.WriteString("Exec=" + quoteExecArg(e.Exec) + "\n")
	b.WriteString("Icon=" + escapeValue(e.Icon) + "\n")
	b.WriteString("Terminal=false\n")
	b.WriteString("Categories=Utility;\n")
	b.WriteString("Keywords=clipboard;sync;\n")
	b.WriteString("StartupWMClass=" + escapeValue(e.AppID) + "\n")
	b.WriteString(managedKey + "=true\n")
	return b.String()
}

// executablePath is the file to launch ClipSync with. Inside an AppImage the
// executable lives on a mount that changes every launch, so the AppImage
// file itself is used.
func executablePath() (string, error) {
	if appImage := os.Getenv("APPIMAGE"); appImage != "" {
		return appImage, nil
	}
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return exe, nil
}

// escapeValue applies the .desktop string escapes.
func escapeValue(s string) string {
	return strings.NewReplacer(`\`, `\\`, "\n", `\n`, "\t", `\t`, "\r", `\r`).Replace(s)
}

// quoteExecArg quotes one Exec argument: inside double quotes, `"`, "`", `$`
// and `\` are backslash-escaped, then the value escapes apply on top (so a
// backslash ends up doubled twice, as the spec requires).
func quoteExecArg(s string) string {
	inner := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "`", "\\`", `$`, `\$`).Replace(s)
	return escapeValue(`"` + inner + `"`)
}
