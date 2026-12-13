package folder

import "context"

type Repository interface {
	List(ctx context.Context) ([]Folder, error)
	Get(ctx context.Context, id int64) (Folder, error)
	Create(ctx context.Context, f Folder) (int64, error)
	Update(ctx context.Context, f Folder) error
	SetBisyncReady(ctx context.Context, id int64, ready bool) error
	ResetBisync(ctx context.Context) error
	Delete(ctx context.Context, id int64) error
}
