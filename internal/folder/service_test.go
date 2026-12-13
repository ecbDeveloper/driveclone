package folder

import (
	"context"
	"testing"
)

type fakeFolders struct {
	Repository
	byID   map[int64]Folder
	nextID int64
}

func newFakeFolders() *fakeFolders { return &fakeFolders{byID: map[int64]Folder{}} }

func (f *fakeFolders) List(context.Context) ([]Folder, error) {
	var out []Folder
	for _, v := range f.byID {
		out = append(out, v)
	}
	return out, nil
}

func (f *fakeFolders) Get(_ context.Context, id int64) (Folder, error) {
	v, ok := f.byID[id]
	if !ok {
		return Folder{}, ErrNotFound
	}
	return v, nil
}

func (f *fakeFolders) Create(_ context.Context, v Folder) (int64, error) {
	f.nextID++
	v.ID = f.nextID
	f.byID[v.ID] = v
	return v.ID, nil
}

func (f *fakeFolders) Update(_ context.Context, v Folder) error {
	f.byID[v.ID] = v
	return nil
}

func TestFolderServiceSave(t *testing.T) {
	ctx := context.Background()
	repo := newFakeFolders()
	svc := NewService(repo)

	id, err := svc.Save(ctx, Folder{LocalPath: " /home/x/docs/ ", RemotePath: "/Docs/", Direction: Bidirectional})
	if err != nil {
		t.Fatal(err)
	}
	got := repo.byID[id]
	if got.LocalPath != "/home/x/docs" || got.RemotePath != "Docs" || got.Interval != DefaultInterval {
		t.Fatalf("not normalized: %+v", got)
	}

	invalid := []Folder{
		{LocalPath: "relative", RemotePath: "A"},
		{LocalPath: "/other", RemotePath: ""},
		{LocalPath: "/home/x/docs/sub", RemotePath: "B"},
		{LocalPath: "/other", RemotePath: "Docs/sub"},
	}
	for _, f := range invalid {
		if _, err := svc.Save(ctx, f); err == nil {
			t.Errorf("expected error for %+v", f)
		}
	}

	got.BisyncReady = true
	repo.byID[id] = got
	got.AutoSync = true
	if _, err := svc.Save(ctx, got); err != nil {
		t.Fatal(err)
	}
	if !repo.byID[id].BisyncReady {
		t.Fatal("changing autosync must keep bisync ready")
	}
	got.RemotePath = "Docs2"
	if _, err := svc.Save(ctx, got); err != nil {
		t.Fatal(err)
	}
	if repo.byID[id].BisyncReady {
		t.Fatal("changing the remote path must reset bisync")
	}
}
