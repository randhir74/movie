package media

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
)

type fakeFiles struct{ saved map[string][]byte }

func newFakeFiles() *fakeFiles { return &fakeFiles{saved: map[string][]byte{}} }

func (f *fakeFiles) Save(_ context.Context, key string, content io.Reader) error {
	b, err := io.ReadAll(content)
	f.saved[key] = b
	return err
}
func (f *fakeFiles) Open(_ context.Context, key string) (io.ReadCloser, error) {
	b, ok := f.saved[key]
	if !ok {
		return nil, errors.New("not found")
	}
	return io.NopCloser(bytes.NewReader(b)), nil
}
func (f *fakeFiles) Delete(_ context.Context, key string) error { delete(f.saved, key); return nil }
func (f *fakeFiles) URL(key string) string                      { return "http://media.test/" + key }

// mp4Bytes returns a minimal buffer whose magic bytes read as MP4.
func mp4Bytes() []byte {
	b := []byte{0x00, 0x00, 0x00, 0x18}
	b = append(b, []byte("ftypmp42")...)
	b = append(b, make([]byte, 16)...)
	return b
}

func TestStoreRawThenProcessSavesVideoAndReportsReady(t *testing.T) {
	files := newFakeFiles()
	m := NewLocalMedia(files, NoopProcessor{}, 100<<20)

	stored, err := m.StoreRaw(context.Background(), "user-1", bytes.NewReader(mp4Bytes()))
	if err != nil {
		t.Fatalf("StoreRaw: %v", err)
	}
	asset, err := m.Process(context.Background(), stored)
	if err != nil {
		t.Fatalf("Process: %v", err)
	}
	if asset.ProcessingStatus != config.ProcessingReady {
		t.Errorf("status = %s, want READY", asset.ProcessingStatus)
	}
	if _, ok := files.saved[asset.Key]; !ok {
		t.Errorf("video not saved under %q", asset.Key)
	}
	if m.URL(asset.Key) == "" {
		t.Errorf("empty media URL")
	}
}

func TestStoreRawRejectsNonVideo(t *testing.T) {
	m := NewLocalMedia(newFakeFiles(), NoopProcessor{}, 100<<20)
	if _, err := m.StoreRaw(context.Background(), "u", bytes.NewReader([]byte("this is plainly not a video"))); !errors.Is(err, apperrors.ErrUnsupportedVideo) {
		t.Errorf("err = %v, want ErrUnsupportedVideo", err)
	}
}

func TestStoreRawRejectsTooLarge(t *testing.T) {
	m := NewLocalMedia(newFakeFiles(), NoopProcessor{}, 8)
	if _, err := m.StoreRaw(context.Background(), "u", bytes.NewReader(mp4Bytes())); !errors.Is(err, apperrors.ErrVideoTooLarge) {
		t.Errorf("err = %v, want ErrVideoTooLarge", err)
	}
}
