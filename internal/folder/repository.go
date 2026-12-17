package folder

import "context"

type Repository interface {
	List(ctx context.Context) ([]Folder, error)
	Get(ctx context.Context, id int64) (Folder, error)
	Create(ctx context.Context, f Folder) (int64, error)
	// Update keeps BisyncReady and BisyncGen when the paths and the direction
	// are unchanged; otherwise it clears BisyncReady and bumps BisyncGen. f's
	// own BisyncReady and BisyncGen are ignored.
	Update(ctx context.Context, f Folder) error
	// MarkBisyncReady does nothing when the folder's BisyncGen is no longer gen.
	MarkBisyncReady(ctx context.Context, id, gen int64) error
	// InvalidateBisync clears BisyncReady and bumps BisyncGen.
	InvalidateBisync(ctx context.Context, id int64) error
	// ResetBisync does InvalidateBisync for every folder.
	ResetBisync(ctx context.Context) error
	Delete(ctx context.Context, id int64) error
}
