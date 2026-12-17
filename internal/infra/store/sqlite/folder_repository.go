package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/ecbDeveloper/driveclone/internal/folder"
	"github.com/ecbDeveloper/driveclone/internal/infra/store/sqlite/sqlc"
)

type FolderRepository struct {
	q *sqlc.Queries
}

func NewFolderRepository(conn *sql.DB) *FolderRepository {
	return &FolderRepository{q: sqlc.New(conn)}
}

func toFolder(f sqlc.Folder) folder.Folder {
	return folder.Folder{
		ID:          f.ID,
		LocalPath:   f.LocalPath,
		RemotePath:  f.RemotePath,
		Direction:   folder.Direction(f.Direction),
		AutoSync:    f.Autosync,
		Interval:    time.Duration(f.IntervalSec) * time.Second,
		BisyncReady: f.BisyncReady,
		BisyncGen:   f.BisyncGen,
	}
}

func (r *FolderRepository) List(ctx context.Context) ([]folder.Folder, error) {
	rows, err := r.q.ListFolders(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]folder.Folder, len(rows))
	for i, f := range rows {
		out[i] = toFolder(f)
	}
	return out, nil
}

func (r *FolderRepository) Get(ctx context.Context, id int64) (folder.Folder, error) {
	f, err := r.q.GetFolder(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return folder.Folder{}, folder.ErrNotFound
	}
	if err != nil {
		return folder.Folder{}, err
	}
	return toFolder(f), nil
}

func (r *FolderRepository) Create(ctx context.Context, f folder.Folder) (int64, error) {
	return r.q.CreateFolder(ctx, sqlc.CreateFolderParams{
		LocalPath:   f.LocalPath,
		RemotePath:  f.RemotePath,
		Direction:   string(f.Direction),
		Autosync:    f.AutoSync,
		IntervalSec: int64(f.Interval / time.Second),
		CreatedAt:   time.Now().Unix(),
	})
}

func (r *FolderRepository) Update(ctx context.Context, f folder.Folder) error {
	return r.q.UpdateFolder(ctx, sqlc.UpdateFolderParams{
		LocalPath:   f.LocalPath,
		RemotePath:  f.RemotePath,
		Direction:   string(f.Direction),
		Autosync:    f.AutoSync,
		IntervalSec: int64(f.Interval / time.Second),
		ID:          f.ID,
	})
}

func (r *FolderRepository) MarkBisyncReady(ctx context.Context, id, gen int64) error {
	return r.q.MarkBisyncReady(ctx, sqlc.MarkBisyncReadyParams{ID: id, BisyncGen: gen})
}

func (r *FolderRepository) InvalidateBisync(ctx context.Context, id int64) error {
	return r.q.InvalidateBisync(ctx, id)
}

func (r *FolderRepository) ResetBisync(ctx context.Context) error {
	return r.q.ResetBisync(ctx)
}

func (r *FolderRepository) Delete(ctx context.Context, id int64) error {
	return r.q.DeleteFolder(ctx, id)
}
