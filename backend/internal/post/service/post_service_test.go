package service

import (
	"context"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/media"
	"backend/internal/post/models"
	uploadmodels "backend/internal/upload/models"
	usermodels "backend/internal/user/models"
)

type fakePosts struct {
	post            *models.Post
	media           []models.PostMedia
	crafts          []usermodels.Category
	deleted         bool
	byIdem          *models.Post // FindByIdempotencyKey returns this when set
	raceWinner      *models.Post // InsertGallery returns this (created=false) when set
	insertedGallery bool
	attachedTags    []string // the normalized tag names the last insert received
}

func (f *fakePosts) Insert(_ context.Context, post *models.Post, _ []string, tagNames []string) error {
	f.post = post
	f.attachedTags = tagNames
	f.media = []models.PostMedia{{Position: 0, MediaType: post.MediaType, MediaKey: post.MediaKey, ProcessingStatus: post.ProcessingStatus}}
	return nil
}
func (f *fakePosts) InsertGallery(_ context.Context, post *models.Post, items []models.PostMedia, _ []string, tagNames []string) (*models.Post, bool, error) {
	if f.raceWinner != nil {
		return f.raceWinner, false, nil
	}
	f.post = post
	f.media = items
	f.attachedTags = tagNames
	f.insertedGallery = true
	return post, true, nil
}
func (f *fakePosts) FindByIdempotencyKey(context.Context, string) (*models.Post, error) {
	return f.byIdem, nil
}
func (f *fakePosts) GetByID(_ context.Context, id string) (*models.Post, error) {
	if f.post == nil || f.post.ID.String() != id {
		return nil, apperrors.ErrPostNotFound
	}
	return f.post, nil
}
func (f *fakePosts) MediaFor(context.Context, string) ([]models.PostMedia, error) {
	return f.media, nil
}
func (f *fakePosts) CategoriesFor(context.Context, string) ([]usermodels.Category, error) {
	return f.crafts, nil
}
func (f *fakePosts) TagsFor(context.Context, string) ([]string, error) {
	return f.attachedTags, nil
}
func (f *fakePosts) SoftDelete(context.Context, string) error { f.deleted = true; return nil }
func (f *fakePosts) UpdateProcessing(context.Context, string, string, *string, *int, string) error {
	return nil
}
func (f *fakePosts) UpdateItemProcessing(context.Context, string, string, *string, *int, string) error {
	return nil
}

type fakeMedia struct {
	adoptErr error
	deleted  []string
}

func (m *fakeMedia) StoreRaw(context.Context, string, io.Reader) (media.Asset, error) {
	return media.Asset{Key: "videos/u/x.mp4", ProcessingStatus: config.ProcessingProcessing}, nil
}
func (m *fakeMedia) AdoptUpload(_ context.Context, _, mediaType string, open func() (io.ReadCloser, error)) (media.Asset, error) {
	if m.adoptErr != nil {
		return media.Asset{}, m.adoptErr
	}
	if open != nil {
		if reader, err := open(); err == nil {
			_ = reader.Close()
		}
	}
	if mediaType == config.MediaTypePhoto {
		return media.Asset{Key: "post-photos/u/" + uuid.NewString() + ".jpg", ProcessingStatus: config.ProcessingReady}, nil
	}
	return media.Asset{Key: "videos/u/" + uuid.NewString() + ".mp4", ProcessingStatus: config.ProcessingProcessing}, nil
}
func (m *fakeMedia) Process(_ context.Context, asset media.Asset) (media.Asset, error) {
	return media.Asset{Key: asset.Key, ProcessingStatus: config.ProcessingReady}, nil
}
func (m *fakeMedia) URL(key string) string { return "http://media.test/" + key }
func (m *fakeMedia) Delete(_ context.Context, key string) error {
	m.deleted = append(m.deleted, key)
	return nil
}

type fakeAuthors struct{ user *usermodels.User }

func (f *fakeAuthors) GetByID(context.Context, string) (*usermodels.User, error) {
	return f.user, nil
}

type fakeUploads struct {
	sessions  map[string]*uploadmodels.UploadSession
	finalized map[string]uuid.UUID
	status    map[string]string
}

