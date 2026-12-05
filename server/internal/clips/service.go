package clips

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"unicode/utf8"

	"github.com/dagim-mante/Clip-Sync/server/internal/apperr"
	"github.com/dagim-mante/Clip-Sync/server/internal/authctx"
	"github.com/dagim-mante/Clip-Sync/server/internal/db"
	"github.com/dagim-mante/Clip-Sync/server/internal/store"
	"github.com/dagim-mante/Clip-Sync/shared/protocol"
	"github.com/google/uuid"
)

const (
	MaxContentBytes  = 100 * 1024 // 100 KB
	DefaultSyncLimit = 100
	MaxSyncLimit     = 500
	HistoryLimit     = 100
)

type Service struct {
	store *store.Store
}

func NewService(store *store.Store) *Service {
	return &Service{store: store}
}

func (s *Service) Create(ctx context.Context, p authctx.Principal, req protocol.CreateClipReq) (*protocol.Clip, error) {
	switch {
	case len(req.Content) > MaxContentBytes:
		return nil, apperr.Validation(map[string]string{"content": "is too large"})
	case !utf8.ValidString(req.Content) || strings.ContainsRune(req.Content, 0):
		return nil, apperr.Validation(map[string]string{"content": "contains invalid characters"})
	}
	sum := sha256.Sum256([]byte(req.Content))
	new_clip, err := s.store.UpsertClip(ctx, db.UpsertClipParams{
		UserID:   p.UserID,
		DeviceID: p.DeviceID,
		Kind:     "text",
		Content:  req.Content,
		Hash:     hex.EncodeToString(sum[:]),
	})

	if err != nil {
		return nil, err
	}

	c := toClip(new_clip)
	return &c, nil
}

func (s *Service) Sync(ctx context.Context, p authctx.Principal, after int64, limit int) (*protocol.SyncResp, error) {
	if limit <= 0 {
		limit = DefaultSyncLimit
	}
	if limit > MaxSyncLimit {
		limit = MaxSyncLimit
	}

	// fetch one more to check if there is more
	clips, err := s.store.ListClipsAfter(ctx, db.ListClipsAfterParams{
		UserID: p.UserID,
		Seq:    after,
		Limit:  int32(limit + 1),
	})

	if err != nil {
		return nil, err
	}

	hasMore := len(clips) > limit
	if hasMore {
		clips = clips[:limit]
	}

	cursor := after
	if n := len(clips); n > 0 {
		cursor = clips[n-1].Seq
	}

	return &protocol.SyncResp{
		Clips:   toClips(clips),
		Cursor:  cursor,
		HasMore: hasMore,
	}, nil
}

func (s *Service) History(ctx context.Context, p authctx.Principal) (*protocol.HistoryResp, error) {
	// read the cursor BEFORE the list: a clip arriving in between shows up twice
	cursor, err := s.store.GetMaxClipSeq(ctx, p.UserID)
	if err != nil {
		return nil, err
	}

	clips, err := s.store.ListLatestClips(ctx, db.ListLatestClipsParams{
		UserID: p.UserID,
		Limit:  HistoryLimit,
	})
	if err != nil {
		return nil, err
	}

	return &protocol.HistoryResp{
		Clips:  toClips(clips),
		Cursor: cursor,
	}, nil
}

func (s *Service) Delete(ctx context.Context, p authctx.Principal, id uuid.UUID) error {
	n, err := s.store.SoftDeleteClip(ctx, db.SoftDeleteClipParams{
		ID:     id,
		UserID: p.UserID,
	})
	if err != nil {
		return err
	}

	if n == 0 {
		return apperr.ErrNotFound // no rows affected
	}

	return nil
}

func toClip(clip db.Clip) protocol.Clip {
	return protocol.Clip{
		ID:        clip.ID.String(),
		DeviceID:  clip.DeviceID.String(),
		Kind:      clip.Kind,
		Content:   clip.Content,
		Hash:      clip.Hash,
		Seq:       clip.Seq,
		CreatedAt: clip.CreatedAt,
		DeleteAt:  clip.DeletedAt,
	}
}

func toClips(clips []db.Clip) []protocol.Clip {
	out := make([]protocol.Clip, 0, len(clips))
	for _, clip := range clips {
		out = append(out, toClip(clip))
	}
	return out
}
