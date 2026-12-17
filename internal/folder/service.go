// Package folder manages the configured pairs of a local folder and a
// folder in the drive.
package folder

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

type Service struct {
	folders Repository
}

func NewService(folders Repository) *Service {
	return &Service{folders: folders}
}

func (s *Service) List(ctx context.Context) ([]Folder, error) {
	return s.folders.List(ctx)
}

func (s *Service) Get(ctx context.Context, id int64) (Folder, error) {
	return s.folders.Get(ctx, id)
}

// Delete removes the folder from the database only. It does not stop its
// sync or touch any file; the caller cancels the sync first.
func (s *Service) Delete(ctx context.Context, id int64) error {
	return s.folders.Delete(ctx, id)
}

// Save creates the folder when its ID is 0, else updates it, and returns
// its ID. It cleans the paths, applies the default interval and rejects
// folders that overlap another one. Changing the paths or the direction
// makes the next bidirectional sync start over with a resync.
func (s *Service) Save(ctx context.Context, f Folder) (int64, error) {
	f.LocalPath = filepath.Clean(strings.TrimSpace(f.LocalPath))
	f.RemotePath = strings.Trim(strings.TrimSpace(f.RemotePath), "/")
	if f.Interval <= 0 {
		f.Interval = DefaultInterval
	}

	existing, err := s.folders.List(ctx)
	if err != nil {
		return 0, err
	}
	if err := validateFolder(f, existing); err != nil {
		return 0, err
	}

	if f.ID == 0 {
		return s.folders.Create(ctx, f)
	}
	old, err := s.folders.Get(ctx, f.ID)
	if err != nil {
		return 0, err
	}
	// The bisync listings are only valid for the same pair of paths and direction.
	f.BisyncReady = old.BisyncReady && old.LocalPath == f.LocalPath && old.RemotePath == f.RemotePath && old.Direction == f.Direction
	return f.ID, s.folders.Update(ctx, f)
}

// validateFolder requires an absolute local path and a folder inside the
// drive (never the whole drive), neither overlapping another folder's.
func validateFolder(f Folder, existing []Folder) error {
	if f.LocalPath == "" || f.LocalPath == "." || !filepath.IsAbs(f.LocalPath) {
		return errors.New("escolha uma pasta local (caminho completo)")
	}
	if f.RemotePath == "" {
		return errors.New("escolha uma pasta dentro do Drive; sincronizar o Drive inteiro não é permitido por segurança")
	}
	for _, o := range existing {
		if o.ID == f.ID {
			continue
		}
		if overlaps(o.LocalPath, f.LocalPath) {
			return fmt.Errorf("a pasta local se sobrepõe a outra já configurada: %s", o.LocalPath)
		}
		if overlaps("/"+o.RemotePath, "/"+f.RemotePath) {
			return fmt.Errorf("a pasta do Drive se sobrepõe a outra já configurada: Meu Drive/%s", o.RemotePath)
		}
	}
	return nil
}

// overlaps reports whether one path is the other or contains it.
func overlaps(a, b string) bool {
	a, b = filepath.Clean(a)+string(filepath.Separator), filepath.Clean(b)+string(filepath.Separator)
	return strings.HasPrefix(a, b) || strings.HasPrefix(b, a)
}
