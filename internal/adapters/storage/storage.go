// Package storage provides a read-only, contained storage seam for Slice 0.
package storage

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/ebenezer/rpi-pxe/internal/domain"
)

type Adapter struct {
	root  string
	owned map[domain.ID]string
}

func New(root string, facts domain.StorageFacts, owned map[domain.ID]string) (*Adapter, error) {
	if root != facts.Path {
		return nil, domain.NewError("validation", "storage root fact mismatch")
	}
	if err := domain.ValidateStorageRoot(facts); err != nil {
		return nil, err
	}
	info, err := os.Lstat(root)
	if err != nil || info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return nil, domain.NewError("validation", "unsafe storage root")
	}
	copy := make(map[domain.ID]string, len(owned))
	for id, child := range owned {
		if _, err := domain.ContainedChild(root, child); err != nil {
			return nil, err
		}
		copy[id] = child
	}
	return &Adapter{root: filepath.Clean(root), owned: copy}, nil
}

func (a *Adapter) Resolve(ctx context.Context, id domain.ID) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	child, ok := a.owned[id]
	if !ok {
		return "", domain.NewError("validation", "unknown metadata-backed storage target")
	}
	path, err := domain.ContainedChild(a.root, child)
	if err != nil {
		return "", err
	}
	relative, err := filepath.Rel(a.root, path)
	if err != nil {
		return "", domain.NewError("validation", "cannot inspect storage child")
	}
	current := a.root
	for _, part := range strings.Split(relative, string(filepath.Separator)) {
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if err == nil && info.Mode()&os.ModeSymlink != 0 {
			return "", domain.NewError("validation", "storage child symlink escape")
		}
		if err != nil && !os.IsNotExist(err) {
			return "", domain.NewError("validation", "cannot inspect storage child")
		}
	}
	return domain.ContainedChild(a.root, child)
}
