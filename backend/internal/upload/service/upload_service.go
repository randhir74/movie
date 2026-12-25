// Package service holds the resumable-upload business logic: creating a session,
// reporting the resume offset, appending chunks at the expected offset, and
// reaping abandoned uploads. It depends on small interfaces (a session store and
// a chunk store) so every rule is unit-testable with fakes.
package service

import (
	"context"
	"io"
	"time"

	"github.com/google/uuid"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/upload/models"
)

// reapBatchSize bounds how many expired uploads one reaper pass collects, so a
// large backlog is drained over several ticks rather than in one long scan.
const reapBatchSize = 100

// uploadStore persists upload sessions (implemented by UploadRepository).
type uploadStore interface {
	Insert(ctx context.Context, session *models.UploadSession) error
	GetByID(ctx context.Context, id string) (*models.UploadSession, error)
	UpdateReceived(ctx context.Context, id string, receivedBytes int64, status string, expiresAt time.Time) error
	MarkStatus(ctx context.Context, id, status string) error
	CountInProgress(ctx context.Context, userID string) (int64, error)
	ListExpired(ctx context.Context, now time.Time, limit int) ([]models.UploadSession, error)
}

// chunkStore holds the in-progress bytes (implemented by storage.LocalChunkedStore).
type chunkStore interface {
	CreateUpload(ctx context.Context, key string) error
	AppendChunk(ctx context.Context, key string, atOffset int64, chunk io.Reader) (int64, error)
	UploadSize(ctx context.Context, key string) (int64, error)
	AbortUpload(ctx context.Context, key string) error
}

type UploadService struct {
	uploads       uploadStore
	store         chunkStore
	maxVideoBytes int64
	maxPhotoBytes int64
	ttl           time.Duration
	locks         *keyedMutex
}

func NewUploadService(uploads uploadStore, store chunkStore, maxVideoBytes, maxPhotoBytes int64, ttl time.Duration) *UploadService {
	return &UploadService{uploads: uploads, store: store, maxVideoBytes: maxVideoBytes, maxPhotoBytes: maxPhotoBytes, ttl: ttl, locks: newKeyedMutex()}
}

// MaxBytes is the largest upload this server accepts, across media types
// (advertised via OPTIONS).
func (s *UploadService) MaxBytes() int64 {
	if s.maxPhotoBytes > s.maxVideoBytes {
		return s.maxPhotoBytes
	}
	return s.maxVideoBytes
}

// limitFor returns the size limit and the too-large error for a media type.
func (s *UploadService) limitFor(mediaType string) (int64, error) {
	if mediaType == config.MediaTypePhoto {
		return s.maxPhotoBytes, apperrors.ErrPhotoTooLarge
	}
	return s.maxVideoBytes, apperrors.ErrVideoTooLarge
}

// CreateUpload starts a durable upload session and an empty chunk object.
// mediaType is VIDEO or PHOTO and selects the size limit and later the adopt
// path. ErrInvalidInput if the size is non-positive, ErrVideoTooLarge /
// ErrPhotoTooLarge if it is over the limit, ErrTooManyUploads if the user
// already has too many open.
func (s *UploadService) CreateUpload(ctx context.Context, userID, mediaType string, totalBytes int64, contentType, filename *string) (*models.UploadSession, error) {
	if totalBytes <= 0 {
		return nil, apperrors.ErrInvalidInput
	}
	if mediaType != config.MediaTypeVideo && mediaType != config.MediaTypePhoto {
		return nil, apperrors.ErrInvalidInput
	}
	limit, tooLarge := s.limitFor(mediaType)
	if totalBytes > limit {
		return nil, tooLarge
	}
	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return nil, apperrors.ErrUserNotFound
	}

	inProgress, err := s.uploads.CountInProgress(ctx, userID)
	if err != nil {
		return nil, err
	}
	if inProgress >= config.MaxConcurrentUploadsPerUser {
		return nil, apperrors.ErrTooManyUploads
	}

	id := uuid.New()
	key := config.UploadKeyPrefix + userID + "/" + id.String()
	if err := s.store.CreateUpload(ctx, key); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	session := &models.UploadSession{
		ID:            id,
		UserID:        userUUID,
		MediaType:     mediaType,
		StorageKey:    key,
		TotalBytes:    totalBytes,
		ReceivedBytes: 0,
		Status:        config.UploadStatusInProgress,
		ContentType:   contentType,
		Filename:      filename,
		ExpiresAt:     now.Add(s.ttl),
	}
	if err := s.uploads.Insert(ctx, session); err != nil {
		_ = s.store.AbortUpload(ctx, key) // don't leak the temp object if the row didn't persist
		return nil, err
	}
	return session, nil
}

