package synchistory

import "time"

type Status string

const (
	StatusRunning Status = "running"
	StatusOK      Status = "ok"
	StatusError   Status = "error"
)

func (s Status) Label() string {
	switch s {
	case StatusRunning:
		return "Sincronizando…"
	case StatusOK:
		return "Concluído"
	case StatusError:
		return "Erro"
	}
	return string(s)
}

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

func (e Entry) Duration() time.Duration {
	if e.FinishedAt.IsZero() {
		return time.Since(e.StartedAt)
	}
	return e.FinishedAt.Sub(e.StartedAt)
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

func (a Action) Label() string {
	switch a {
	case Uploaded:
		return "↑ Enviado ao Drive"
	case Downloaded:
		return "↓ Baixado do Drive"
	case DeletedRemote:
		return "✕ Removido do Drive"
	case DeletedLocal:
		return "✕ Removido localmente"
	case RenamedRemote:
		return "⇄ Renomeado no Drive"
	case RenamedLocal:
		return "⇄ Renomeado localmente"
	case Failed:
		return "⚠ Erro"
	}
	return string(a)
}

type Change struct {
	Action Action
	Path   string
	Detail string
}
