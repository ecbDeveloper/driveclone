// Package synchistory records each sync run and the files it changed.
package synchistory

import (
	"context"
	"errors"
)

type Service struct {
	history Repository
}

func NewService(history Repository) *Service {
	return &Service{history: history}
}

// RecoverInterrupted closes entries left "running" by a previous process that died.
func (s *Service) RecoverInterrupted(ctx context.Context) error {
	return s.history.AbortRunning(ctx, "Interrompido (o aplicativo foi fechado)")
}

// List returns the latest entries, newest first, up to limit. folderID 0
// means every folder.
func (s *Service) List(ctx context.Context, folderID int64, limit int) ([]Entry, error) {
	return s.history.List(ctx, folderID, limit)
}

func (s *Service) Changes(ctx context.Context, entryID int64) ([]Change, error) {
	return s.history.Changes(ctx, entryID)
}

// HasSucceeded reports whether the folder ever had a successful sync.
func (s *Service) HasSucceeded(ctx context.Context, folderID int64) (bool, error) {
	return s.history.HasSucceeded(ctx, folderID)
}

// Last returns the folder's most recent entry. ok is false, with a nil
// error, when the folder has none.
func (s *Service) Last(ctx context.Context, folderID int64) (e Entry, ok bool, err error) {
	e, err = s.history.Last(ctx, folderID)
	if errors.Is(err, ErrNotFound) {
		return Entry{}, false, nil
	}
	return e, err == nil, err
}