func newFakeUploads(sessions ...*uploadmodels.UploadSession) *fakeUploads {
	byID := map[string]*uploadmodels.UploadSession{}
	for _, session := range sessions {
		byID[session.ID.String()] = session
	}
	return &fakeUploads{sessions: byID, finalized: map[string]uuid.UUID{}, status: map[string]string{}}
}
func (f *fakeUploads) GetByID(_ context.Context, id string) (*uploadmodels.UploadSession, error) {
	session, ok := f.sessions[id]
	if !ok {
		return nil, apperrors.ErrUploadNotFound
	}
	return session, nil
}
func (f *fakeUploads) MarkFinalized(_ context.Context, id string, postID uuid.UUID) error {
	f.finalized[id] = postID
	return nil
}
func (f *fakeUploads) MarkStatus(_ context.Context, id, status string) error {
	f.status[id] = status
	return nil
}

type fakeChunks struct{ aborted int }

func (f *fakeChunks) OpenUpload(context.Context, string) (io.ReadCloser, error) {
	return io.NopCloser(strings.NewReader("media-bytes")), nil
}
func (f *fakeChunks) AbortUpload(context.Context, string) error { f.aborted++; return nil }

func newTestService(posts *fakePosts, m *fakeMedia, authors *fakeAuthors, uploads *fakeUploads, chunks *fakeChunks) *PostService {
	return NewPostService(posts, m, authors, uploads, chunks)
}

func completedSession(owner uuid.UUID, mediaType string) *uploadmodels.UploadSession {
	id := uuid.New()
	return &uploadmodels.UploadSession{
		ID:         id,
		UserID:     owner,
		MediaType:  mediaType,
		StorageKey: "uploads/" + owner.String() + "/" + id.String(),
		TotalBytes: 11,
		Status:     config.UploadStatusCompleted,
	}
}

func TestCreatePostPublishesAndReturnsView(t *testing.T) {
	authorID := uuid.New()
	posts := &fakePosts{}
	svc := newTestService(posts, &fakeMedia{}, &fakeAuthors{user: &usermodels.User{ID: authorID}}, newFakeUploads(), &fakeChunks{})

	view, err := svc.CreatePost(context.Background(), authorID.String(),
		models.CreatePostInput{MediaType: config.MediaTypeVideo, Caption: "self-tape"}, strings.NewReader("video"))
	if err != nil {
		t.Fatalf("CreatePost: %v", err)
	}
	if view.Post.PublicationStatus != config.PublicationPublished {
		t.Errorf("publication = %s, want PUBLISHED", view.Post.PublicationStatus)
	}
	if view.MediaURL == "" || posts.post == nil || len(view.Media) != 1 {
		t.Errorf("expected a stored post with one media item and a URL")
	}
}

func TestGetPostHiddenWhenNotPublished(t *testing.T) {
	id := uuid.New()
	posts := &fakePosts{post: &models.Post{ID: id, PublicationStatus: config.PublicationRemoved}}
	svc := newTestService(posts, &fakeMedia{}, &fakeAuthors{}, newFakeUploads(), &fakeChunks{})

	if _, err := svc.GetPost(context.Background(), id.String()); !errors.Is(err, apperrors.ErrPostNotFound) {
		t.Errorf("err = %v, want ErrPostNotFound", err)
	}
}

func TestDeletePostRejectsNonOwner(t *testing.T) {
	id, owner := uuid.New(), uuid.New()
	posts := &fakePosts{post: &models.Post{ID: id, AuthorUserID: owner}}
	svc := newTestService(posts, &fakeMedia{}, &fakeAuthors{}, newFakeUploads(), &fakeChunks{})

	if err := svc.DeletePost(context.Background(), uuid.New().String(), id.String()); !errors.Is(err, apperrors.ErrNotPostOwner) {
		t.Errorf("err = %v, want ErrNotPostOwner", err)
	}
}

func TestCreatePostFromUploadsRejectsEmpty(t *testing.T) {
	svc := newTestService(&fakePosts{}, &fakeMedia{}, &fakeAuthors{}, newFakeUploads(), &fakeChunks{})
	if _, err := svc.CreatePostFromUploads(context.Background(), uuid.New().String(), nil, "", nil, nil, ""); !errors.Is(err, apperrors.ErrNoMediaItems) {
		t.Errorf("err = %v, want ErrNoMediaItems", err)
	}
}