// GetOffset returns how many bytes the server holds (the resume point) and the
// declared total. ErrUploadNotFound / ErrNotUploadOwner on access failures.
func (s *UploadService) GetOffset(ctx context.Context, userID, id string) (offset int64, total int64, err error) {
	session, err := s.authorizedSession(ctx, userID, id)
	if err != nil {
		return 0, 0, err
	}
	offset, err = s.store.UploadSize(ctx, session.StorageKey)
	if err != nil {
		return 0, 0, err
	}
	return offset, session.TotalBytes, nil
}

// AppendChunk appends one chunk at the expected offset and returns the new
// offset. declaredLength is the chunk's Content-Length (-1 if unknown). The
// append is serialized per upload so two concurrent chunks can't race the
// offset. On an offset mismatch it returns the server's current offset so the
// caller can re-sync, with ErrOffsetConflict.
func (s *UploadService) AppendChunk(ctx context.Context, userID, id string, atOffset int64, chunk io.Reader, declaredLength int64) (int64, error) {
	unlock := s.locks.lock(id)
	defer unlock()

	session, err := s.authorizedSession(ctx, userID, id)
	if err != nil {
		return 0, err
	}
	if session.Status != config.UploadStatusInProgress {
		return 0, apperrors.ErrUploadNotActive
	}

	current, err := s.store.UploadSize(ctx, session.StorageKey)
	if err != nil {
		return 0, err
	}
	if atOffset != current {
		return current, apperrors.ErrOffsetConflict
	}

	remaining := session.TotalBytes - current
	if declaredLength >= 0 && declaredLength > remaining {
		return current, apperrors.ErrInvalidInput // this chunk would exceed the declared total
	}

	// Bound the read so a lying or missing Content-Length can never write past the
	// declared total; extra bytes are simply not read.
	limited := io.LimitReader(chunk, remaining)
	newSize, appendErr := s.store.AppendChunk(ctx, session.StorageKey, atOffset, limited)

	status := session.Status
	if newSize >= session.TotalBytes {
		status = config.UploadStatusCompleted
	}
	// Persist the new size even on a partial write, so the next HEAD is accurate.
	if updateErr := s.uploads.UpdateReceived(ctx, id, newSize, status, time.Now().UTC().Add(s.ttl)); updateErr != nil && appendErr == nil {
		return newSize, updateErr
	}
	if appendErr != nil {
		return newSize, appendErr
	}
	return newSize, nil
}

// ReapExpired deletes the bytes of abandoned uploads and marks them EXPIRED.
// It returns how many it collected. A failure on one upload is skipped so the
// rest are still cleaned.
func (s *UploadService) ReapExpired(ctx context.Context) (int, error) {
	expired, err := s.uploads.ListExpired(ctx, time.Now().UTC(), reapBatchSize)
	if err != nil {
		return 0, err
	}
	reaped := 0
	for i := range expired {
		session := expired[i]
		if err := s.store.AbortUpload(ctx, session.StorageKey); err != nil {
			continue
		}
		if err := s.uploads.MarkStatus(ctx, session.ID.String(), config.UploadStatusExpired); err != nil {
			continue
		}
		reaped++
	}
	return reaped, nil
}

// authorizedSession loads the session and checks the caller owns it.
func (s *UploadService) authorizedSession(ctx context.Context, userID, id string) (*models.UploadSession, error) {
	session, err := s.uploads.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if session.UserID.String() != userID {
		return nil, apperrors.ErrNotUploadOwner
	}
	return session, nil
}
