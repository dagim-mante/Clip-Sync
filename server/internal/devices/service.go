package devices

import (
	"context"
	"errors"
	"strings"

	"github.com/dagim-mante/Clip-Sync/server/internal/apperr"
	"github.com/dagim-mante/Clip-Sync/server/internal/authctx"
	"github.com/dagim-mante/Clip-Sync/server/internal/db"
	"github.com/dagim-mante/Clip-Sync/server/internal/store"
	"github.com/dagim-mante/Clip-Sync/shared/protocol"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Service struct {
	store *store.Store
}

func NewService(store *store.Store) *Service {
	return &Service{store: store}
}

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

func (s *Service) List(ctx context.Context, p authctx.Principal) ([]protocol.Device, error) {
	devices, err := s.store.ListActiveDevices(ctx, p.UserID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperr.ErrNotFound
		}
		return nil, err
	}
	var resp []protocol.Device
	for _, dev := range devices {
		resp = append(resp, protocol.Device{
			ID:         dev.ID.String(),
			UserID:     dev.UserID.String(),
			Name:       dev.Name,
			Platform:   dev.Platform,
			CreatedAt:  dev.CreatedAt,
			LastSeenAt: dev.LastSeenAt,
			Current:    p.DeviceID == dev.ID,
		})
	}

	return resp, nil
}

func (s *Service) RevokeDevice(ctx context.Context, p authctx.Principal, deviceId uuid.UUID) error {
	return s.store.InTx(ctx, func(q *db.Queries) error {
		n, err := q.RevokeDevice(ctx, db.RevokeDeviceParams{
			ID:     deviceId,
			UserID: p.UserID,
		})
		if err != nil {
			return err
		}
		if n == 0 {
			return apperr.ErrNotFound // zero affected rows
		}
		return q.RevokeDeviceRefreshToken(ctx, deviceId)
	})
}

func (s *Service) UpdateDeviceDetails(ctx context.Context, p authctx.Principal, req protocol.UpdateDeviceReq, deviceID uuid.UUID) (*protocol.UpdateDeviceResp, error) {
	var resp *protocol.UpdateDeviceResp
	updatedDevice, err := s.store.UpdateDeviceDetails(ctx, db.UpdateDeviceDetailsParams{
		ID:       deviceID,
		UserID:   p.UserID,
		Name:     deviceName(req.DeviceName),
		Platform: platform(req.Platform),
	})

	if err != nil {
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			return nil, apperr.ErrNotFound
		case store.IsCheckViolation(err):
			return nil, apperr.Validation(map[string]string{"deviceName": "is invalid"})
		default:
			return nil, err
		}
	}
	resp = &protocol.UpdateDeviceResp{
		ID:         updatedDevice.ID.String(),
		DeviceName: updatedDevice.Name,
		Platform:   updatedDevice.Platform,
	}
	return resp, err
}
