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

func TestDetectImageExtension(t *testing.T) {
	cases := []struct {
		name   string
		header []byte
		want   string
		ok     bool
	}{
		{"jpeg", []byte{0xFF, 0xD8, 0xFF, 0xE0}, ".jpg", true},
		{"png", []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}, ".png", true},
		{"webp", append([]byte("RIFF\x00\x00\x00\x00"), []byte("WEBP")...), ".webp", true},
		{"heic ftyp is rejected", append([]byte{0, 0, 0, 0x18}, []byte("ftypheic")...), "", false},
		{"too short", []byte{0xFF}, "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := detectImageExtension(tc.header)
			if got != tc.want || ok != tc.ok {
				t.Errorf("detectImageExtension = (%q,%v), want (%q,%v)", got, ok, tc.want, tc.ok)
			}
		})
	}
}
