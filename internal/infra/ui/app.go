package ui

import (
	"context"
	"embed"
	"errors"
	"io/fs"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"github.com/ecbDeveloper/driveclone/internal/account"
	"github.com/ecbDeveloper/driveclone/internal/folder"
	"github.com/ecbDeveloper/driveclone/internal/syncer"
	"github.com/ecbDeveloper/driveclone/internal/synchistory"
)

// Filled by the frontend build (vite outDir).
//
//go:embed all:dist
var dist embed.FS

//go:embed tray.png
var trayIcon []byte

const EventSyncUpdate = "sync:update"

func init() {
	application.RegisterEvent[application.Void](EventSyncUpdate)
}

type Services struct {
	Folders     *folder.Service
	SyncHistory *synchistory.Service
	Account     *account.Service
	Sync        *syncer.Service
}

type UI struct {
	app *application.App
	win *application.WebviewWindow
	svc Services
}

func New(svc Services) (*UI, error) {
	assets, err := fs.Sub(dist, "dist")
	if err != nil {
		return nil, err
	}
	notifier := notifications.New()
	u := &UI{svc: svc}

	u.app = application.New(application.Options{
		Name:        "DriveClone",
		Description: "Sincronização de pastas com o Google Drive",
		Icon:        trayIcon,
		Services: []application.Service{
			application.NewService(notifier),
			application.NewService(&AccountAPI{svc: svc.Account, ui: u}),
			application.NewService(&FoldersAPI{svc: svc.Folders, sync: svc.Sync, ui: u}),
			application.NewService(&HistoryAPI{svc: svc.SyncHistory}),
			application.NewService(&SyncAPI{sync: svc.Sync, folders: svc.Folders, history: svc.SyncHistory}),
		},
		Assets: application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		Linux: application.LinuxOptions{
			ProgramName:                   "driveclone",
			DisableQuitOnLastWindowClosed: true,
		},
		Windows: application.WindowsOptions{DisableQuitOnLastWindowClosed: true},
	})

	u.win = u.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "DriveClone",
		Width:     1100,
		Height:    700,
		MinWidth:  760,
		MinHeight: 500,
		URL:       "/",
	})
	// Closing the window keeps the app running in the tray.
	u.win.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		u.win.Hide()
		e.Cancel()
	})
	u.setupTray()

	svc.Sync.OnUpdate = func() { u.app.Event.Emit(EventSyncUpdate) }
	svc.Sync.OnError = func(f folder.Folder, err error) {
		if errors.Is(err, context.Canceled) {
			return
		}
		_ = notifier.SendNotification(notifications.NotificationOptions{
			ID:    "sync-error",
			Title: "Erro ao sincronizar",
			Body:  f.LocalPath + "\n" + err.Error(),
		})
	}
	return u, nil
}

func (u *UI) setupTray() {
	menu := u.app.NewMenu()
	menu.Add("Abrir DriveClone").OnClick(func(*application.Context) { u.showWindow() })
	menu.AddSeparator()
	menu.Add("Sincronizar tudo agora").OnClick(func(*application.Context) { u.svc.Sync.SyncAll() })
	menu.AddSeparator()
	menu.Add("Sair").OnClick(func(*application.Context) { u.app.Quit() })

	tray := u.app.SystemTray.New()
	tray.SetIcon(trayIcon)
	tray.SetTooltip("DriveClone")
	tray.SetMenu(menu)
	tray.OnClick(u.showWindow)
}

func (u *UI) showWindow() {
	u.win.Show()
	u.win.Focus()
}

func (u *UI) Run() error {
	return u.app.Run()
}
