package storage

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	apperrors "backend/internal/common-pkg/errors"
)

func newTestChunkedStore(t *testing.T) *LocalChunkedStore {
	t.Helper()
	store, err := NewLocalChunkedStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewLocalChunkedStore: %v", err)
	}
	return store
}

func TestLocalChunkedStoreAppendAndRead(t *testing.T) {
	store := newTestChunkedStore(t)
	ctx := context.Background()
	key := "uploads/user/session1"

	if err := store.CreateUpload(ctx, key); err != nil {
		t.Fatalf("CreateUpload: %v", err)
	}
	if size, _ := store.UploadSize(ctx, key); size != 0 {
		t.Errorf("fresh size = %d, want 0", size)
	}

	size, err := store.AppendChunk(ctx, key, 0, strings.NewReader("abc"))
	if err != nil {
		t.Fatalf("first append: %v", err)
	}
	if size != 3 {
		t.Errorf("size after abc = %d, want 3", size)
	}

	// A wrong offset must be rejected and write nothing.
	if _, err := store.AppendChunk(ctx, key, 0, strings.NewReader("zz")); !errors.Is(err, apperrors.ErrOffsetConflict) {
		t.Errorf("wrong offset: err = %v, want ErrOffsetConflict", err)
	}
	if size, _ := store.UploadSize(ctx, key); size != 3 {
		t.Errorf("size after rejected append = %d, want 3", size)
	}

	if size, err = store.AppendChunk(ctx, key, 3, strings.NewReader("de")); err != nil || size != 5 {
		t.Fatalf("second append: size=%d err=%v", size, err)
	}

	reader, err := store.OpenUpload(ctx, key)
	if err != nil {
		t.Fatalf("OpenUpload: %v", err)
	}
	contents, _ := io.ReadAll(reader)
	_ = reader.Close()
	if string(contents) != "abcde" {
		t.Errorf("contents = %q, want abcde", contents)
	}
}

func TestLocalChunkedStoreAbort(t *testing.T) {
	store := newTestChunkedStore(t)
	ctx := context.Background()
	key := "uploads/user/session2"

	_ = store.CreateUpload(ctx, key)
	_, _ = store.AppendChunk(ctx, key, 0, strings.NewReader("data"))
	if err := store.AbortUpload(ctx, key); err != nil {
		t.Fatalf("AbortUpload: %v", err)
	}
	if size, _ := store.UploadSize(ctx, key); size != 0 {
		t.Errorf("size after abort = %d, want 0", size)
	}
	// Aborting a missing upload is not an error.
	if err := store.AbortUpload(ctx, key); err != nil {
		t.Errorf("second abort: %v", err)
	}
}

func TestLocalChunkedStoreRejectsEscapingKey(t *testing.T) {
	store := newTestChunkedStore(t)
	ctx := context.Background()

	if err := store.CreateUpload(ctx, "../escape"); err == nil {
		t.Errorf("expected an error for a key that escapes the root")
	}
}
