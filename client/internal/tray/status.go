package tray

import (
	"fmt"
	"time"

	"github.com/dagim-mante/Clip-Sync/client/internal/session"
	"github.com/dagim-mante/Clip-Sync/client/internal/syncer"
)

// statusText is the tray's status line for the session and engine state.
func statusText(sess session.State, eng syncer.Status, now time.Time) string {
	switch sess {
	case session.StateRestoring:
		return "Starting…"
	case session.StateLoggedOut:
		return "Signed out"
	}
	switch eng.State {
	case syncer.StatePaused:
		return "Paused"
	case syncer.StateOffline:
		return "Offline, retrying"
	case syncer.StateSyncing:
		return "Syncing…"
	case syncer.StateSynced:
		if eng.LastSync != nil {
			return "Synced " + ago(now.Sub(*eng.LastSync), *eng.LastSync)
		}
		return "Synced"
	}
	// Signed in but the engine isn't running: the session can't reach the
	// server yet (offline at startup) or the engine is about to start.
	if sess == session.StateOffline {
		return "Offline, retrying"
	}
	return "Connecting…"
}

func ago(d time.Duration, at time.Time) string {
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%d min ago", int(d/time.Minute))
	case d < 24*time.Hour:
		return "at " + at.Format("15:04")
	default:
		return "on " + at.Format("Jan 2")
	}
}
