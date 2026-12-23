package desktop

import (
	"strings"
	"testing"
)

func TestEntryRender(t *testing.T) {
	got := Entry{
		AppID:   "com.clipsync.app",
		Name:    "ClipSync",
		Comment: "Your clipboard, on every computer you use.",
		Exec:    `/home/me/My Apps/Clip$ync "x"/ClipSync`,
		Icon:    "/home/me/.local/share/icons/com.clipsync.app.png",
	}.Render()

	for _, want := range []string{
		"[Desktop Entry]\n",
		"Name=ClipSync\n",
		// Exec: quoted, with $ and " escaped, then the value escape doubles each backslash.
		`Exec="/home/me/My Apps/Clip\\$ync \\"x\\"/ClipSync"` + "\n",
		"Icon=/home/me/.local/share/icons/com.clipsync.app.png\n",
		"StartupWMClass=com.clipsync.app\n",
		managedKey + "=true\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}
