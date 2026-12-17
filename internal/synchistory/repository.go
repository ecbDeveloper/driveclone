package synchistory

import (
	"context"
	"time"
)

type Repository interface {
	Start(ctx context.Context, folderID int64, manual bool, at time.Time) (int64, error)
	Finish(ctx context.Context, id int64, at time.Time, status Status, errMsg string, changes []Change) error
	AbortRunning(ctx context.Context, reason string) error
	Last(ctx context.Context, folderID int64) (Entry, error)
	HasSucceeded(ctx context.Context, folderID int64) (bool, error)
	// folderID 0 lists the entries of every folder.
	List(ctx context.Context, folderID int64, limit int) ([]Entry, error)
	Changes(ctx context.Context, entryID int64) ([]Change, error)
}
