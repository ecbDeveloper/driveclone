package rclone

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/ecbDeveloper/driveclone/internal/engine"

	_ "github.com/rclone/rclone/backend/drive"
	_ "github.com/rclone/rclone/backend/local"
	"github.com/rclone/rclone/fs"
	"github.com/rclone/rclone/fs/accounting"
	"github.com/rclone/rclone/fs/config"
	"github.com/rclone/rclone/fs/config/configfile"
	rlog "github.com/rclone/rclone/fs/log"
	"github.com/rclone/rclone/fs/rc"
)

const remoteName = "gdrive"

type Engine struct {
	workDir string

	syncMu sync.Mutex // one sync at a time: the log capture is process wide
	capMu  sync.Mutex
	onLog  func(level slog.Level, msg, object, objectType string)
}

func New(dataDir string) (*Engine, error) {
	if err := config.SetConfigPath(filepath.Join(dataDir, "rclone.conf")); err != nil {
		return nil, err
	}
	rlog.InitLogging()
	configfile.Install()

	ctx := context.Background()
	ci := fs.GetConfig(ctx)
	ci.LogLevel = fs.LogLevelInfo // needed to see "Copied"/"Deleted" lines

	r := &Engine{workDir: filepath.Join(dataDir, "bisync")}
	fs.SetLogger(&captureHandler{next: rlog.Handler, r: r})
	accounting.Start(ctx)
	return r, nil
}

func (r *Engine) Connected() bool {
	return config.GetValue(remoteName, "token") != ""
}

func (r *Engine) Connect(ctx context.Context) error {
	params := rc.Params{"scope": "drive"}
	opt := config.UpdateRemoteOpt{NonInteractive: true}
	out, err := config.CreateRemote(ctx, remoteName, "drive", params, opt)
	// Walk rclone's config state machine, answering every question with its
	// default ("use web browser" is true by default, which opens the OAuth page).
	for steps := 0; err == nil && out != nil && out.State != ""; steps++ {
		if steps > 20 {
			err = errors.New("configuração do Google Drive não terminou")
			break
		}
		if out.Error != "" {
			err = errors.New(out.Error)
			break
		}
		result := out.Result
		if out.Option != nil {
			result = ""
			if out.Option.Default != nil {
				result = fmt.Sprint(out.Option.Default)
			}
			if out.Option.Name == "config_is_local" {
				result = "true"
			}
		}
		opt = config.UpdateRemoteOpt{NonInteractive: true, Continue: true, State: out.State, Result: result}
		out, err = config.CreateRemote(ctx, remoteName, "drive", nil, opt)
	}
	if err == nil && !r.Connected() {
		err = errors.New("autorização não concluída")
	}
	if err != nil {
		config.DeleteRemote(remoteName)
		return fmt.Errorf("conectando ao Google Drive: %w", err)
	}
	return nil
}

func (r *Engine) Disconnect() error {
	config.DeleteRemote(remoteName)
	return nil
}

func remotePath(p string) string {
	return remoteName + ":" + strings.Trim(p, "/")
}

func (r *Engine) About(ctx context.Context) (engine.Quota, error) {
	q := engine.Quota{Total: -1, Used: -1, Trash: -1, Free: -1}
	if !r.Connected() {
		return q, engine.ErrNotConnected
	}
	f, err := fs.NewFs(ctx, remotePath(""))
	if err != nil {
		return q, err
	}
	about := f.Features().About
	if about == nil {
		return q, errors.New("o remoto não informa a cota")
	}
	u, err := about(ctx)
	if err != nil {
		return q, err
	}
	get := func(p *int64) int64 {
		if p == nil {
			return -1
		}
		return *p
	}
	q.Total, q.Used, q.Trash, q.Free = get(u.Total), get(u.Used), get(u.Trashed), get(u.Free)
	return q, nil
}

func (r *Engine) ListDirs(ctx context.Context, p string) ([]string, error) {
	if !r.Connected() {
		return nil, engine.ErrNotConnected
	}
	f, err := fs.NewFs(ctx, remotePath(p))
	if err != nil {
		return nil, err
	}
	entries, err := f.List(ctx, "")
	if err != nil {
		return nil, err
	}
	var dirs []string
	for _, e := range entries {
		if d, ok := e.(fs.Directory); ok {
			dirs = append(dirs, filepath.Base(d.Remote()))
		}
	}
	sort.Slice(dirs, func(i, j int) bool { return strings.ToLower(dirs[i]) < strings.ToLower(dirs[j]) })
	return dirs, nil
}
