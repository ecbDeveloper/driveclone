package syncer

import (
	"context"
	"errors"
	"time"

	"github.com/ecbDeveloper/driveclone/internal/folder"
	"github.com/ecbDeveloper/driveclone/internal/synchistory"
)

// NextRun returns when the folder's next auto-sync is due: now if it was
// never synced, else the end of the last sync plus the interval. It
// returns the zero time when the folder has no auto-sync.
func NextRun(f folder.Folder, last synchistory.Entry, hasLast bool, now time.Time) time.Time {
	if !f.AutoSync {
		return time.Time{}
	}
	if !hasLast {
		return now
	}

	base := last.FinishedAt
	if base.IsZero() {
		base = last.StartedAt
	}

	return base.Add(f.Interval)
}

// scheduler calls checkDue at start and then every minute until ctx is
// canceled.
func (s *Service) scheduler(ctx context.Context) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		s.checkDue(ctx)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// checkDue queues, as automatic syncs, the folders whose auto-sync is due
// and that are not already queued or running. It does nothing while the
// account is disconnected.
func (s *Service) checkDue(ctx context.Context) {
	if !s.eng.Connected() {
		return
	}

	folders, err := s.folders.List(ctx)
	if err != nil {
		return
	}

	now := time.Now()
	for _, f := range folders {
		if !f.AutoSync || s.State(f.ID) != StateIdle {
			continue
		}

		last, err := s.history.Last(ctx, f.ID)
		if err != nil && !errors.Is(err, synchistory.ErrNotFound) {
			continue
		}

		hasLast := err == nil
		next := NextRun(f, last, hasLast, now)
		if !next.After(now) {
			s.enqueue(f.ID, false)
		}
	}
}
