package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/ecbDeveloper/driveclone/internal/infra/store/sqlite/sqlc"
	"github.com/ecbDeveloper/driveclone/internal/synchistory"
)

type SyncHistoryRepository struct {
	conn *sql.DB
	q    *sqlc.Queries
}

func NewSyncHistoryRepository(conn *sql.DB) *SyncHistoryRepository {
	return &SyncHistoryRepository{conn: conn, q: sqlc.New(conn)}
}

func toEntry(e sqlc.SyncHistory) synchistory.Entry {
	out := synchistory.Entry{
		ID:        e.ID,
		FolderID:  e.FolderID,
		Manual:    e.Manual,
		StartedAt: time.Unix(e.StartedAt, 0),
		Status:    synchistory.Status(e.Status),
		Error:     e.Error,
		Changes:   int(e.Changes),
	}
	if e.FinishedAt.Valid {
		out.FinishedAt = time.Unix(e.FinishedAt.Int64, 0)
	}
	return out
}

func toEntries(rows []sqlc.SyncHistory) []synchistory.Entry {
	out := make([]synchistory.Entry, len(rows))
	for i, e := range rows {
		out[i] = toEntry(e)
	}
	return out
}

func (r *SyncHistoryRepository) Start(ctx context.Context, folderID int64, manual bool, at time.Time) (int64, error) {
	return r.q.CreateEntry(ctx, sqlc.CreateEntryParams{
		FolderID:  folderID,
		Manual:    manual,
		StartedAt: at.Unix(),
		Status:    string(synchistory.StatusRunning),
	})
}

func (r *SyncHistoryRepository) Finish(ctx context.Context, id int64, at time.Time, status synchistory.Status, errMsg string, changes []synchistory.Change) error {
	tx, err := r.conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	q := r.q.WithTx(tx)

	err = q.FinishEntry(ctx, sqlc.FinishEntryParams{
		FinishedAt: sql.NullInt64{Int64: at.Unix(), Valid: !at.IsZero()},
		Status:     string(status),
		Error:      errMsg,
		Changes:    int64(len(changes)),
		ID:         id,
	})
	if err != nil {
		return err
	}
	for _, c := range changes {
		err := q.CreateChange(ctx, sqlc.CreateChangeParams{
			EntryID: id,
			Action:  string(c.Action),
			Path:    c.Path,
			Detail:  c.Detail,
		})
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *SyncHistoryRepository) AbortRunning(ctx context.Context, reason string) error {
	return r.q.AbortRunningEntries(ctx, sqlc.AbortRunningEntriesParams{
		NewStatus: string(synchistory.StatusError),
		Error:     reason,
		OldStatus: string(synchistory.StatusRunning),
	})
}

func (r *SyncHistoryRepository) Last(ctx context.Context, folderID int64) (synchistory.Entry, error) {
	row, err := r.q.LastEntry(ctx, folderID)
	if errors.Is(err, sql.ErrNoRows) {
		return synchistory.Entry{}, synchistory.ErrNotFound
	}
	if err != nil {
		return synchistory.Entry{}, err
	}
	return toEntry(row), nil
}

func (r *SyncHistoryRepository) HasSucceeded(ctx context.Context, folderID int64) (bool, error) {
	return r.q.HasEntryWithStatus(ctx, sqlc.HasEntryWithStatusParams{FolderID: folderID, Status: string(synchistory.StatusOK)})
}

func (r *SyncHistoryRepository) List(ctx context.Context, folderID int64, limit int) ([]synchistory.Entry, error) {
	var rows []sqlc.SyncHistory
	var err error
	if folderID == 0 {
		rows, err = r.q.ListEntries(ctx, int64(limit))
	} else {
		rows, err = r.q.ListEntriesByFolder(ctx, sqlc.ListEntriesByFolderParams{FolderID: folderID, Limit: int64(limit)})
	}
	if err != nil {
		return nil, err
	}
	return toEntries(rows), nil
}

func (r *SyncHistoryRepository) Changes(ctx context.Context, entryID int64) ([]synchistory.Change, error) {
	rows, err := r.q.ListChanges(ctx, entryID)
	if err != nil {
		return nil, err
	}
	out := make([]synchistory.Change, len(rows))
	for i, c := range rows {
		out[i] = synchistory.Change{Action: synchistory.Action(c.Action), Path: c.Path, Detail: c.Detail}
	}
	return out, nil
}
