// Package account connects and disconnects the Google Drive account.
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

// Connected reports whether an account is configured. It does not check
// the network or that the token still works.
func (s *Service) Connected() bool {
	return s.eng.Connected()
}

// Connect opens the Google sign-in page in the browser and blocks until
// the user finishes or ctx ends.
func (s *Service) Connect(ctx context.Context) error {
	return s.eng.Connect(ctx)
}

// Disconnect cancels the running sync, forgets the credentials and makes
// every bidirectional folder start over with a resync, since the next
// account may be a different one.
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

// ListDirs returns the names of the folders inside remotePath, a path in
// the drive ("" is the root).
func (s *Service) ListDirs(ctx context.Context, remotePath string) ([]string, error) {
	return s.eng.ListDirs(ctx, remotePath)
}
