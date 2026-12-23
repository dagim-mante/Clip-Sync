package desktop

import (
	"reflect"
	"strings"
	"testing"
)

func TestGnomeAccelerator(t *testing.T) {
	cases := map[string]string{
		"CmdOrCtrl+Shift+V": "<Control><Shift>v",
		"Alt+Space":         "<Alt>space",
		"Ctrl+Alt+F5":       "<Control><Alt>F5",
		"CmdOrCtrl+1":       "<Control>1",
	}
	for in, want := range cases {
		got, err := gnomeAccelerator(in)
		if err != nil || got != want {
			t.Errorf("gnomeAccelerator(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{"V", "Hyper+V", "Ctrl+Enter"} {
		if _, err := gnomeAccelerator(bad); err == nil {
			t.Errorf("gnomeAccelerator(%q): want an error", bad)
		}
	}
}

func TestParseGVariantStringList(t *testing.T) {
	cases := map[string][]string{
		"@as []":           nil,
		"[]":               nil,
		"['/a/']":          {"/a/"},
		"['/a/', '/b/']\n": {"/a/", "/b/"},
	}
	for in, want := range cases {
		if got := parseGVariantStringList(in); !reflect.DeepEqual(got, want) {
			t.Errorf("parse(%q) = %q; want %q", in, got, want)
		}
	}
}

func TestQuoting(t *testing.T) {
	if got := shellQuote("/opt/it's/clipsync"); got != `'/opt/it'\''s/clipsync'` {
		t.Errorf("shellQuote = %s", got)
	}
	if got := gvariantString(`'/a b/c' --x`); got != `'\'/a b/c\' --x'` {
		t.Errorf("gvariantString = %s", got)
	}
	if got := parseGVariantString(gvariantString(`it's \ ok`)); got != `it's \ ok` {
		t.Errorf("round trip = %s", got)
	}
}

// fakeGsettings is an in-memory dconf.
type fakeGsettings map[string]string

func (f fakeGsettings) run(args ...string) (string, error) {
	key := args[1] + " " + args[2]
	switch args[0] {
	case "get":
		if v, ok := f[key]; ok {
			return v, nil
		}
		if args[2] == customListKey {
			return "@as []", nil
		}
		return "''", nil
	case "set":
		f[key] = args[3]
	}
	return "", nil
}

func TestGnomeBinder(t *testing.T) {
	fake := fakeGsettings{
		mediaKeysSchema + " " + customListKey: "['/other/']",
		customItemSchema + ":/other/ binding": "'<Super>t'",
	}
	b := &gnomeBinder{run: fake.run, command: "'/usr/bin/clipsync' --toggle-popup"}

	if err := b.Register("CmdOrCtrl+Shift+V", nil); err != nil {
		t.Fatal(err)
	}
	item := customItemSchema + ":" + customItemPath
	if got := fake[item+" binding"]; got != "'<Control><Shift>v'" {
		t.Errorf("binding = %s", got)
	}
	if got := fake[item+" command"]; !strings.Contains(got, "--toggle-popup") {
		t.Errorf("command = %s", got)
	}
	if got := fake[mediaKeysSchema+" "+customListKey]; got != "['/other/', '"+customItemPath+"']" {
		t.Errorf("list = %s", got)
	}

	// Registering again doesn't add a second entry.
	if err := b.Register("Alt+V", nil); err != nil {
		t.Fatal(err)
	}
	if got := fake[mediaKeysSchema+" "+customListKey]; strings.Count(got, "clipsync") != 1 {
		t.Errorf("list = %s", got)
	}

	// Another custom shortcut already owns the keys.
	if err := b.Register("Super+T", nil); err == nil {
		t.Error("want a conflict error")
	}

	if err := b.Unregister("Alt+V"); err != nil {
		t.Fatal(err)
	}
	if got := fake[item+" binding"]; got != "''" {
		t.Errorf("binding after unregister = %s", got)
	}
}
