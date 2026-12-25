package service

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/upload/models"
)

type fakeUploadStore struct {
	sessions   map[string]*models.UploadSession
	inProgress int64
	expired    []models.UploadSession
	status     map[string]string
}

func newFakeUploadStore() *fakeUploadStore {
	return &fakeUploadStore{sessions: map[string]*models.UploadSession{}, status: map[string]string{}}
}

func (f *fakeUploadStore) Insert(_ context.Context, session *models.UploadSession) error {
	f.sessions[session.ID.String()] = session
	return nil
}
func (f *fakeUploadStore) GetByID(_ context.Context, id string) (*models.UploadSession, error) {
	session, ok := f.sessions[id]
	if !ok {
		return nil, apperrors.ErrUploadNotFound
	}
	return session, nil
}
func (f *fakeUploadStore) UpdateReceived(_ context.Context, id string, received int64, status string, _ time.Time) error {
	if session, ok := f.sessions[id]; ok {
		session.ReceivedBytes = received
		session.Status = status
	}
	return nil
}
func (f *fakeUploadStore) MarkStatus(_ context.Context, id, status string) error {
	f.status[id] = status
	if session, ok := f.sessions[id]; ok {
		session.Status = status
	}
	return nil
}
func (f *fakeUploadStore) CountInProgress(context.Context, string) (int64, error) {
	return f.inProgress, nil
}
func (f *fakeUploadStore) ListExpired(context.Context, time.Time, int) ([]models.UploadSession, error) {
	return f.expired, nil
}

// fakeChunkStore keeps each upload's bytes in memory.
type fakeChunkStore struct {
	data map[string][]byte
}

func newFakeChunkStore() *fakeChunkStore { return &fakeChunkStore{data: map[string][]byte{}} }

func (f *fakeChunkStore) CreateUpload(_ context.Context, key string) error {
	if _, ok := f.data[key]; !ok {
		f.data[key] = []byte{}
	}
	return nil
}
func (f *fakeChunkStore) AppendChunk(_ context.Context, key string, atOffset int64, chunk io.Reader) (int64, error) {
	current := int64(len(f.data[key]))
	if atOffset != current {
		return current, apperrors.ErrOffsetConflict
	}
	bytes, err := io.ReadAll(chunk)
	if err != nil {
		return current, err
	}
	f.data[key] = append(f.data[key], bytes...)
	return int64(len(f.data[key])), nil
}
func (f *fakeChunkStore) UploadSize(_ context.Context, key string) (int64, error) {
	return int64(len(f.data[key])), nil
}
func (f *fakeChunkStore) AbortUpload(_ context.Context, key string) error {
	delete(f.data, key)
	return nil
}

const testMaxBytes = 1 << 20

func newTestUploadService() (*UploadService, *fakeUploadStore, *fakeChunkStore) {
	uploads := newFakeUploadStore()
	store := newFakeChunkStore()
	return NewUploadService(uploads, store, testMaxBytes, testMaxBytes, time.Hour), uploads, store
}

func TestCreateUploadRejectsBadSizes(t *testing.T) {
	svc, _, _ := newTestUploadService()
	user := uuid.NewString()

	if _, err := svc.CreateUpload(context.Background(), user, config.MediaTypeVideo, 0, nil, nil); !errors.Is(err, apperrors.ErrInvalidInput) {
		t.Errorf("zero size: err = %v, want ErrInvalidInput", err)
	}
	if _, err := svc.CreateUpload(context.Background(), user, config.MediaTypeVideo, testMaxBytes+1, nil, nil); !errors.Is(err, apperrors.ErrVideoTooLarge) {
		t.Errorf("over limit: err = %v, want ErrVideoTooLarge", err)
	}
}

func TestCreateUploadRejectsTooMany(t *testing.T) {
	svc, uploads, _ := newTestUploadService()
	uploads.inProgress = config.MaxConcurrentUploadsPerUser

	if _, err := svc.CreateUpload(context.Background(), uuid.NewString(), config.MediaTypeVideo, 100, nil, nil); !errors.Is(err, apperrors.ErrTooManyUploads) {
		t.Errorf("err = %v, want ErrTooManyUploads", err)
	}
}

func TestCreateUploadHappyPath(t *testing.T) {
	svc, uploads, store := newTestUploadService()
	user := uuid.NewString()

	session, err := svc.CreateUpload(context.Background(), user, config.MediaTypeVideo, 100, nil, nil)
	if err != nil {
		t.Fatalf("CreateUpload: %v", err)
	}
	if session.Status != config.UploadStatusInProgress || session.ReceivedBytes != 0 {
		t.Errorf("new session = %+v, want IN_PROGRESS at offset 0", session)
	}
	if _, ok := uploads.sessions[session.ID.String()]; !ok {
		t.Errorf("session not persisted")
	}
	if _, ok := store.data[session.StorageKey]; !ok {
		t.Errorf("empty chunk object not created for %s", session.StorageKey)
	}
}