func TestCreatePostFromUploadsRejectsTooMany(t *testing.T) {
	svc := newTestService(&fakePosts{}, &fakeMedia{}, &fakeAuthors{}, newFakeUploads(), &fakeChunks{})
	items := make([]models.FinalizeItem, config.MaxPostMediaItems+1)
	for i := range items {
		items[i] = models.FinalizeItem{UploadID: uuid.New().String()}
	}
	if _, err := svc.CreatePostFromUploads(context.Background(), uuid.New().String(), items, "", nil, nil, ""); !errors.Is(err, apperrors.ErrTooManyMediaItems) {
		t.Errorf("err = %v, want ErrTooManyMediaItems", err)
	}
}

func TestCreatePostFromUploadsRejectsNonOwner(t *testing.T) {
	owner := uuid.New()
	session := completedSession(owner, config.MediaTypeVideo)
	svc := newTestService(&fakePosts{}, &fakeMedia{}, &fakeAuthors{}, newFakeUploads(session), &fakeChunks{})

	_, err := svc.CreatePostFromUploads(context.Background(), uuid.New().String(),
		[]models.FinalizeItem{{UploadID: session.ID.String()}}, "", nil, nil, "")
	if !errors.Is(err, apperrors.ErrNotUploadOwner) {
		t.Errorf("err = %v, want ErrNotUploadOwner", err)
	}
}

func TestCreatePostFromUploadsRejectsIncomplete(t *testing.T) {
	owner := uuid.New()
	session := completedSession(owner, config.MediaTypeVideo)
	session.Status = config.UploadStatusInProgress
	svc := newTestService(&fakePosts{}, &fakeMedia{}, &fakeAuthors{}, newFakeUploads(session), &fakeChunks{})

	_, err := svc.CreatePostFromUploads(context.Background(), owner.String(),
		[]models.FinalizeItem{{UploadID: session.ID.String()}}, "", nil, nil, "")
	if !errors.Is(err, apperrors.ErrUploadIncomplete) {
		t.Errorf("err = %v, want ErrUploadIncomplete", err)
	}
}

func TestCreatePostFromUploadsHappyMixedOrder(t *testing.T) {
	owner := uuid.New()
	video := completedSession(owner, config.MediaTypeVideo)
	photo := completedSession(owner, config.MediaTypePhoto)
	posts := &fakePosts{}
	uploads := newFakeUploads(video, photo)
	chunks := &fakeChunks{}
	svc := newTestService(posts, &fakeMedia{}, &fakeAuthors{user: &usermodels.User{ID: owner}}, uploads, chunks)

	view, err := svc.CreatePostFromUploads(context.Background(), owner.String(),
		[]models.FinalizeItem{{UploadID: video.ID.String()}, {UploadID: photo.ID.String(), AltText: "a still"}},
		"shoot day", nil, nil, "")
	if err != nil {
		t.Fatalf("CreatePostFromUploads: %v", err)
	}
	if len(posts.media) != 2 || posts.media[0].Position != 0 || posts.media[1].Position != 1 {
		t.Fatalf("expected 2 ordered media items, got %+v", posts.media)
	}
	if posts.media[0].MediaType != config.MediaTypeVideo {
		t.Errorf("cover (item 0) = %s, want VIDEO", posts.media[0].MediaType)
	}
	if posts.post.MediaType != config.MediaTypeVideo || posts.post.MediaCount != 2 {
		t.Errorf("post cover/count = %s/%d, want VIDEO/2", posts.post.MediaType, posts.post.MediaCount)
	}
	if posts.post.ProcessingStatus != config.ProcessingProcessing {
		t.Errorf("rollup = %s, want PROCESSING (a video is processing)", posts.post.ProcessingStatus)
	}
	if len(uploads.finalized) != 2 || chunks.aborted != 2 {
		t.Errorf("expected both uploads finalized (%d) and both chunk stores aborted (%d)", len(uploads.finalized), chunks.aborted)
	}
	if len(view.Media) != 2 {
		t.Errorf("view media = %d, want 2", len(view.Media))
	}
}

func TestCreatePostFromUploadsIdempotentFastPath(t *testing.T) {
	owner := uuid.New()
	existing := &models.Post{ID: uuid.New(), AuthorUserID: owner, MediaType: config.MediaTypeVideo, MediaKey: "videos/u/x.mp4", MediaCount: 1, PublicationStatus: config.PublicationPublished}
	posts := &fakePosts{byIdem: existing}
	svc := newTestService(posts, &fakeMedia{}, &fakeAuthors{user: &usermodels.User{ID: owner}}, newFakeUploads(), &fakeChunks{})

	view, err := svc.CreatePostFromUploads(context.Background(), owner.String(),
		[]models.FinalizeItem{{UploadID: uuid.New().String()}}, "", nil, nil, uuid.New().String())
	if err != nil {
		t.Fatalf("CreatePostFromUploads: %v", err)
	}
	if view.Post.ID != existing.ID {
		t.Errorf("returned %s, want the existing %s", view.Post.ID, existing.ID)
	}
	if posts.insertedGallery {
		t.Errorf("a replay must not insert another post")
	}
}

