package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	apperrors "backend/internal/common-pkg/errors"
)

// ChunkedUploadStore holds the bytes of an in-progress resumable upload. Each
// upload is a growing temp object identified by a key; its current size IS the
// resume offset, so the store never has to track offsets separately. A local
// temp-file implementation backs development; an R2 multipart implementation
// can replace it for production without changing the upload service.
type ChunkedUploadStore interface {
	// CreateUpload makes an empty object for key, ready to receive chunks.
	CreateUpload(ctx context.Context, key string) error
	// AppendChunk appends chunk at atOffset and returns the new total size. It
	// rejects an atOffset that does not equal the object's current size with
	// ErrOffsetConflict, so no bytes are ever written at a gap or an overlap.
	AppendChunk(ctx context.Context, key string, atOffset int64, chunk io.Reader) (newSize int64, err error)
	// UploadSize returns the bytes stored so far (the resume offset).
	UploadSize(ctx context.Context, key string) (int64, error)
	// OpenUpload opens the finished bytes for reading; the caller must close it.
	OpenUpload(ctx context.Context, key string) (io.ReadCloser, error)
	// AbortUpload deletes the object; deleting a missing object is not an error.
	AbortUpload(ctx context.Context, key string) error
}

// LocalChunkedStore keeps each upload as one append-only file under rootDir.
// rootDir is kept separate from the public media directory so partial uploads
// are never served.
type LocalChunkedStore struct {
	rootDir string
}

func NewLocalChunkedStore(rootDir string) (*LocalChunkedStore, error) {
	if err := os.MkdirAll(rootDir, directoryPermissions); err != nil {
		return nil, fmt.Errorf("failed to create upload temp directory: %w", err)
	}
	return &LocalChunkedStore{rootDir: rootDir}, nil
}

func (s *LocalChunkedStore) CreateUpload(_ context.Context, key string) error {
	path, err := resolveKeyPath(s.rootDir, key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), directoryPermissions); err != nil {
		return fmt.Errorf("failed to create directory for upload %s: %w", key, err)
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY, filePermissions)
	if err != nil {
		return fmt.Errorf("failed to create upload %s: %w", key, err)
	}
	return file.Close()
}

func (s *LocalChunkedStore) AppendChunk(_ context.Context, key string, atOffset int64, chunk io.Reader) (int64, error) {
	path, err := resolveKeyPath(s.rootDir, key)
	if err != nil {
		return 0, err
	}
	currentSize, err := fileSize(path)
	if err != nil {
		return 0, err
	}
	if atOffset != currentSize {
		return currentSize, apperrors.ErrOffsetConflict
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, filePermissions)
	if err != nil {
		return currentSize, fmt.Errorf("failed to open upload %s: %w", key, err)
	}
	written, copyErr := io.Copy(file, chunk)
	closeErr := file.Close()
	newSize := currentSize + written
	if copyErr != nil {
		// A partial write leaves the file larger than currentSize; the file's size
		// is the truth, so the next resume still lands on the right offset.
		return newSize, fmt.Errorf("failed to append to upload %s: %w", key, copyErr)
	}
	if closeErr != nil {
		return newSize, fmt.Errorf("failed to flush upload %s: %w", key, closeErr)
	}
	return newSize, nil
}

func (s *LocalChunkedStore) UploadSize(_ context.Context, key string) (int64, error) {
	path, err := resolveKeyPath(s.rootDir, key)
	if err != nil {
		return 0, err
	}
	return fileSize(path)
}

func (s *LocalChunkedStore) OpenUpload(_ context.Context, key string) (io.ReadCloser, error) {
	path, err := resolveKeyPath(s.rootDir, key)
	if err != nil {
		return nil, err
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open upload %s: %w", key, err)
	}
	return file, nil
}

func (s *LocalChunkedStore) AbortUpload(_ context.Context, key string) error {
	path, err := resolveKeyPath(s.rootDir, key)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("failed to delete upload %s: %w", key, err)
	}
	return nil
}

// fileSize returns the size of path, or 0 if it does not exist yet.
func fileSize(path string) (int64, error) {
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("failed to stat %s: %w", path, err)
	}
	return info.Size(), nil
}
