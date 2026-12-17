package rclone

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/ecbDeveloper/driveclone/internal/engine"
	"github.com/ecbDeveloper/driveclone/internal/folder"
	"github.com/ecbDeveloper/driveclone/internal/synchistory"
	"github.com/rclone/rclone/fs"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// syncDirs syncs two local folders, the second one standing in for the drive.
func syncDirs(t *testing.T, r *Engine, a, b string, job engine.Job) []synchistory.Change {
	t.Helper()
	ctx := context.Background()
	fa, err := fs.NewFs(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	fb, err := fs.NewFs(ctx, b)
	if err != nil {
		t.Fatal(err)
	}
	var got []synchistory.Change
	r.syncMu.Lock()
	err = r.syncFs(ctx, fa, fb, job, func(c synchistory.Change) { got = append(got, c) })
	r.syncMu.Unlock()
	if err != nil {
		t.Fatalf("%s: %v", job.Direction, err)
	}
	sort.Slice(got, func(i, j int) bool { return got[i].Path < got[j].Path })
	return got
}

func paths(cs []synchistory.Change) []string {
	var out []string
	for _, c := range cs {
		out = append(out, string(c.Action)+":"+c.Path)
	}
	return out
}

func TestSyncAndBisync(t *testing.T) {
	dir := t.TempDir()
	r, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}

	a, b := filepath.Join(dir, "a"), filepath.Join(dir, "b")
	write(t, filepath.Join(a, "x.txt"), "x")
	write(t, filepath.Join(a, "sub", "y.txt"), "y")
	write(t, filepath.Join(b, "old.txt"), "old")
	got := paths(syncDirs(t, r, a, b, engine.Job{Direction: folder.Upload}))
	want := []string{"delete_local:old.txt", "upload:sub/y.txt", "upload:x.txt"}
	if len(got) != len(want) {
		t.Fatalf("mirror changes = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("mirror changes = %v, want %v", got, want)
		}
	}
	if !exists(filepath.Join(b, "sub", "y.txt")) || exists(filepath.Join(b, "old.txt")) {
		t.Fatal("mirror did not produce the expected files")
	}

	if got := syncDirs(t, r, a, b, engine.Job{Direction: folder.Upload}); len(got) != 0 {
		t.Fatalf("second mirror changes = %v, want none", paths(got))
	}

	c, d := filepath.Join(dir, "c"), filepath.Join(dir, "d")
	write(t, filepath.Join(c, "one.txt"), "1")
	write(t, filepath.Join(d, "two.txt"), "2")
	t.Log("resync:", paths(syncDirs(t, r, c, d, engine.Job{Direction: folder.Bidirectional, Resync: true})))
	if !exists(filepath.Join(c, "two.txt")) || !exists(filepath.Join(d, "one.txt")) {
		t.Fatal("resync did not merge both sides")
	}

	write(t, filepath.Join(c, "three.txt"), "3")
	if err := os.Remove(filepath.Join(d, "one.txt")); err != nil {
		t.Fatal(err)
	}
	got2 := syncDirs(t, r, c, d, engine.Job{Direction: folder.Bidirectional})
	t.Log("bisync:", paths(got2))
	if !exists(filepath.Join(d, "three.txt")) || exists(filepath.Join(c, "one.txt")) {
		t.Fatal("bisync did not propagate the changes")
	}
	if len(got2) != 2 {
		t.Fatalf("bisync changes = %v, want a copy and a delete", paths(got2))
	}
}

func TestForgetListings(t *testing.T) {
	dir := t.TempDir()
	r := &Engine{workDir: dir}
	gone := []string{
		"home_u_Docs_Vault..gdrive_Notes_Vault.path1.lst",
		"home_u_Docs_Vault..gdrive_Notes_Vault.path2.lst",
		"home_u_Docs_Vault..gdrive_Notes_Vault.path1.lst-old",
		"home_u_Docs_Vault..gdrive_Notes_Vault.lck",
	}
	kept := []string{
		"home_u_Docs_Vault..gdrive_Notes_Vault.bak.path1.lst",
		"home_u_Docs_Other..gdrive_Other.path1.lst",
	}
	for _, n := range append(gone, kept...) {
		write(t, filepath.Join(dir, n), "x")
	}
	if err := r.ForgetListings("/home/u/Docs/Vault/", "Notes/Vault"); err != nil {
		t.Fatal(err)
	}
	for _, n := range gone {
		if exists(filepath.Join(dir, n)) {
			t.Errorf("%s was not deleted", n)
		}
	}
	for _, n := range kept {
		if !exists(filepath.Join(dir, n)) {
			t.Errorf("%s was deleted", n)
		}
	}
	if err := (&Engine{workDir: filepath.Join(dir, "missing")}).ForgetListings("/a", "b"); err != nil {
		t.Errorf("missing workdir: %v", err)
	}
}
