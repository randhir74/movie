package service

import (
	"context"
	"errors"
	"io"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/common-pkg/tags"
	"backend/internal/media"
	"backend/internal/post/models"
	uploadmodels "backend/internal/upload/models"
	usermodels "backend/internal/user/models"
)

// postStore persists posts (implemented by PostRepository).
type postStore interface {
	Insert(ctx context.Context, post *models.Post, craftSlugs []string, tagNames []string) error
	InsertGallery(ctx context.Context, post *models.Post, items []models.PostMedia, craftSlugs []string, tagNames []string) (final *models.Post, created bool, err error)
	FindByIdempotencyKey(ctx context.Context, key string) (*models.Post, error)
	GetByID(ctx context.Context, id string) (*models.Post, error)
	MediaFor(ctx context.Context, postID string) ([]models.PostMedia, error)
	CategoriesFor(ctx context.Context, postID string) ([]usermodels.Category, error)
	TagsFor(ctx context.Context, postID string) ([]string, error)
	UpdateProcessing(ctx context.Context, postID, mediaKey string, thumbnailKey *string, durationSeconds *int, status string) error
	UpdateItemProcessing(ctx context.Context, mediaID, mediaKey string, thumbnailKey *string, durationSeconds *int, status string) error
	SoftDelete(ctx context.Context, id string) error
}

// videoMedia stores media and resolves their URLs (implemented by media.LocalMedia).
type videoMedia interface {
	StoreRaw(ctx context.Context, userID string, content io.Reader) (media.Asset, error)
	AdoptUpload(ctx context.Context, userID, mediaType string, open func() (io.ReadCloser, error)) (media.Asset, error)
	Process(ctx context.Context, asset media.Asset) (media.Asset, error)
	URL(key string) string
	Delete(ctx context.Context, key string) error
}

// uploadReader reads and finalizes resumable upload sessions (implemented by
// upload/repository.UploadRepository).
type uploadReader interface {
	GetByID(ctx context.Context, id string) (*uploadmodels.UploadSession, error)
	MarkFinalized(ctx context.Context, id string, postID uuid.UUID) error
	MarkStatus(ctx context.Context, id, status string) error
}

// chunkReader reads and disposes of an upload's stored chunk bytes (implemented
// by storage.LocalChunkedStore).
type chunkReader interface {
	OpenUpload(ctx context.Context, key string) (io.ReadCloser, error)
	AbortUpload(ctx context.Context, key string) error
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
	uploads uploadReader
	chunks  chunkReader
}

func NewPostService(posts postStore, videos videoMedia, authors authorReader, uploads uploadReader, chunks chunkReader) *PostService {
	return &PostService{posts: posts, media: videos, authors: authors, uploads: uploads, chunks: chunks}
}

// MediaItem is one gallery item with its URLs resolved for the API.
type MediaItem struct {
	Position         int
	MediaType        string
	MediaURL         string
	ThumbnailURL     string
	DurationSeconds  *int
	Width            *int
	Height           *int
	AltText          *string
	ProcessingStatus string
}

// PostView is a post with its URLs, author, crafts and ordered media resolved
// for the API. MediaURL/ThumbnailURL mirror the cover (item 0) for compatibility.
type PostView struct {
	Post           *models.Post
	MediaURL       string
	ThumbnailURL   string
	Media          []MediaItem
	Author         *usermodels.User
	AuthorPhotoURL string
	Crafts         []usermodels.Category
	Tags           []string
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
		MediaCount:        1,
		Caption:           nilIfEmpty(strings.TrimSpace(input.Caption)),
		ProcessingStatus:  asset.ProcessingStatus,
		PublicationStatus: config.PublicationPublished,
		Visibility:        config.VisibilityPublic,
		PublishedAt:       &now,
	}
	if err := s.posts.Insert(ctx, post, input.Crafts, tags.Normalize(input.Tags)); err != nil {
		_ = s.media.Delete(ctx, asset.Key)
		return nil, err
	}
	// Transcode off the request path so a large upload returns immediately; the
	// client polls the post until processing_status flips to READY.
	go s.processInBackground(post.ID.String(), asset)
	return s.view(ctx, post)
}

// adoptedItem pairs a built PostMedia row with the upload it came from and its
// adopted asset, so the caller can mark the upload finalized and kick off
// per-item video processing after the post is created.
type adoptedItem struct {
	media    models.PostMedia
	uploadID string
	storage  string
	asset    media.Asset
}

