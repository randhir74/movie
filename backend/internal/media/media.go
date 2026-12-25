// Package media stores uploaded videos and resolves their playback URLs. It is a
// facade: LocalMedia keeps files on disk (via storage) and serves them directly
// over HTTP, which is enough for development and testing. A Cloudflare Stream,
// Cloudinary or S3/R2 implementation can replace it later without changing any
// caller — they depend on this package's small interface, not on the storage.
package media

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/google/uuid"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
)

// mediaMagicBytes is how many leading bytes the detectors need to recognise a
// video container or an image from its magic number (WebP needs 12).
const mediaMagicBytes = 12

// Asset is a stored video and the result of processing it.
type Asset struct {
	Key              string
	ProcessingStatus string
	DurationSeconds  *int
	ThumbnailKey     *string
}

// fileStore is the subset of storage.LocalStorage that media needs.
type fileStore interface {
	Save(ctx context.Context, key string, content io.Reader) error
	Open(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
	URL(key string) string
}

// VideoProcessor optionally improves an uploaded video before it is stored:
// moving the MP4 index to the front (+faststart) so the browser can start
// playing after a small chunk instead of downloading the whole file, and reading
// a duration and thumbnail. Processing is best-effort — on any failure the
// original bytes are stored and the video still plays.
type VideoProcessor interface {
	Process(ctx context.Context, raw []byte) (processed []byte, durationSeconds *int, thumbnailJPEG []byte, outputExtension string, err error)
}

// LocalMedia stores videos on disk (via storage) and serves them directly. The
// static /media route supports HTTP range requests, so playback streams in
// chunks with seeking.
type LocalMedia struct {
	files     fileStore
	processor VideoProcessor
	maxBytes  int64
}

func NewLocalMedia(files fileStore, processor VideoProcessor, maxBytes int64) *LocalMedia {
	return &LocalMedia{files: files, processor: processor, maxBytes: maxBytes}
}

// StoreRaw validates the upload and saves the original bytes, returning the key
// with ProcessingStatus = PROCESSING. It does no transcoding, so it returns
// quickly even for a large file; call Process (in the background) to finish it.
// ErrVideoTooLarge if it exceeds the limit, ErrUnsupportedVideo if the bytes are
// not a recognised, browser-playable video.
func (m *LocalMedia) StoreRaw(ctx context.Context, userID string, content io.Reader) (Asset, error) {
	raw, err := io.ReadAll(io.LimitReader(content, m.maxBytes+1))
	if err != nil {
		return Asset{}, fmt.Errorf("failed to read video: %w", err)
	}
	if int64(len(raw)) > m.maxBytes {
		return Asset{}, apperrors.ErrVideoTooLarge
	}
	extension, ok := detectVideoExtension(raw)
	if !ok {
		return Asset{}, apperrors.ErrUnsupportedVideo
	}
	key := config.VideoKeyPrefix + userID + "/" + uuid.NewString() + extension
	if err := m.files.Save(ctx, key, bytes.NewReader(raw)); err != nil {
		return Asset{}, err
	}
	return Asset{Key: key, ProcessingStatus: config.ProcessingProcessing}, nil
}

// AdoptUpload promotes a finished resumable upload into the media store without
// reading it fully into memory (unlike StoreRaw, which is fine only for the
// small single-POST path): it peeks the first bytes to detect the format, then
// streams the rest straight to storage. open returns a fresh reader over the
// finished upload bytes. ErrUnsupportedVideo if the bytes are not a recognised,
// browser-playable video.
func (m *LocalMedia) AdoptUpload(ctx context.Context, userID, mediaType string, open func() (io.ReadCloser, error)) (Asset, error) {
	reader, err := open()
	if err != nil {
		return Asset{}, err
	}
	defer reader.Close()

	header := make([]byte, mediaMagicBytes)
	read, err := io.ReadFull(reader, header)
	switch {
	case errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.EOF):
		header = header[:read] // a file shorter than the magic number; detection will reject it
	case err != nil:
		return Asset{}, fmt.Errorf("failed to read upload: %w", err)
	}

	keyPrefix, extension, status, err := m.classify(mediaType, header)
	if err != nil {
		return Asset{}, err
	}
	key := keyPrefix + userID + "/" + uuid.NewString() + extension
	content := io.MultiReader(bytes.NewReader(header), reader)
	if err := m.files.Save(ctx, key, content); err != nil {
		return Asset{}, err
	}
	return Asset{Key: key, ProcessingStatus: status}, nil
}

