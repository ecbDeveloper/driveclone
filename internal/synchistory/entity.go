package synchistory

import "time"

type Status string

const (
	StatusRunning Status = "running"
	StatusOK      Status = "ok"
	StatusError   Status = "error"
)

type Entry struct {
	ID         int64
	FolderID   int64
	Manual     bool
	StartedAt  time.Time
	FinishedAt time.Time // zero while running
	Status     Status
	Error      string
	Changes    int
}

type Action string

const (
	Uploaded      Action = "upload"
	Downloaded    Action = "download"
	DeletedRemote Action = "delete_remote"
	DeletedLocal  Action = "delete_local"
	RenamedRemote Action = "rename_remote"
	RenamedLocal  Action = "rename_local"
	Failed        Action = "error"
)

type Change struct {
	Action Action
	Path   string
	Detail string
}