func TestGetOffsetAuthorizes(t *testing.T) {
	svc, _, _ := newTestUploadService()
	owner := uuid.NewString()
	session, _ := svc.CreateUpload(context.Background(), owner, config.MediaTypeVideo, 100, nil, nil)

	if _, _, err := svc.GetOffset(context.Background(), uuid.NewString(), session.ID.String()); !errors.Is(err, apperrors.ErrNotUploadOwner) {
		t.Errorf("stranger: err = %v, want ErrNotUploadOwner", err)
	}
	if _, _, err := svc.GetOffset(context.Background(), owner, uuid.NewString()); !errors.Is(err, apperrors.ErrUploadNotFound) {
		t.Errorf("unknown id: err = %v, want ErrUploadNotFound", err)
	}
}

func TestAppendChunkAdvancesAndCompletes(t *testing.T) {
	svc, _, store := newTestUploadService()
	user := uuid.NewString()
	session, _ := svc.CreateUpload(context.Background(), user, config.MediaTypeVideo, 10, nil, nil)
	id := session.ID.String()

	offset, err := svc.AppendChunk(context.Background(), user, id, 0, strings.NewReader("hello"), 5)
	if err != nil {
		t.Fatalf("first append: %v", err)
	}
	if offset != 5 {
		t.Errorf("offset = %d, want 5", offset)
	}
	if session.Status != config.UploadStatusInProgress {
		t.Errorf("status = %s, want IN_PROGRESS", session.Status)
	}

	offset, err = svc.AppendChunk(context.Background(), user, id, 5, strings.NewReader("world"), 5)
	if err != nil {
		t.Fatalf("second append: %v", err)
	}
	if offset != 10 {
		t.Errorf("offset = %d, want 10", offset)
	}
	if session.Status != config.UploadStatusCompleted {
		t.Errorf("status = %s, want COMPLETED", session.Status)
	}
	if string(store.data[session.StorageKey]) != "helloworld" {
		t.Errorf("stored bytes = %q, want helloworld", store.data[session.StorageKey])
	}
}

func TestAppendChunkRejectsOffsetMismatch(t *testing.T) {
	svc, _, store := newTestUploadService()
	user := uuid.NewString()
	session, _ := svc.CreateUpload(context.Background(), user, config.MediaTypeVideo, 10, nil, nil)

	offset, err := svc.AppendChunk(context.Background(), user, session.ID.String(), 3, strings.NewReader("abc"), 3)
	if !errors.Is(err, apperrors.ErrOffsetConflict) {
		t.Fatalf("err = %v, want ErrOffsetConflict", err)
	}
	if offset != 0 {
		t.Errorf("reported offset = %d, want the true 0", offset)
	}
	if len(store.data[session.StorageKey]) != 0 {
		t.Errorf("a rejected append must write nothing, got %d bytes", len(store.data[session.StorageKey]))
	}
}

func TestAppendChunkRejectsOverLength(t *testing.T) {
	svc, _, _ := newTestUploadService()
	user := uuid.NewString()
	session, _ := svc.CreateUpload(context.Background(), user, config.MediaTypeVideo, 10, nil, nil)

	if _, err := svc.AppendChunk(context.Background(), user, session.ID.String(), 0, strings.NewReader("way too long"), 20); !errors.Is(err, apperrors.ErrInvalidInput) {
		t.Errorf("err = %v, want ErrInvalidInput", err)
	}
}

func TestReapExpiredCleansUp(t *testing.T) {
	svc, uploads, store := newTestUploadService()
	user := uuid.NewString()
	session, _ := svc.CreateUpload(context.Background(), user, config.MediaTypeVideo, 10, nil, nil)
	uploads.expired = []models.UploadSession{*session}

	reaped, err := svc.ReapExpired(context.Background())
	if err != nil {
		t.Fatalf("ReapExpired: %v", err)
	}
	if reaped != 1 {
		t.Errorf("reaped = %d, want 1", reaped)
	}
	if _, ok := store.data[session.StorageKey]; ok {
		t.Errorf("expired upload bytes were not deleted")
	}
	if uploads.status[session.ID.String()] != config.UploadStatusExpired {
		t.Errorf("status = %q, want EXPIRED", uploads.status[session.ID.String()])
	}
}

func TestCreateUploadMediaTypeAndPhotoLimit(t *testing.T) {
	svc, _, _ := newTestUploadService()
	user := uuid.NewString()

	if _, err := svc.CreateUpload(context.Background(), user, config.MediaTypePhoto, testMaxBytes+1, nil, nil); !errors.Is(err, apperrors.ErrPhotoTooLarge) {
		t.Errorf("photo over limit: err = %v, want ErrPhotoTooLarge", err)
	}
	session, err := svc.CreateUpload(context.Background(), user, config.MediaTypePhoto, 100, nil, nil)
	if err != nil {
		t.Fatalf("CreateUpload photo: %v", err)
	}
	if session.MediaType != config.MediaTypePhoto {
		t.Errorf("MediaType = %s, want PHOTO", session.MediaType)
	}
	if _, err := svc.CreateUpload(context.Background(), user, "GIF", 100, nil, nil); !errors.Is(err, apperrors.ErrInvalidInput) {
		t.Errorf("bad media type: err = %v, want ErrInvalidInput", err)
	}
}
