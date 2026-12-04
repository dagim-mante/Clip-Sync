package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/dagim-mante/Clip-Sync/server/internal/apperr"
	"github.com/dagim-mante/Clip-Sync/server/internal/authctx"
	"github.com/dagim-mante/Clip-Sync/server/internal/db"
	"github.com/dagim-mante/Clip-Sync/server/internal/store"
	"github.com/dagim-mante/Clip-Sync/shared/protocol"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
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
			Name:     deviceName(req.DeviceName),
			Platform: platform(req.Platform),
		})

		if err != nil {
			return err
		}

		resp, err = s.issueSession(ctx, q, user, dev)
		return err
	})

	return resp, err
}

func (s *Service) Login(ctx context.Context, req protocol.LoginReq) (*protocol.AuthResp, error) {
	user, err := s.store.GetUserByEmail(ctx, normalizeEmail(req.Email))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			CheckPassword(req.Password, s.dummyHash)
			return nil, apperr.ErrInvalidCredentials
		}
		return nil, err
	}
	if !CheckPassword(req.Password, user.PasswordHash) {
		return nil, apperr.ErrInvalidCredentials
	}

	var resp *protocol.AuthResp
	err = s.store.InTx(ctx, func(q *db.Queries) error {
		dev, err := s.resolveDevice(ctx, q, user.ID, req)
		if err != nil {
			return err
		}

		resp, err = s.issueSession(ctx, q, user, dev)
		return err
	})

	return resp, err
}

// gets the users device or creates a new device
func (s *Service) resolveDevice(ctx context.Context, q *db.Queries, userID uuid.UUID, req protocol.LoginReq) (db.Device, error) {
	// empty or malformed device id from client skip to client
	if id, err := uuid.Parse(req.DeviceID); err == nil {
		dev, err := q.GetActiveDevice(ctx, db.GetActiveDeviceParams{
			ID:     id,
			UserID: userID,
		})
		switch {
		case err == nil:
			// if device exists, touch(activate it(update its last_seen_at)) and send it back
			if err := q.TouchDevice(ctx, dev.ID); err != nil {
				return db.Device{}, err
			}
			return dev, nil
		case !errors.Is(err, pgx.ErrNoRows):
			// if unknown error send back error and no device
			return db.Device{}, err // a real database error
			// no rows: unknown, revoked, or someone else's -> fall through to create
		}
	}

	// create new device with new id if no device id is sent
	return q.CreateDevice(ctx, db.CreateDeviceParams{
		UserID:   userID,
		Name:     deviceName(req.DeviceName),
		Platform: platform(req.Platform),
	})
}

// Refresh tokens for requests having a valid refresh token
func (s *Service) Refresh(ctx context.Context, wire string) (*protocol.AuthResp, error) {
	id, secret, ok := parseRefreshToken(wire)
	if !ok {
		return nil, apperr.ErrInvalidToken
	}

	var (
		resp   *protocol.AuthResp
		reused = false
	)

	err := s.store.InTx(ctx, func(q *db.Queries) error {
		rt, err := q.GetRefreshToken(ctx, id)
		// refresh token not found in db
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.ErrInvalidToken
		}
		if err != nil {
			return err
		}

		// refresh token secret doesn't match
		if !secretMatches(rt.TokenHash, secret) {
			return apperr.ErrInvalidToken
		}

		// revoked token came back assume theft and kill device session
		// return nil so that transaction commits
		if rt.RevokedAt != nil {
			reused = true
			return q.RevokeDeviceRefreshToken(ctx, rt.DeviceID)
		}

		// expired token
		if time.Now().After(rt.ExpiresAt) {
			return apperr.ErrInvalidToken
		}

		// get active device
		dev, err := q.GetActiveDevice(ctx, db.GetActiveDeviceParams{
			ID:     rt.DeviceID,
			UserID: rt.UserID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.ErrInvalidToken
		}

		if err != nil {
			return err
		}

		// get current user
		user, err := q.GetUserByID(ctx, rt.UserID)
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.ErrInvalidToken
		}

		if err != nil {
			return err
		}

		err = q.TouchDevice(ctx, dev.ID)
		if err != nil {
			return err
		}

		resp, err = s.issueSession(ctx, q, user, dev)
		return err
	})

	if err != nil {
		return nil, err
	}
	if reused {
		return nil, apperr.ErrInvalidToken
	}

	return resp, nil
}

func (s *Service) Logout(ctx context.Context, wire string) error {
	id, secret, ok := parseRefreshToken(wire)
	if !ok {
		return nil
	}

	rt, err := s.store.GetRefreshToken(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}

	if err != nil {
		return nil
	}

	if !secretMatches(rt.TokenHash, secret) {
		return nil
	}

	return s.store.RevokeDeviceRefreshToken(ctx, rt.DeviceID)
}

func (s *Service) Me(ctx context.Context, p authctx.Principal) (*protocol.MeResp, error) {
	user, err := s.store.GetUserByID(ctx, p.UserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperr.ErrUnauthorized // user deleted
	}
	if err != nil {
		return nil, err
	}

	return &protocol.MeResp{
		User:     protocol.User{ID: user.ID.String(), Email: user.Email, Name: user.Name},
		DeviceID: p.DeviceID.String(),
	}, nil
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
