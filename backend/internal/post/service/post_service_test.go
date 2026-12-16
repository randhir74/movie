package service

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/google/uuid"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/media"
	"backend/internal/post/models"
	usermodels "backend/internal/user/models"
)

type fakePosts struct {
	post    *models.Post
	crafts  []usermodels.Category
	deleted bool
}

func (f *fakePosts) Insert(_ context.Context, post *models.Post, _ []string) error {
	f.post = post
	return nil
}
func (f *fakePosts) GetByID(_ context.Context, id string) (*models.Post, error) {
	if f.post == nil || f.post.ID.String() != id {
		return nil, apperrors.ErrPostNotFound
	}
	return f.post, nil
}
func (f *fakePosts) CategoriesFor(context.Context, string) ([]usermodels.Category, error) {
	return f.crafts, nil
}
func (f *fakePosts) ListByAuthor(context.Context, string) ([]models.Post, error) { return nil, nil }
func (f *fakePosts) SoftDelete(context.Context, string) error                    { f.deleted = true; return nil }
func (f *fakePosts) UpdateProcessing(context.Context, string, string, *string, *int, string) error {
	return nil
}

type fakeMedia struct{}

func (fakeMedia) StoreRaw(context.Context, string, io.Reader) (media.Asset, error) {
	return media.Asset{Key: "videos/u/x.mp4", ProcessingStatus: config.ProcessingProcessing}, nil
}
func (fakeMedia) Process(_ context.Context, asset media.Asset) (media.Asset, error) {
	return media.Asset{Key: asset.Key, ProcessingStatus: config.ProcessingReady}, nil
}
func (fakeMedia) URL(key string) string                { return "http://media.test/" + key }
func (fakeMedia) Delete(context.Context, string) error { return nil }

type fakeAuthors struct{ user *usermodels.User }

func (f *fakeAuthors) GetByID(context.Context, string) (*usermodels.User, error) {
	return f.user, nil
}

func TestCreatePostPublishesAndReturnsView(t *testing.T) {
	authorID := uuid.New()
	posts := &fakePosts{}
	svc := NewPostService(posts, fakeMedia{}, &fakeAuthors{user: &usermodels.User{ID: authorID}})

	view, err := svc.CreatePost(context.Background(), authorID.String(),
		models.CreatePostInput{MediaType: config.MediaTypeVideo, Caption: "self-tape"}, strings.NewReader("video"))
	if err != nil {
		t.Fatalf("CreatePost: %v", err)
	}
	if view.Post.PublicationStatus != config.PublicationPublished {
		t.Errorf("publication = %s, want PUBLISHED", view.Post.PublicationStatus)
	}
	if view.MediaURL == "" || posts.post == nil {
		t.Errorf("expected a stored post with a media URL")
	}
}

func TestGetPostHiddenWhenNotPublished(t *testing.T) {
	id := uuid.New()
	posts := &fakePosts{post: &models.Post{ID: id, PublicationStatus: config.PublicationRemoved}}
	svc := NewPostService(posts, fakeMedia{}, &fakeAuthors{})

	if _, err := svc.GetPost(context.Background(), id.String()); !errors.Is(err, apperrors.ErrPostNotFound) {
		t.Errorf("err = %v, want ErrPostNotFound", err)
	}
}

func TestDeletePostRejectsNonOwner(t *testing.T) {
	id, owner := uuid.New(), uuid.New()
	posts := &fakePosts{post: &models.Post{ID: id, AuthorUserID: owner}}
	svc := NewPostService(posts, fakeMedia{}, &fakeAuthors{})

	if err := svc.DeletePost(context.Background(), uuid.New().String(), id.String()); !errors.Is(err, apperrors.ErrNotPostOwner) {
		t.Errorf("err = %v, want ErrNotPostOwner", err)
	}
}
