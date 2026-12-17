package ui

import (
	"context"
	"log"
	"time"

	"github.com/ecbDeveloper/driveclone/internal/account"
	"github.com/ecbDeveloper/driveclone/internal/folder"
	"github.com/ecbDeveloper/driveclone/internal/syncer"
	"github.com/ecbDeveloper/driveclone/internal/synchistory"
)

const historyLimit = 200

// Times cross to the frontend as unix milliseconds; 0 means "none".
func ms(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.UnixMilli()
}

type Folder struct {
	ID              int64            `json:"id"`
	LocalPath       string           `json:"localPath"`
	RemotePath      string           `json:"remotePath"`
	Direction       folder.Direction `json:"direction"`
	AutoSync        bool             `json:"autoSync"`
	IntervalMinutes int              `json:"intervalMinutes"`
}

func toFolder(f folder.Folder) Folder {
	return Folder{
		ID:              f.ID,
		LocalPath:       f.LocalPath,
		RemotePath:      f.RemotePath,
		Direction:       f.Direction,
		AutoSync:        f.AutoSync,
		IntervalMinutes: int(f.Interval / time.Minute),
	}
}

type Entry struct {
	ID         int64              `json:"id"`
	FolderID   int64              `json:"folderId"`
	Manual     bool               `json:"manual"`
	StartedAt  int64              `json:"startedAt"`
	FinishedAt int64              `json:"finishedAt"`
	Status     synchistory.Status `json:"status"`
	Error      string             `json:"error"`
	Changes    int                `json:"changes"`
}

func toEntry(e synchistory.Entry) Entry {
	return Entry{
		ID:         e.ID,
		FolderID:   e.FolderID,
		Manual:     e.Manual,
		StartedAt:  ms(e.StartedAt),
		FinishedAt: ms(e.FinishedAt),
		Status:     e.Status,
		Error:      e.Error,
		Changes:    e.Changes,
	}
}

type Change struct {
	Action synchistory.Action `json:"action"`
	Path   string             `json:"path"`
	Detail string             `json:"detail"`
}

type Quota struct {
	Total int64 `json:"total"`
	Used  int64 `json:"used"`
	Free  int64 `json:"free"`
	Trash int64 `json:"trash"`
}

type FolderState string

const (
	FolderIdle    FolderState = "idle"
	FolderQueued  FolderState = "queued"
	FolderRunning FolderState = "running"
)

type FolderStatus struct {
	Folder    Folder      `json:"folder"`
	State     FolderState `json:"state"`
	Last      *Entry      `json:"last"`
	NextRunAt int64       `json:"nextRunAt"`
	// The first sync (or a bisync resync) compares or copies everything, so it is slow.
	FirstSync bool `json:"firstSync"`
}

type AccountAPI struct {
	svc *account.Service
	ui  *UI
}

func (a *AccountAPI) Connected() bool {
	return a.svc.Connected()
}

// Connect blocks until the user finishes the OAuth flow in the browser.
func (a *AccountAPI) Connect(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	err := a.svc.Connect(ctx)
	a.ui.showWindow()
	return err
}

func (a *AccountAPI) Disconnect(ctx context.Context) error {
	return a.svc.Disconnect(ctx)
}

func (a *AccountAPI) Quota(ctx context.Context) (Quota, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	q, err := a.svc.Quota(ctx)
	return Quota{Total: q.Total, Used: q.Used, Free: q.Free, Trash: q.Trash}, err
}

func (a *AccountAPI) ListDirs(ctx context.Context, remotePath string) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	dirs, err := a.svc.ListDirs(ctx, remotePath)
	if dirs == nil {
		dirs = []string{}
	}
	return dirs, err
}

type FoldersAPI struct {
	svc  *folder.Service
	sync *syncer.Service
	ui   *UI
}

func (f *FoldersAPI) List(ctx context.Context) ([]Folder, error) {
	list, err := f.svc.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Folder, len(list))
	for i, x := range list {
		out[i] = toFolder(x)
	}
	return out, nil
}