// CreatePostFromUploads turns a set of finished resumable uploads into one
// published gallery post, in the given order, exactly once. idempotencyKey (if
// provided) makes a retried or double-clicked finalize return the same post
// rather than creating a duplicate.
func (s *PostService) CreatePostFromUploads(ctx context.Context, userID string, items []models.FinalizeItem, caption string, crafts []string, topics []string, idempotencyKey string) (*PostView, error) {
	if len(items) == 0 {
		return nil, apperrors.ErrNoMediaItems
	}
	if len(items) > config.MaxPostMediaItems {
		return nil, apperrors.ErrTooManyMediaItems
	}

	// Fast path: a prior finalize with this key already made the post.
	var idempotencyUUID *uuid.UUID
	if trimmed := strings.TrimSpace(idempotencyKey); trimmed != "" {
		parsed, err := uuid.Parse(trimmed)
		if err != nil {
			return nil, apperrors.ErrInvalidInput
		}
		idempotencyUUID = &parsed
		if existing, err := s.posts.FindByIdempotencyKey(ctx, trimmed); err != nil {
			return nil, err
		} else if existing != nil {
			return s.view(ctx, existing)
		}
	}

	adopted, authorID, err := s.adoptItems(ctx, userID, items)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	cover := adopted[0].media
	post := &models.Post{
		ID:                   uuid.New(),
		AuthorUserID:         authorID,
		MediaType:            cover.MediaType,
		MediaKey:             cover.MediaKey,
		ThumbnailKey:         cover.ThumbnailKey,
		DurationSeconds:      cover.DurationSeconds,
		MediaCount:           len(adopted),
		Caption:              nilIfEmpty(strings.TrimSpace(caption)),
		ProcessingStatus:     rollupOf(adopted),
		PublicationStatus:    config.PublicationPublished,
		Visibility:           config.VisibilityPublic,
		PublishedAt:          &now,
		SourceIdempotencyKey: idempotencyUUID,
	}
	mediaRows := make([]models.PostMedia, 0, len(adopted))
	for _, item := range adopted {
		mediaRows = append(mediaRows, item.media)
	}

	finalPost, created, err := s.posts.InsertGallery(ctx, post, mediaRows, crafts, tags.Normalize(topics))
	if err != nil {
		s.deleteAssets(ctx, adopted)
		return nil, err
	}
	if !created {
		// A concurrent finalize won with the same idempotency key; drop the bytes
		// we just adopted and return the winner.
		s.deleteAssets(ctx, adopted)
		return s.view(ctx, finalPost)
	}

	for _, item := range adopted {
		_ = s.uploads.MarkFinalized(ctx, item.uploadID, finalPost.ID)
		_ = s.chunks.AbortUpload(ctx, item.storage)
		if item.media.MediaType == config.MediaTypeVideo {
			go s.processItemInBackground(item.media.ID.String(), item.asset)
		}
	}
	return s.view(ctx, finalPost)
}

// adoptItems validates each upload belongs to the caller and is complete, then
// adopts its bytes into the media store, returning the built items in order and
// the common author id. On any failure it deletes what it already adopted.
func (s *PostService) adoptItems(ctx context.Context, userID string, items []models.FinalizeItem) ([]adoptedItem, uuid.UUID, error) {
	authorUUID, err := uuid.Parse(userID)
	if err != nil {
		return nil, uuid.Nil, apperrors.ErrUserNotFound
	}

	adopted := make([]adoptedItem, 0, len(items))
	for position, item := range items {
		session, err := s.uploads.GetByID(ctx, strings.TrimSpace(item.UploadID))
		if err != nil {
			s.deleteAssets(ctx, adopted)
			return nil, uuid.Nil, err
		}
		if session.UserID.String() != userID {
			s.deleteAssets(ctx, adopted)
			return nil, uuid.Nil, apperrors.ErrNotUploadOwner
		}
		if session.Status != config.UploadStatusCompleted {
			s.deleteAssets(ctx, adopted)
			return nil, uuid.Nil, apperrors.ErrUploadIncomplete
		}

		storageKey := session.StorageKey
		asset, err := s.media.AdoptUpload(ctx, userID, session.MediaType, func() (io.ReadCloser, error) {
			return s.chunks.OpenUpload(ctx, storageKey)
		})
		if err != nil {
			if errors.Is(err, apperrors.ErrUnsupportedVideo) || errors.Is(err, apperrors.ErrUnsupportedPhoto) {
				_ = s.uploads.MarkStatus(ctx, session.ID.String(), config.UploadStatusAborted)
			}
			s.deleteAssets(ctx, adopted)
			return nil, uuid.Nil, err
		}
		adopted = append(adopted, adoptedItem{
			media: models.PostMedia{
				ID:               uuid.New(),
				Position:         position,
				MediaType:        session.MediaType,
				MediaKey:         asset.Key,
				ThumbnailKey:     asset.ThumbnailKey,
				DurationSeconds:  asset.DurationSeconds,
				AltText:          nilIfEmpty(strings.TrimSpace(item.AltText)),
				ProcessingStatus: asset.ProcessingStatus,
				SourceUploadID:   &session.ID,
			},
			uploadID: session.ID.String(),
			storage:  storageKey,
			asset:    asset,
		})
	}
	return adopted, authorUUID, nil
}