func TestCreatePostFromUploadsReturnsWinnerOnRace(t *testing.T) {
	owner := uuid.New()
	session := completedSession(owner, config.MediaTypeVideo)
	winner := &models.Post{ID: uuid.New(), AuthorUserID: owner, MediaType: config.MediaTypeVideo, MediaKey: "videos/u/w.mp4", MediaCount: 1, PublicationStatus: config.PublicationPublished}
	posts := &fakePosts{raceWinner: winner}
	fm := &fakeMedia{}
	svc := newTestService(posts, fm, &fakeAuthors{user: &usermodels.User{ID: owner}}, newFakeUploads(session), &fakeChunks{})

	view, err := svc.CreatePostFromUploads(context.Background(), owner.String(),
		[]models.FinalizeItem{{UploadID: session.ID.String()}}, "", nil, nil, uuid.New().String())
	if err != nil {
		t.Fatalf("CreatePostFromUploads: %v", err)
	}
	if view.Post.ID != winner.ID {
		t.Errorf("returned %s, want the race winner %s", view.Post.ID, winner.ID)
	}
	if len(fm.deleted) == 0 {
		t.Errorf("expected the adopted bytes to be deleted when another finalize won")
	}
}

func TestCreatePostFromUploadsAbortsOnUnsupported(t *testing.T) {
	owner := uuid.New()
	session := completedSession(owner, config.MediaTypePhoto)
	uploads := newFakeUploads(session)
	svc := newTestService(&fakePosts{}, &fakeMedia{adoptErr: apperrors.ErrUnsupportedPhoto}, &fakeAuthors{}, uploads, &fakeChunks{})

	_, err := svc.CreatePostFromUploads(context.Background(), owner.String(),
		[]models.FinalizeItem{{UploadID: session.ID.String()}}, "", nil, nil, "")
	if !errors.Is(err, apperrors.ErrUnsupportedPhoto) {
		t.Fatalf("err = %v, want ErrUnsupportedPhoto", err)
	}
	if uploads.status[session.ID.String()] != config.UploadStatusAborted {
		t.Errorf("upload status = %q, want ABORTED", uploads.status[session.ID.String()])
	}
}

func TestCreatePostFromUploadsNormalizesTopics(t *testing.T) {
	owner := uuid.New()
	photo := completedSession(owner, config.MediaTypePhoto)
	posts := &fakePosts{}
	svc := newTestService(posts, &fakeMedia{}, &fakeAuthors{user: &usermodels.User{ID: owner}}, newFakeUploads(photo), &fakeChunks{})

	view, err := svc.CreatePostFromUploads(context.Background(), owner.String(),
		[]models.FinalizeItem{{UploadID: photo.ID.String()}},
		"", nil, []string{"#Noir", "noir", "!!!", "  ", "Short Film"}, "")
	if err != nil {
		t.Fatalf("CreatePostFromUploads: %v", err)
	}
	want := []string{"noir", "short-film"}
	if !reflect.DeepEqual(posts.attachedTags, want) {
		t.Errorf("attached tags = %v, want %v", posts.attachedTags, want)
	}
	if !reflect.DeepEqual(view.Tags, want) {
		t.Errorf("view.Tags = %v, want %v", view.Tags, want)
	}
}

func TestCreatePostFromUploadsNoTopics(t *testing.T) {
	owner := uuid.New()
	photo := completedSession(owner, config.MediaTypePhoto)
	posts := &fakePosts{}
	svc := newTestService(posts, &fakeMedia{}, &fakeAuthors{user: &usermodels.User{ID: owner}}, newFakeUploads(photo), &fakeChunks{})

	if _, err := svc.CreatePostFromUploads(context.Background(), owner.String(),
		[]models.FinalizeItem{{UploadID: photo.ID.String()}}, "", nil, nil, ""); err != nil {
		t.Fatalf("CreatePostFromUploads: %v", err)
	}
	if len(posts.attachedTags) != 0 {
		t.Errorf("attached tags = %v, want empty", posts.attachedTags)
	}
}
