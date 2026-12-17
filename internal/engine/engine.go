package engine

import (
	"context"
	"errors"

	"github.com/ecbDeveloper/driveclone/internal/folder"
	"github.com/ecbDeveloper/driveclone/internal/synchistory"
)

type Job struct {
	LocalPath  string
	RemotePath string
	Direction  folder.Direction
	// Resync makes a bidirectional sync start from scratch (first run, or
	// recovery after a critical error). It never deletes files.
	Resync bool
}

type Engine interface {
	Connected() bool
	Connect(ctx context.Context) error
	Disconnect() error
	About(ctx context.Context) (Quota, error)
	ListDirs(ctx context.Context, remotePath string) ([]string, error)
	// Only one Sync runs at a time; concurrent calls wait.
	Sync(ctx context.Context, job Job, onChange func(synchistory.Change)) error
	// ForgetListings deletes the bisync state kept for a pair of folders.
	ForgetListings(localPath, remotePath string) error
}

func NeedsResync(err error) bool {
	var r interface{ NeedsResync() bool }
	return errors.As(err, &r) && r.NeedsResync()
}

// Quota is the storage usage of the drive account, in bytes. Negative means unknown.
type Quota struct {
	Total int64
	Used  int64
	Trash int64
	Free  int64
}
