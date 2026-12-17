package syncer

import (
	"context"
	"time"

	"github.com/ecbDeveloper/driveclone/internal/folder"
	"github.com/ecbDeveloper/driveclone/internal/synchistory"
)

type folderRepository interface {
	List(ctx context.Context) ([]folder.Folder, error)
	Get(ctx context.Context, id int64) (folder.Folder, error)
	MarkBisyncReady(ctx context.Context, id, gen int64) error
	InvalidateBisync(ctx context.Context, id int64) error
}

type historyRepository interface {
	Start(ctx context.Context, folderID int64, manual bool, at time.Time) (int64, error)
	Finish(ctx context.Context, id int64, at time.Time, status synchistory.Status, errMsg string, changes []synchistory.Change) error
	Last(ctx context.Context, folderID int64) (synchistory.Entry, error)
}