func (s *PostService) deleteAssets(ctx context.Context, adopted []adoptedItem) {
	for _, item := range adopted {
		_ = s.media.Delete(ctx, item.media.MediaKey)
	}
}

// rollupOf is the post's processing status from its freshly-adopted items:
// FAILED if any failed, else PROCESSING if any isn't ready, else READY.
func rollupOf(adopted []adoptedItem) string {
	anyProcessing := false
	for _, item := range adopted {
		if item.media.ProcessingStatus == config.ProcessingFailed {
			return config.ProcessingFailed
		}
		if item.media.ProcessingStatus != config.ProcessingReady {
			anyProcessing = true
		}
	}
	if anyProcessing {
		return config.ProcessingProcessing
	}
	return config.ProcessingReady
}

// processItemInBackground finishes one video item's processing after the
// response has been sent, then records the result (which also refreshes the
// post's rollup status). Its own context because the request's is cancelled.
func (s *PostService) processItemInBackground(mediaID string, asset media.Asset) {
	ctx, cancel := context.WithTimeout(context.Background(), processingTimeout)
	defer cancel()

	processed, err := s.media.Process(ctx, asset)
	if err != nil {
		log.Printf("post media %s: video processing failed: %v", mediaID, err)
		_ = s.posts.UpdateItemProcessing(ctx, mediaID, asset.Key, nil, nil, config.ProcessingFailed)
		return
	}
	if err := s.posts.UpdateItemProcessing(ctx, mediaID, processed.Key, processed.ThumbnailKey, processed.DurationSeconds, config.ProcessingReady); err != nil {
		log.Printf("post media %s: recording processing result failed: %v", mediaID, err)
	}
}

// processInBackground finishes video processing for the single-upload direct
// path, then records the result on the post itself.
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
	topics, err := s.posts.TagsFor(ctx, post.ID.String())
	if err != nil {
		return nil, err
	}
	author, err := s.authors.GetByID(ctx, post.AuthorUserID.String())
	if err != nil {
		return nil, err
	}
	mediaItems, err := s.resolveMedia(ctx, post)
	if err != nil {
		return nil, err
	}
	view := &PostView{
		Post:     post,
		MediaURL: s.media.URL(post.MediaKey),
		Media:    mediaItems,
		Author:   author,
		Crafts:   crafts,
		Tags:     topics,
	}
	if post.ThumbnailKey != nil {
		view.ThumbnailURL = s.media.URL(*post.ThumbnailKey)
	}
	if author.PhotoKey != nil {
		view.AuthorPhotoURL = s.media.URL(*author.PhotoKey)
	}
	return view, nil
}

// resolveMedia loads the post's gallery items with URLs resolved. A post with no
// item rows (a direct single-upload post, or one not yet backfilled) falls back
// to a single item synthesised from the post's own cover columns, so every post
// renders as a gallery of at least one item.
func (s *PostService) resolveMedia(ctx context.Context, post *models.Post) ([]MediaItem, error) {
	items, err := s.posts.MediaFor(ctx, post.ID.String())
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return []MediaItem{{
			Position:         0,
			MediaType:        post.MediaType,
			MediaURL:         s.media.URL(post.MediaKey),
			ThumbnailURL:     s.urlOrEmpty(post.ThumbnailKey),
			DurationSeconds:  post.DurationSeconds,
			ProcessingStatus: post.ProcessingStatus,
		}}, nil
	}
	resolved := make([]MediaItem, 0, len(items))
	for i := range items {
		item := items[i]
		resolved = append(resolved, MediaItem{
			Position:         item.Position,
			MediaType:        item.MediaType,
			MediaURL:         s.media.URL(item.MediaKey),
			ThumbnailURL:     s.urlOrEmpty(item.ThumbnailKey),
			DurationSeconds:  item.DurationSeconds,
			Width:            item.Width,
			Height:           item.Height,
			AltText:          item.AltText,
			ProcessingStatus: item.ProcessingStatus,
		})
	}
	return resolved, nil
}

func (s *PostService) urlOrEmpty(key *string) string {
	if key == nil {
		return ""
	}
	return s.media.URL(*key)
}

func nilIfEmpty(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
