package account

import (
	"context"

	"github.com/ecbDeveloper/driveclone/internal/engine"
	"github.com/ecbDeveloper/driveclone/internal/syncer"
)

type folderRepository interface {
	ResetBisync(ctx context.Context) error
}

type Service struct {
	eng     engine.Engine
	folders folderRepository
	sync    *syncer.Service
}

func NewService(eng engine.Engine, folders folderRepository, sync *syncer.Service) *Service {
	return &Service{eng: eng, folders: folders, sync: sync}
}

func (s *Service) Connected() bool {
	return s.eng.Connected()
}

func (s *Service) Connect(ctx context.Context) error {
	return s.eng.Connect(ctx)
}

func (s *Service) Disconnect(ctx context.Context) error {
	s.sync.CancelCurrent()
	if err := s.eng.Disconnect(); err != nil {
		return err
	}
	// Another account may be connected next: bidirectional folders must
	// not compare against listings of this one.
	return s.folders.ResetBisync(ctx)
}

func (s *Service) Quota(ctx context.Context) (engine.Quota, error) {
	return s.eng.About(ctx)
}

func (s *Service) ListDirs(ctx context.Context, remotePath string) ([]string, error) {
	return s.eng.ListDirs(ctx, remotePath)
}
