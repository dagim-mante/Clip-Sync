package auth

import (
	"context"

	"github.com/dagim-mante/Clip-Sync/server/internal/store"
	"github.com/dagim-mante/Clip-Sync/shared/protocol"
)

type Service struct {
	store *store.Store
}

func NewService(store *store.Store) *Service {
	return &Service{store: store}
}

func (s *Service) Register(ctx context.Context, req protocol.RegisterReq) (protocol.RegisterResp, error) {
	return protocol.RegisterResp{}, nil
}
