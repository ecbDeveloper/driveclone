package rclone

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ecbDeveloper/driveclone/internal/engine"
	"github.com/ecbDeveloper/driveclone/internal/folder"
	"github.com/ecbDeveloper/driveclone/internal/synchistory"

	"github.com/rclone/rclone/cmd/bisync"
	"github.com/rclone/rclone/cmd/bisync/bilib"
	"github.com/rclone/rclone/fs"
	"github.com/rclone/rclone/fs/accounting"
	fssync "github.com/rclone/rclone/fs/sync"
)

type resyncError struct{ error }

func (e resyncError) NeedsResync() bool { return true }
func (e resyncError) Unwrap() error     { return e.error }

func (r *Engine) Sync(ctx context.Context, job engine.Job, onChange func(synchistory.Change)) error {
	if !r.Connected() {
		return engine.ErrNotConnected
	}
	r.syncMu.Lock()
	defer r.syncMu.Unlock()

	if err := os.MkdirAll(job.LocalPath, 0o755); err != nil {
		return err
	}
	local, err := fs.NewFs(ctx, job.LocalPath)
	if err != nil {
		return fmt.Errorf("pasta local: %w", err)
	}
	remote, err := fs.NewFs(ctx, remotePath(job.RemotePath))
	if err != nil {
		return fmt.Errorf("pasta do Drive: %w", err)
	}
	return r.syncFs(ctx, local, remote, job, onChange)
}

// syncFs runs a job between two already opened filesystems. syncMu must be held.
func (r *Engine) syncFs(ctx context.Context, local, remote fs.Fs, job engine.Job, onChange func(synchistory.Change)) error {
	r.capture(func(level slog.Level, msg, object, objectType string) {
		if c, ok := toChange(level, msg, object, objectType); ok {
			onChange(c)
		}
	})
	defer r.capture(nil)

	ctx = accounting.WithStatsGroup(ctx, fmt.Sprintf("job-%d", time.Now().UnixNano()))

	switch job.Direction {
	case folder.Upload:
		return fssync.Sync(ctx, remote, local, true)
	case folder.Download:
		return fssync.Sync(ctx, local, remote, true)
	case folder.Bidirectional:
		if err := remote.Mkdir(ctx, ""); err != nil {
			return fmt.Errorf("criando pasta no Drive: %w", err)
		}
		err := bisync.Bisync(ctx, local, remote, &bisync.Options{
			Resync:             job.Resync,
			CreateEmptySrcDirs: true,
			MaxDelete:          bisync.DefaultMaxDelete,
			Workdir:            r.workDir,
			Resilient:          true,
			Recover:            true,
			MaxLock:            fs.Duration(15 * time.Minute),
		})
		if err != nil && strings.Contains(err.Error(), "--resync") {
			return resyncError{err}
		}
		return err
	}
	return fmt.Errorf("direção desconhecida: %q", job.Direction)
}

func (r *Engine) ForgetListings(localPath, remotePath string) error {
	// Same name bisync gives the session (bilib.SessionName), built without
	// opening the remote, which would need the network.
	session := bilib.CanonicalPath(filepath.Clean(localPath)) + ".." + bilib.CanonicalPath(remoteName+":"+remotePath)
	entries, err := os.ReadDir(r.workDir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var errs []error
	for _, e := range entries {
		rest, ok := strings.CutPrefix(e.Name(), session)
		if !ok {
			continue
		}
		// An exact suffix check: another session can share this one as a prefix.
		if strings.HasPrefix(rest, ".path1.lst") || strings.HasPrefix(rest, ".path2.lst") || rest == ".lck" {
			if err := os.Remove(filepath.Join(r.workDir, e.Name())); err != nil {
				errs = append(errs, err)
			}
		}
	}
	return errors.Join(errs...)
}