func (f *FoldersAPI) Save(ctx context.Context, in Folder) (int64, error) {
	id, err := f.svc.Save(ctx, folder.Folder{
		ID:         in.ID,
		LocalPath:  in.LocalPath,
		RemotePath: in.RemotePath,
		Direction:  in.Direction,
		AutoSync:   in.AutoSync,
		Interval:   time.Duration(in.IntervalMinutes) * time.Minute,
	})
	if err != nil {
		return 0, err
	}
	f.sync.Kick()
	f.ui.app.Event.Emit(EventSyncUpdate)
	return id, nil
}

func (f *FoldersAPI) Delete(ctx context.Context, id int64) error {
	fl, err := f.svc.Get(ctx, id)
	if err != nil {
		return err
	}
	// The sync must stop first: it would write the bisync listings back.
	f.sync.CancelFolder(id)
	if err := f.svc.Delete(ctx, id); err != nil {
		return err
	}
	if err := f.sync.ForgetListings(fl); err != nil {
		log.Println("apagando listagens do bisync:", err)
	}
	f.ui.app.Event.Emit(EventSyncUpdate)
	return nil
}

// PickLocalFolder opens the native directory picker; "" means cancelled.
func (f *FoldersAPI) PickLocalFolder(start string) (string, error) {
	d := f.ui.app.Dialog.OpenFile().
		SetTitle("Escolher pasta local").
		CanChooseDirectories(true).
		CanChooseFiles(false).
		AttachToWindow(f.ui.win)
	if start != "" {
		d.SetDirectory(start)
	}
	return d.PromptForSingleSelection()
}

type HistoryAPI struct {
	svc *synchistory.Service
}

// List returns the latest entries; folderID 0 means every folder.
func (h *HistoryAPI) List(ctx context.Context, folderID int64) ([]Entry, error) {
	list, err := h.svc.List(ctx, folderID, historyLimit)
	if err != nil {
		return nil, err
	}
	out := make([]Entry, len(list))
	for i, e := range list {
		out[i] = toEntry(e)
	}
	return out, nil
}

func (h *HistoryAPI) Changes(ctx context.Context, entryID int64) ([]Change, error) {
	list, err := h.svc.Changes(ctx, entryID)
	if err != nil {
		return nil, err
	}
	out := make([]Change, len(list))
	for i, c := range list {
		out[i] = Change{Action: c.Action, Path: c.Path, Detail: c.Detail}
	}
	return out, nil
}

type SyncAPI struct {
	sync    *syncer.Service
	folders *folder.Service
	history *synchistory.Service
}

func (s *SyncAPI) SyncNow(folderID int64) { s.sync.SyncNow(folderID) }
func (s *SyncAPI) SyncAll()               { s.sync.SyncAll() }
func (s *SyncAPI) Cancel()                { s.sync.CancelCurrent() }
func (s *SyncAPI) Busy() bool             { return s.sync.Busy() }

func (s *SyncAPI) Overview(ctx context.Context) ([]FolderStatus, error) {
	list, err := s.folders.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]FolderStatus, 0, len(list))
	for _, f := range list {
		st := FolderStatus{Folder: toFolder(f), State: FolderIdle}
		switch s.sync.State(f.ID) {
		case syncer.StateQueued:
			st.State = FolderQueued
		case syncer.StateRunning:
			st.State = FolderRunning
		}
		last, ok, err := s.history.Last(ctx, f.ID)
		if err != nil {
			return nil, err
		}
		if ok {
			e := toEntry(last)
			st.Last = &e
		}
		st.NextRunAt = ms(syncer.NextRun(f, last, ok, time.Now()))
		succeeded, err := s.history.HasSucceeded(ctx, f.ID)
		if err != nil {
			return nil, err
		}
		st.FirstSync = !succeeded || (f.Direction == folder.Bidirectional && !f.BisyncReady)
		out = append(out, st)
	}
	return out, nil
}
