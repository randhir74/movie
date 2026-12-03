package storage

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testBaseURL = "http://localhost:8080/media/"

func TestLocalStorageSavesServesAndDeletes(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	store, err := NewLocalStorage(root, testBaseURL)
	if err != nil {
		t.Fatal(err)
	}
	key := "profile-photos/user-1/photo.jpg"

	if err := store.Save(ctx, key, strings.NewReader("image bytes")); err != nil {
		t.Fatalf("Save: %v", err)
	}
	saved, err := os.ReadFile(filepath.Join(root, key))
	if err != nil || string(saved) != "image bytes" {
		t.Fatalf("file on disk = %q, %v", saved, err)
	}
	if got, want := store.URL(key), "http://localhost:8080/media/profile-photos/user-1/photo.jpg"; got != want {
		t.Errorf("URL = %q, want %q", got, want)
	}

	if err := store.Delete(ctx, key); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if err := store.Delete(ctx, key); err != nil {
		t.Errorf("deleting a missing file should succeed: %v", err)
	}
}

func TestLocalStorageRefusesKeysOutsideItsDirectory(t *testing.T) {
	store, err := NewLocalStorage(t.TempDir(), testBaseURL)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"../escape.jpg", "/etc/passwd", "a/../../b.jpg"} {
		if err := store.Save(context.Background(), key, strings.NewReader("x")); err == nil {
			t.Errorf("Save(%q) succeeded, want an error", key)
		}
	}
}
