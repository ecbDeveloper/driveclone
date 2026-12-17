package sqlite

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/ecbDeveloper/driveclone/internal/folder"
)

func newTestFolderRepository(t *testing.T) *FolderRepository {
	t.Helper()
	conn, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	return NewFolderRepository(conn)
}

func TestFolderRepositoryBisync(t *testing.T) {
	ctx := context.Background()
	repo := newTestFolderRepository(t)
	id, err := repo.Create(ctx, folder.Folder{LocalPath: "/a", RemotePath: "A", Direction: folder.Bidirectional})
	if err != nil {
		t.Fatal(err)
	}
	get := func() folder.Folder {
		t.Helper()
		f, err := repo.Get(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}

	f := get()
	if err := repo.MarkBisyncReady(ctx, id, f.BisyncGen); err != nil {
		t.Fatal(err)
	}
	if !get().BisyncReady {
		t.Fatal("mark with the current gen must set ready")
	}

	f = get()
	f.AutoSync = !f.AutoSync
	if err := repo.Update(ctx, f); err != nil {
		t.Fatal(err)
	}
	if !get().BisyncReady {
		t.Fatal("changing autosync must keep bisync ready")
	}

	// A resync that started before the paths changed finishes after it.
	running := get()
	f = get()
	f.RemotePath = "B"
	if err := repo.Update(ctx, f); err != nil {
		t.Fatal(err)
	}
	if get().BisyncReady {
		t.Fatal("changing the remote path must reset bisync")
	}
	if err := repo.MarkBisyncReady(ctx, id, running.BisyncGen); err != nil {
		t.Fatal(err)
	}
	if get().BisyncReady {
		t.Fatal("a sync of the old paths must not mark the new ones ready")
	}

	// A resync that started before the account was disconnected finishes after it.
	running = get()
	if err := repo.ResetBisync(ctx); err != nil {
		t.Fatal(err)
	}
	if err := repo.MarkBisyncReady(ctx, id, running.BisyncGen); err != nil {
		t.Fatal(err)
	}
	if get().BisyncReady {
		t.Fatal("a sync of the old account must not mark the folder ready")
	}
}
