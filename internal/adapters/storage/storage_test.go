package storage

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/ebenezer/rpi-pxe/internal/domain"
)

func TestAdapterContainsOwnedTargets(t *testing.T) {
	root := t.TempDir()
	facts := domain.StorageFacts{Path: root, Mounted: true, Local: true, Writable: true, ApprovedOwner: true, AvailableBytes: 2, RequiredBytes: 1}
	id, _ := domain.NewID("image-1")
	adapter, err := New(root, facts, map[domain.ID]string{id: "images/image-1"})
	if err != nil {
		t.Fatal(err)
	}
	path, err := adapter.Resolve(context.Background(), id)
	if err != nil || path != filepath.Join(root, "images/image-1") {
		t.Fatalf("Resolve() = %q, %v", path, err)
	}
	unknown, _ := domain.NewID("unknown")
	if _, err := adapter.Resolve(context.Background(), unknown); err == nil {
		t.Fatal("free-form target accepted")
	}
}

func TestAdapterRejectsSymlinkAndUnsafeRoot(t *testing.T) {
	root := t.TempDir()
	link := filepath.Join(root, "link")
	if err := os.Symlink(root, link); err != nil {
		t.Fatal(err)
	}
	facts := domain.StorageFacts{Path: link, Mounted: true, Local: true, Writable: true, ApprovedOwner: true, AvailableBytes: 1}
	if _, err := New(link, facts, nil); err == nil {
		t.Fatal("symlink root accepted")
	}
}

func TestAdapterRejectsExistingChildSymlinkEscapeAtResolve(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "images")); err != nil {
		t.Fatal(err)
	}
	id, _ := domain.NewID("image-1")
	facts := domain.StorageFacts{Path: root, Mounted: true, Local: true, Writable: true, ApprovedOwner: true, AvailableBytes: 2, RequiredBytes: 1}
	adapter, err := New(root, facts, map[domain.ID]string{id: "images/image-1"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := adapter.Resolve(context.Background(), id); err == nil {
		t.Fatal("existing child symlink escape accepted")
	}
}
