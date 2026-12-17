package syncer

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"

	"github.com/ecbDeveloper/driveclone/internal/engine"
	"github.com/ecbDeveloper/driveclone/internal/folder"
	"github.com/ecbDeveloper/driveclone/internal/synchistory"
)

type State int

const (
	StateIdle State = iota
	StateQueued
	StateRunning
)

type request struct {
	folderID int64
	manual   bool
}

type Service struct {
	folders folderRepository
	history historyRepository
	eng     engine.Engine

	OnUpdate func()
	OnError  func(f folder.Folder, err error)

	mu        sync.Mutex
	states    map[int64]State
	queue     chan request
	cancel    context.CancelFunc
	current   context.CancelFunc
	currentID int64
	done      chan struct{} // closed when the current run has returned
}

func NewService(folders folderRepository, history historyRepository, eng engine.Engine) *Service {
	return &Service{
		folders: folders,
		history: history,
		eng:     eng,
		states:  map[int64]State{},
		queue:   make(chan request, 256),
	}
}

func (s *Service) Start() {
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	go s.worker(ctx)
	go s.scheduler(ctx)
}

func (s *Service) Stop() {
	if s.cancel != nil {
		s.cancel()
	}
}

func (s *Service) State(folderID int64) State {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.states[folderID]
}

func (s *Service) Busy() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, st := range s.states {
		if st != StateIdle {
			return true
		}
	}
	return false
}

func (s *Service) SyncNow(folderID int64) { s.enqueue(folderID, true) }

func (s *Service) SyncAll() {
	folders, err := s.folders.List(context.Background())
	if err != nil {
		log.Println("listando pastas:", err)
		return
	}
	for _, f := range folders {
		s.enqueue(f.ID, true)
	}
}

func (s *Service) Kick() { go s.checkDue(context.Background()) }

func (s *Service) CancelCurrent() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.current != nil {
		s.current()
	}
}

// CancelFolder cancels the folder's sync, if it is the one running, and
// waits until it has stopped and its history is written.
func (s *Service) CancelFolder(folderID int64) {
	s.mu.Lock()
	if s.current == nil || s.currentID != folderID {
		s.mu.Unlock()
		return
	}
	cancel, done := s.current, s.done
	s.mu.Unlock()
	cancel()
	<-done
}

func (s *Service) ForgetListings(f folder.Folder) error {
	return s.eng.ForgetListings(f.LocalPath, f.RemotePath)
}

func (s *Service) enqueue(folderID int64, manual bool) {
	s.mu.Lock()
	if s.states[folderID] != StateIdle {
		s.mu.Unlock()
		return
	}
	s.states[folderID] = StateQueued
	s.mu.Unlock()
	s.queue <- request{folderID, manual}
	s.notify()
}

func (s *Service) setState(folderID int64, st State) {
	s.mu.Lock()
	if st == StateIdle {
		delete(s.states, folderID)
	} else {
		s.states[folderID] = st
	}
	s.mu.Unlock()
	s.notify()
}

func (s *Service) notify() {
	if s.OnUpdate != nil {
		s.OnUpdate()
	}
}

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
		_ = s.folders.SetBisyncReady(dbCtx, f.ID, true)
	case engine.NeedsResync(syncErr):
		// The next sync starts over with a resync, which never deletes files.
		_ = s.folders.SetBisyncReady(dbCtx, f.ID, false)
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
		hasLast := err == nil
		if err != nil && !errors.Is(err, synchistory.ErrNotFound) {
			continue
		}
		if next := NextRun(f, last, hasLast, now); !next.After(now) {
			s.enqueue(f.ID, false)
		}
	}
}
