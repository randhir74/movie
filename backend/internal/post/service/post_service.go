package service

import (
	"context"
	"io"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/media"
	"backend/internal/post/models"
	usermodels "backend/internal/user/models"
)

// postStore persists posts (implemented by PostRepository).
type postStore interface {
	Insert(ctx context.Context, post *models.Post, craftSlugs []string) error
	GetByID(ctx context.Context, id string) (*models.Post, error)
	CategoriesFor(ctx context.Context, postID string) ([]usermodels.Category, error)
	UpdateProcessing(ctx context.Context, postID, mediaKey string, thumbnailKey *string, durationSeconds *int, status string) error
	SoftDelete(ctx context.Context, id string) error
}

// videoMedia stores videos and resolves their URLs (implemented by media.LocalMedia).
type videoMedia interface {
	StoreRaw(ctx context.Context, userID string, content io.Reader) (media.Asset, error)
	Process(ctx context.Context, asset media.Asset) (media.Asset, error)
	URL(key string) string
	Delete(ctx context.Context, key string) error
}

// processingTimeout bounds background transcoding of one upload.
const processingTimeout = 15 * time.Minute

// authorReader loads the author of a post (implemented by UserRepository).
type authorReader interface {
	GetByID(ctx context.Context, userID string) (*usermodels.User, error)
}

type PostService struct {
	posts   postStore
	media   videoMedia
	authors authorReader
}

func NewPostService(posts postStore, videos videoMedia, authors authorReader) *PostService {
	return &PostService{posts: posts, media: videos, authors: authors}
}

// PostView is a post with its URLs, author and crafts resolved for the API.
type PostView struct {
	Post           *models.Post
	MediaURL       string
	ThumbnailURL   string
	Author         *usermodels.User
	AuthorPhotoURL string
	Crafts         []usermodels.Category
}

// CreatePost stores the uploaded video and publishes a post (instant publish in
// Phase-1). On a database failure the stored file is removed so nothing is
// orphaned.
func (s *PostService) CreatePost(ctx context.Context, authorID string, input models.CreatePostInput, video io.Reader) (*PostView, error) {
	if input.MediaType != config.MediaTypeVideo {
		return nil, apperrors.ErrInvalidInput // Phase-1: video only via this path
	}
	authorUUID, err := uuid.Parse(authorID)
	if err != nil {
		return nil, apperrors.ErrUserNotFound
	}

	asset, err := s.media.StoreRaw(ctx, authorID, video)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	post := &models.Post{
		ID:                uuid.New(),
		AuthorUserID:      authorUUID,
		MediaType:         config.MediaTypeVideo,
		MediaKey:          asset.Key,
		ThumbnailKey:      asset.ThumbnailKey,
		DurationSeconds:   asset.DurationSeconds,
		Caption:           nilIfEmpty(strings.TrimSpace(input.Caption)),
		ProcessingStatus:  asset.ProcessingStatus,
		PublicationStatus: config.PublicationPublished,
		Visibility:        config.VisibilityPublic,
		PublishedAt:       &now,
	}
	if err := s.posts.Insert(ctx, post, input.Crafts); err != nil {
		_ = s.media.Delete(ctx, asset.Key)
		return nil, err
	}
	// Transcode off the request path so a large upload returns immediately; the
	// client polls the post until processing_status flips to READY.
	go s.processInBackground(post.ID.String(), asset)
	return s.view(ctx, post)
}

// processInBackground finishes video processing after the upload response has
// been sent, then records the result on the post. It uses its own context
// because the request's is already cancelled.
func (s *PostService) processInBackground(postID string, asset media.Asset) {
	ctx, cancel := context.WithTimeout(context.Background(), processingTimeout)
	defer cancel()

	processed, err := s.media.Process(ctx, asset)
	if err != nil {
		log.Printf("post %s: video processing failed: %v", postID, err)
		_ = s.posts.UpdateProcessing(ctx, postID, asset.Key, nil, nil, config.ProcessingFailed)
		return
	}
	if err := s.posts.UpdateProcessing(ctx, postID, processed.Key, processed.ThumbnailKey, processed.DurationSeconds, config.ProcessingReady); err != nil {
		log.Printf("post %s: recording processing result failed: %v", postID, err)
	}
}

// GetPost returns a published post's view, or ErrPostNotFound.
func (s *PostService) GetPost(ctx context.Context, id string) (*PostView, error) {
	post, err := s.posts.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if post.PublicationStatus != config.PublicationPublished {
		return nil, apperrors.ErrPostNotFound
	}
	return s.view(ctx, post)
}

// DeletePost soft-deletes the caller's own post. ErrNotPostOwner otherwise.
func (s *PostService) DeletePost(ctx context.Context, userID, id string) error {
	post, err := s.posts.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if post.AuthorUserID.String() != userID {
		return apperrors.ErrNotPostOwner
	}
	return s.posts.SoftDelete(ctx, id)
}

func (s *PostService) view(ctx context.Context, post *models.Post) (*PostView, error) {
	crafts, err := s.posts.CategoriesFor(ctx, post.ID.String())
	if err != nil {
		return nil, err
	}
	author, err := s.authors.GetByID(ctx, post.AuthorUserID.String())
	if err != nil {
		return nil, err
	}
	view := &PostView{
		Post:     post,
		MediaURL: s.media.URL(post.MediaKey),
		Author:   author,
		Crafts:   crafts,
	}
	if post.ThumbnailKey != nil {
		view.ThumbnailURL = s.media.URL(*post.ThumbnailKey)
	}
	if author.PhotoKey != nil {
		view.AuthorPhotoURL = s.media.URL(*author.PhotoKey)
	}
	return view, nil
}

func nilIfEmpty(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
