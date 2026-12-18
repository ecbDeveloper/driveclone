package rclone

import (
	"context"
	"log/slog"
	"strings"

	"github.com/ecbDeveloper/driveclone/internal/synchistory"

	"github.com/rclone/rclone/fs"
)

func (r *Engine) capture(fn func(level slog.Level, msg, object, objectType string)) {
	r.capMu.Lock()
	r.onLog = fn
	r.capMu.Unlock()
}

// toChange turns an rclone log line into a file change. Copy and move lines
// are logged on the source object, delete lines on the deleted object, so the
// object's backend tells the direction.
func toChange(level slog.Level, msg, object, objectType string) (synchistory.Change, bool) {
	if object == "" || objectType == "" {
		return synchistory.Change{}, false
	}
	isLocal := strings.Contains(objectType, "local.")
	isObject := strings.Contains(strings.ToLower(objectType), "object")

	switch {
	case level >= slog.LevelError:
		return synchistory.Change{Action: synchistory.Failed, Path: object, Detail: msg}, true

	case !isObject:
		return synchistory.Change{}, false

	case strings.Contains(msg, "Copied ("):
		action := synchistory.Downloaded
		if isLocal {
			action = synchistory.Uploaded
		}
		return synchistory.Change{Action: action, Path: object, Detail: msg}, true

	case strings.HasPrefix(msg, "Deleted"):
		action := synchistory.DeletedRemote
		if isLocal {
			action = synchistory.DeletedLocal
		}
		return synchistory.Change{Action: action, Path: object}, true

	case strings.HasPrefix(msg, "Moved (server-side)"):
		action := synchistory.RenamedRemote
		if isLocal {
			action = synchistory.RenamedLocal
		}
		return synchistory.Change{Action: action, Path: object, Detail: strings.TrimPrefix(msg, "Moved (server-side) ")}, true
	}

	return synchistory.Change{}, false
}

// captureHandler sees every rclone log record. It forwards notices and
// errors to rclone's normal output and hands file events to the running sync.
type captureHandler struct {
	next  slog.Handler
	r     *Engine
	attrs []slog.Attr
}

func (h *captureHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return level >= slog.LevelInfo || h.next.Enabled(ctx, level)
}

func (h *captureHandler) Handle(ctx context.Context, rec slog.Record) error {
	h.r.capMu.Lock()
	fn := h.r.onLog
	h.r.capMu.Unlock()
	if fn != nil {
		var object, objectType string
		read := func(a slog.Attr) bool {
			switch a.Key {
			case "object":
				object = a.Value.String()
			case "objectType":
				objectType = a.Value.String()
			}
			return true
		}
		for _, a := range h.attrs {
			read(a)
		}
		rec.Attrs(read)
		fn(rec.Level, rec.Message, object, objectType)
	}
	if rec.Level >= fs.SlogLevelNotice && h.next.Enabled(ctx, rec.Level) {
		return h.next.Handle(ctx, rec)
	}
	return nil
}

func (h *captureHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &captureHandler{next: h.next.WithAttrs(attrs), r: h.r, attrs: append(append([]slog.Attr{}, h.attrs...), attrs...)}
}

func (h *captureHandler) WithGroup(name string) slog.Handler {
	return &captureHandler{next: h.next.WithGroup(name), r: h.r, attrs: h.attrs}
}
