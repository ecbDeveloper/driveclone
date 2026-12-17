// Package engine defines what the app needs from the sync backend
// (rclone), so the services do not depend on it directly.
package engine

import (
	"context"
	"errors"

	"github.com/ecbDeveloper/driveclone/internal/folder"
	"github.com/ecbDeveloper/driveclone/internal/synchistory"
)

// Job is one sync of a local folder with a folder in the drive.
type Job struct {
	LocalPath  string
	RemotePath string
	Direction  folder.Direction
	// Resync makes a bidirectional sync start from scratch (first run, or
	// recovery after a critical error). It never deletes files.
	Resync bool
}

// Engine talks to the drive account and runs the syncs.
type Engine interface {
	// Connected reports whether an account is configured. It does not check
	// the network or that the token still works.
	Connected() bool
	// Connect opens the Google sign-in page in the browser and blocks until
	// the user finishes or ctx ends.
	Connect(ctx context.Context) error
	// Disconnect forgets the account's credentials.
	Disconnect() error
	// About returns the account's storage usage.
	About(ctx context.Context) (Quota, error)
	// ListDirs returns the names of the folders inside remotePath, a path in
	// the drive ("" is the root), sorted without case.
	ListDirs(ctx context.Context, remotePath string) ([]string, error)
	// Sync runs the job and calls onChange for each file it copies, deletes
	// or renames. Only one Sync runs at a time; concurrent calls wait.
	Sync(ctx context.Context, job Job, onChange func(synchistory.Change)) error
	// ForgetListings deletes the bisync state kept for a pair of folders.
	ForgetListings(localPath, remotePath string) error
}

// NeedsResync reports whether a failed bidirectional sync can only
// recover by starting over with a resync.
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
