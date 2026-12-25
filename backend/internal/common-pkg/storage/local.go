// Package storage keeps uploaded files. Services depend on their own small
// interface; LocalStorage is the implementation for now, and an S3 or R2
// adapter can replace it without changing them.
package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	directoryPermissions = 0o755
	filePermissions      = 0o644
)

// LocalStorage saves files under a directory on disk; the API serves that
// directory at a public base URL.
type LocalStorage struct {
	rootDir       string
	publicBaseURL string
}

func NewLocalStorage(rootDir, publicBaseURL string) (*LocalStorage, error) {
	if err := os.MkdirAll(rootDir, directoryPermissions); err != nil {
		return nil, fmt.Errorf("failed to create storage directory: %w", err)
	}
	return &LocalStorage{rootDir: rootDir, publicBaseURL: strings.TrimSuffix(publicBaseURL, "/")}, nil
}

// Save writes content to key, replacing any file already there.
func (s *LocalStorage) Save(_ context.Context, key string, content io.Reader) error {
	path, err := s.pathFor(key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), directoryPermissions); err != nil {
		return fmt.Errorf("failed to create directory for %s: %w", key, err)
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, filePermissions)
	if err != nil {
		return fmt.Errorf("failed to create %s: %w", key, err)
	}
	if _, err := io.Copy(file, content); err != nil {
		_ = file.Close()
		_ = os.Remove(path)
		return fmt.Errorf("failed to write %s: %w", key, err)
	}
	return file.Close()
}

// Open returns the file at key for reading; the caller must close it.
func (s *LocalStorage) Open(_ context.Context, key string) (io.ReadCloser, error) {
	path, err := s.pathFor(key)
	if err != nil {
		return nil, err
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open %s: %w", key, err)
	}
	return file, nil
}

// Delete removes the file at key. Deleting a file that doesn't exist is not an error.
func (s *LocalStorage) Delete(_ context.Context, key string) error {
	path, err := s.pathFor(key)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("failed to delete %s: %w", key, err)
	}
	return nil
}

// URL is the public address of the file at key.
func (s *LocalStorage) URL(key string) string {
	return s.publicBaseURL + "/" + key
}

// pathFor maps a key to a path inside the root directory, refusing keys that
// would escape it.
func (s *LocalStorage) pathFor(key string) (string, error) {
	return resolveKeyPath(s.rootDir, key)
}

// resolveKeyPath joins key onto rootDir, refusing any key that would escape it.
// Shared by LocalStorage and LocalChunkedStore.
func resolveKeyPath(rootDir, key string) (string, error) {
	if !filepath.IsLocal(key) {
		return "", fmt.Errorf("invalid storage key %q", key)
	}
	return filepath.Join(rootDir, key), nil
}
