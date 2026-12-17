package syncer

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/ecbDeveloper/driveclone/internal/engine"
	"github.com/ecbDeveloper/driveclone/internal/folder"
	"github.com/ecbDeveloper/driveclone/internal/synchistory"
)

// worker runs the queued syncs one after another until ctx is canceled.
func (s *Service) worker(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case req := <-s.queue:
			s.run(ctx, req)
		}
	}
}

// run performs one queued sync: it writes the history entry, runs the
// engine, keeps the bisync state flag up to date and reports errors. The
// folder is idle again when it returns. A folder deleted while queued is
// skipped.
func (s *Service) run(ctx context.Context, req request) {
	runCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	s.mu.Lock()
	s.current, s.currentID, s.done = cancel, req.folderID, done
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.current, s.currentID, s.done = nil, 0, nil
		s.mu.Unlock()
		cancel()
		close(done)
		s.setState(req.folderID, StateIdle)
	}()
	// The history must still be written when the sync itself is canceled.
	dbCtx := context.WithoutCancel(ctx)

	f, err := s.folders.Get(dbCtx, req.folderID)
	if err != nil {
		return // the folder was deleted while queued
	}
	s.setState(f.ID, StateRunning)

	entryID, err := s.history.Start(dbCtx, f.ID, req.manual, time.Now())
	if err != nil {
		log.Println("registrando sincronização:", err)
		return
	}
	s.notify()

	var chMu sync.Mutex
	var changes []synchistory.Change
	job := engine.Job{
		LocalPath:  f.LocalPath,
		RemotePath: f.RemotePath,
		Direction:  f.Direction,
		Resync:     f.Direction == folder.Bidirectional && !f.BisyncReady,
	}
	syncErr := s.eng.Sync(runCtx, job, func(c synchistory.Change) {
		chMu.Lock()
		changes = append(changes, c)
		chMu.Unlock()
	})

	switch {
	case syncErr == nil && job.Resync:
		// Ignored when the folder was edited or the account changed meanwhile.
		_ = s.folders.MarkBisyncReady(dbCtx, f.ID, f.BisyncGen)
	case engine.NeedsResync(syncErr):
		// The next sync starts over with a resync, which never deletes files.
		_ = s.folders.InvalidateBisync(dbCtx, f.ID)
	}
	if runCtx.Err() != nil && syncErr != nil {
		syncErr = context.Canceled
	}

	status, msg := synchistory.StatusOK, ""
	if syncErr != nil {
		status, msg = synchistory.StatusError, syncErr.Error()
	}
	chMu.Lock()
	defer chMu.Unlock()
	if err := s.history.Finish(dbCtx, entryID, time.Now(), status, msg, changes); err != nil {
		log.Println("salvando histórico:", err)
	}
	if syncErr != nil && s.OnError != nil {
		s.OnError(f, syncErr)
	}
}
