package syncer

import (
	"context"
	"testing"
	"time"

	"github.com/ecbDeveloper/driveclone/internal/engine"
	"github.com/ecbDeveloper/driveclone/internal/folder"
	"github.com/ecbDeveloper/driveclone/internal/synchistory"
)

type fakeFolders struct{ list []folder.Folder }

func (f *fakeFolders) List(context.Context) ([]folder.Folder, error) { return f.list, nil }
func (f *fakeFolders) Get(_ context.Context, id int64) (folder.Folder, error) {
	for _, x := range f.list {
		if x.ID == id {
			return x, nil
		}
	}
	return folder.Folder{}, folder.ErrNotFound
}
func (f *fakeFolders) MarkBisyncReady(context.Context, int64, int64) error { return nil }
func (f *fakeFolders) InvalidateBisync(context.Context, int64) error       { return nil }

type fakeHistory struct{ last map[int64]synchistory.Entry }

func (h *fakeHistory) Start(context.Context, int64, bool, time.Time) (int64, error) { return 1, nil }
func (h *fakeHistory) Finish(context.Context, int64, time.Time, synchistory.Status, string, []synchistory.Change) error {
	return nil
}
func (h *fakeHistory) Last(_ context.Context, id int64) (synchistory.Entry, error) {
	e, ok := h.last[id]
	if !ok {
		return e, synchistory.ErrNotFound
	}
	return e, nil
}

type fakeEngine struct{ engine.Engine }

func (fakeEngine) Connected() bool { return true }

func TestCheckDue(t *testing.T) {
	hour := time.Hour
	folders := &fakeFolders{list: []folder.Folder{
		{ID: 1, AutoSync: true, Interval: hour},  // never synced
		{ID: 2, AutoSync: true, Interval: hour},  // synced long ago
		{ID: 3, AutoSync: true, Interval: hour},  // synced just now
		{ID: 4, AutoSync: false, Interval: hour}, // manual only
	}}
	history := &fakeHistory{last: map[int64]synchistory.Entry{
		2: {FinishedAt: time.Now().Add(-2 * hour)},
		3: {FinishedAt: time.Now()},
	}}
	s := NewService(folders, history, fakeEngine{})

	s.checkDue(context.Background())

	want := map[int64]State{1: StateQueued, 2: StateQueued, 3: StateIdle, 4: StateIdle}
	for id, st := range want {
		if got := s.State(id); got != st {
			t.Errorf("folder %d: state %d, want %d", id, got, st)
		}
	}
}
