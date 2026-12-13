package main

import (
	"context"
	"log"
	"os"
	"path/filepath"

	"github.com/ecbDeveloper/driveclone/internal/account"
	"github.com/ecbDeveloper/driveclone/internal/folder"
	"github.com/ecbDeveloper/driveclone/internal/infra/engine/rclone"
	"github.com/ecbDeveloper/driveclone/internal/infra/store/sqlite"
	"github.com/ecbDeveloper/driveclone/internal/infra/ui"
	"github.com/ecbDeveloper/driveclone/internal/syncer"
	"github.com/ecbDeveloper/driveclone/internal/synchistory"
)

func main() {
	dir, err := dataDir()
	if err != nil {
		log.Fatal(err)
	}

	conn, err := sqlite.Open(filepath.Join(dir, "driveclone.db"))
	if err != nil {
		log.Fatal("abrindo banco de dados: ", err)
	}
	defer conn.Close()

	eng, err := rclone.New(dir)
	if err != nil {
		log.Fatal("iniciando rclone: ", err)
	}

	folderRepo := sqlite.NewFolderRepository(conn)
	historyRepo := sqlite.NewSyncHistoryRepository(conn)

	syncSvc := syncer.NewService(folderRepo, historyRepo, eng)

	svc := ui.Services{
		Folders:     folder.NewService(folderRepo),
		SyncHistory: synchistory.NewService(historyRepo),
		Account:     account.NewService(eng, folderRepo, syncSvc),
		Sync:        syncSvc,
	}
	if err := svc.SyncHistory.RecoverInterrupted(context.Background()); err != nil {
		log.Fatal("recuperando histórico: ", err)
	}

	u, err := ui.New(svc)
	if err != nil {
		log.Fatal("iniciando interface: ", err)
	}
	syncSvc.Start()
	defer syncSvc.Stop()

	if err := u.Run(); err != nil {
		log.Fatal(err)
	}
}

func dataDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "driveclone")
	return dir, os.MkdirAll(dir, 0o700)
}
