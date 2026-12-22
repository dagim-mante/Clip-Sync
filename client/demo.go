package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"time"

	"github.com/dagim-mante/Clip-Sync/client/internal/history"
	"github.com/dagim-mante/Clip-Sync/shared/protocol"
)

// demoEnv fills the history with made-up clips so the popup can be worked on
// without a server. Development only: CLIPSYNC_DEMO_CLIPS=1.
const demoEnv = "CLIPSYNC_DEMO_CLIPS"

func seedDemoClips(h *history.Store, myDevice string) {
	if os.Getenv(demoEnv) != "1" {
		return
	}
	texts := []string{
		"git rebase -i HEAD~3",
		"https://pkg.go.dev/github.com/wailsapp/wails/v3/pkg/application",
		"Meeting moved to Thursday 3pm, same room.",
		"SELECT id, content, seq FROM clips\nWHERE user_id = $1 AND seq > $2\nORDER BY seq\nLIMIT $3;",
		"dagi@example.com",
		"func (s *Store) Upsert(clips ...protocol.Clip) bool {",
		"The quick brown fox jumps over the lazy dog. " +
			"This one is long on purpose so the preview has to cut it somewhere sensible " +
			"instead of spilling over the popup's edge and pushing everything else around.",
		"+251 91 234 5678",
	}
	now := time.Now()
	clips := make([]protocol.Clip, len(texts))
	for i, t := range texts {
		sum := sha256.Sum256([]byte(t))
		device := "demo-other-device"
		if i%3 == 0 {
			device = myDevice
		}
		clips[i] = protocol.Clip{
			ID:        fmt.Sprintf("demo-%d", i),
			DeviceID:  device,
			Kind:      "text",
			Content:   t,
			Hash:      hex.EncodeToString(sum[:]),
			Seq:       int64(len(texts) - i),
			CreatedAt: now.Add(-time.Duration(i*i) * 7 * time.Minute),
		}
	}
	h.Upsert(clips...)
}
