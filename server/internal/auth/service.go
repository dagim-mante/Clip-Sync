package auth

import (
	"context"
	"strings"
	"time"

	"github.com/dagim-mante/Clip-Sync/server/internal/apperr"
	"github.com/dagim-mante/Clip-Sync/server/internal/db"
	"github.com/dagim-mante/Clip-Sync/server/internal/store"
	"github.com/dagim-mante/Clip-Sync/shared/protocol"
)

type Options struct {
	Secret     []byte
	AccessTTL  time.Duration
	RefreshTTL time.Duration
}

type Service struct {
	store     *store.Store
	opts      Options
	dummyHash string
}

func NewService(store *store.Store, opts Options) *Service {
	dummyHash, _ := HashPassword("not-a-real-password")
	return &Service{store: store, opts: opts, dummyHash: dummyHash}
}

func normalizeEmail(e string) string { return strings.ToLower(strings.TrimSpace(e)) }

func deviceName(n string) string {
	if n = strings.TrimSpace(n); n != "" {
		return n
	}
	return "Unknown device"
}

func platform(p string) string {
	if p == "" {
		return "unknown"
	}
	return p
}

func (s *Service) Register(ctx context.Context, req protocol.RegisterReq) (*protocol.AuthResp, error) {
	hash, err := HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	var resp *protocol.AuthResp
	err = s.store.InTx(ctx, func(q *db.Queries) error {
		user, err := q.CreateUser(ctx, db.CreateUserParams{
			Email:        normalizeEmail(req.Email),
			Name:         req.Name,
			PasswordHash: hash,
		})

		if err != nil {
			if store.IsUniqueViolation(err) {
				return apperr.ErrEmailTaken
			}
			return err
		}

		dev, err := q.CreateDevice(ctx, db.CreateDeviceParams{
			UserID:   user.ID,
			Name:     req.DeviceName,
			Platform: req.Platfrom,
		})

		if err != nil {
			return err
		}

		resp, err = s.issueSession(ctx, q, user, dev)
		return err
	})

	return resp, err
}

// issueSession mints an access token + a new refresh token for (user, device),
// stores the refresh token's hash, and returns the response the client receives.
func (s *Service) issueSession(ctx context.Context, q *db.Queries, user db.User, device db.Device) (*protocol.AuthResp, error) {
	accessToken, exp, err := s.IssueAccess(user.ID, device.ID)
	if err != nil {
		return nil, err
	}

	id, wire, hash := newRefreshToken()

	err = q.CreateRefreshToken(ctx, db.CreateRefreshTokenParams{
		ID:        id,
		UserID:    user.ID,
		DeviceID:  device.ID,
		TokenHash: hash,
		ExpiresAt: time.Now().Add(s.opts.RefreshTTL),
	})
	if err != nil {
		return nil, err
	}

	return &protocol.AuthResp{
		User:            protocol.User{ID: user.ID.String(), Email: user.Email, Name: user.Name},
		DeviceID:        device.ID.String(),
		AccessToken:     accessToken,
		AccessExpiresAt: exp,
		RefreshToken:    wire,
	}, nil
}
