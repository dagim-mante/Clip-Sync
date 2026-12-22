package tray

import (
	"testing"
	"time"

	"github.com/dagim-mante/Clip-Sync/client/internal/session"
	"github.com/dagim-mante/Clip-Sync/client/internal/syncer"
)

func TestStatusText(t *testing.T) {
	now := time.Date(2026, 12, 22, 15, 30, 0, 0, time.Local)
	at := func(d time.Duration) *time.Time { x := now.Add(-d); return &x }
	in := session.StateLoggedIn
	cases := []struct {
		sess session.State
		eng  syncer.Status
		want string
	}{
		{session.StateRestoring, syncer.Status{}, "Starting…"},
		{session.StateLoggedOut, syncer.Status{State: syncer.StateSynced}, "Signed out"},
		{in, syncer.Status{State: syncer.StateSynced, LastSync: at(10 * time.Second)}, "Synced just now"},
		{in, syncer.Status{State: syncer.StateSynced, LastSync: at(3 * time.Minute)}, "Synced 3 min ago"},
		{in, syncer.Status{State: syncer.StateSynced, LastSync: at(2 * time.Hour)}, "Synced at 13:30"},
		{in, syncer.Status{State: syncer.StateSyncing}, "Syncing…"},
		{in, syncer.Status{State: syncer.StateOffline}, "Offline, retrying"},
		{in, syncer.Status{State: syncer.StatePaused}, "Paused"},
		{in, syncer.Status{State: syncer.StateSignedOut}, "Connecting…"},
		{session.StateOffline, syncer.Status{State: syncer.StateSignedOut}, "Offline, retrying"},
	}
	for _, c := range cases {
		if got := statusText(c.sess, c.eng, now); got != c.want {
			t.Errorf("statusText(%s, %+v) = %q, want %q", c.sess, c.eng.State, got, c.want)
		}
	}
}