// classify picks the storage prefix, file extension and initial processing
// status for a media type, rejecting bytes that aren't a supported format.
// Photos are READY at once (no transcode yet); videos start PROCESSING.
func (m *LocalMedia) classify(mediaType string, header []byte) (keyPrefix, extension, status string, err error) {
	if mediaType == config.MediaTypePhoto {
		extension, ok := detectImageExtension(header)
		if !ok {
			return "", "", "", apperrors.ErrUnsupportedPhoto
		}
		return config.PostPhotoKeyPrefix, extension, config.ProcessingReady, nil
	}
	extension, ok := detectVideoExtension(header)
	if !ok {
		return "", "", "", apperrors.ErrUnsupportedVideo
	}
	return config.VideoKeyPrefix, extension, config.ProcessingProcessing, nil
}

// Process improves an already-stored video best-effort: +faststart remux, a
// duration and a thumbnail. It is safe to run in a background goroutine and
// never fails the post — if anything goes wrong the stored video still plays, so
// it reports READY unless the stored file itself cannot be read.
func (m *LocalMedia) Process(ctx context.Context, asset Asset) (Asset, error) {
	ready := Asset{Key: asset.Key, ProcessingStatus: config.ProcessingReady}

	reader, err := m.files.Open(ctx, asset.Key)
	if err != nil {
		return Asset{Key: asset.Key, ProcessingStatus: config.ProcessingFailed}, err
	}
	raw, err := io.ReadAll(reader)
	_ = reader.Close()
	if err != nil {
		return Asset{Key: asset.Key, ProcessingStatus: config.ProcessingFailed}, err
	}

	processed, duration, thumbnailJPEG, outputExtension, err := m.processor.Process(ctx, raw)
	if err != nil || len(processed) == 0 {
		return ready, nil // keep the original; it still plays
	}

	key := asset.Key
	if outputExtension != "" && !strings.HasSuffix(key, outputExtension) {
		// Remuxed into a different container (e.g. .mov -> .mp4): store under the
		// honest extension and drop the original.
		newKey := strings.TrimSuffix(key, filepath.Ext(key)) + outputExtension
		if err := m.files.Save(ctx, newKey, bytes.NewReader(processed)); err != nil {
			return ready, nil
		}
		_ = m.files.Delete(ctx, key)
		key = newKey
	} else if err := m.files.Save(ctx, key, bytes.NewReader(processed)); err != nil {
		return ready, nil
	}

	var thumbnailKey *string
	if len(thumbnailJPEG) > 0 {
		base := strings.TrimSuffix(strings.TrimPrefix(asset.Key, config.VideoKeyPrefix), filepath.Ext(asset.Key))
		tk := config.VideoThumbnailKeyPrefix + base + ".jpg"
		if err := m.files.Save(ctx, tk, bytes.NewReader(thumbnailJPEG)); err == nil {
			thumbnailKey = &tk
		}
	}

	return Asset{
		Key:              key,
		ProcessingStatus: config.ProcessingReady,
		DurationSeconds:  duration,
		ThumbnailKey:     thumbnailKey,
	}, nil
}

// URL resolves any stored key (video or thumbnail) to its public URL.
func (m *LocalMedia) URL(key string) string { return m.files.URL(key) }

// Delete removes a stored file; deleting a missing key is not an error.
func (m *LocalMedia) Delete(ctx context.Context, key string) error { return m.files.Delete(ctx, key) }

// detectVideoExtension recognises common browser-playable containers from their
// magic bytes (so the check cannot be fooled by the file name) and returns the
// extension to store the file under.
func detectVideoExtension(raw []byte) (string, bool) {
	if len(raw) >= 12 && string(raw[4:8]) == "ftyp" { // MP4 / MOV (ISO base media)
		if strings.HasPrefix(string(raw[8:12]), "qt") {
			return ".mov", true
		}
		return ".mp4", true
	}
	if len(raw) >= 4 && raw[0] == 0x1A && raw[1] == 0x45 && raw[2] == 0xDF && raw[3] == 0xA3 { // WebM / Matroska
		return ".webm", true
	}
	return "", false
}

// detectImageExtension recognises the browser-friendly photo formats from their
// magic bytes. HEIC/HEIF (which also start with an "ftyp" box) is deliberately
// not matched, so it is rejected with a clear message rather than stored as an
// undisplayable file.
func detectImageExtension(raw []byte) (string, bool) {
	if len(raw) >= 3 && raw[0] == 0xFF && raw[1] == 0xD8 && raw[2] == 0xFF { // JPEG
		return ".jpg", true
	}
	if len(raw) >= 8 && raw[0] == 0x89 && raw[1] == 0x50 && raw[2] == 0x4E && raw[3] == 0x47 &&
		raw[4] == 0x0D && raw[5] == 0x0A && raw[6] == 0x1A && raw[7] == 0x0A { // PNG
		return ".png", true
	}
	if len(raw) >= 12 && string(raw[0:4]) == "RIFF" && string(raw[8:12]) == "WEBP" { // WebP
		return ".webp", true
	}
	return "", false
}
