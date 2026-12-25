package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/post/models"
	usermodels "backend/internal/user/models"
)

type PostRepository struct {
	db *gorm.DB
}

func NewPostRepository(db *gorm.DB) *PostRepository {
	return &PostRepository{db: db}
}

// Insert creates the post and its craft tags (resolved from active category
// slugs) in one transaction. ErrInvalidInput if a slug is unknown or inactive.
func (r *PostRepository) Insert(ctx context.Context, post *models.Post, craftSlugs []string, tagNames []string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(post).Error; err != nil {
			return fmt.Errorf("failed to create post: %w", err)
		}
		if err := attachCrafts(tx, post.ID, craftSlugs); err != nil {
			return err
		}
		return attachTags(tx, post.ID, tagNames)
	})
}

// InsertGallery creates a post, its ordered media items and its craft tags in
// one transaction, idempotently. If the post carries a SourceIdempotencyKey that
// already exists, it inserts nothing and returns the existing post with
// created=false — so a retried or double-clicked finalize never makes a second
// post. Each item sets the post id and is created in position order.
func (r *PostRepository) InsertGallery(ctx context.Context, post *models.Post, items []models.PostMedia, craftSlugs []string, tagNames []string) (final *models.Post, created bool, err error) {
	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		create := tx
		if post.SourceIdempotencyKey != nil {
			create = tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "source_idempotency_key"}},
				DoNothing: true,
			})
		}
		result := create.Create(post)
		if result.Error != nil {
			return fmt.Errorf("failed to create post: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			// A post already exists for this idempotency key; load and return it.
			var existing models.Post
			if err := tx.Where("source_idempotency_key = ?", post.SourceIdempotencyKey).First(&existing).Error; err != nil {
				return fmt.Errorf("failed to load existing post for idempotency key: %w", err)
			}
			final, created = &existing, false
			return nil
		}
		for index := range items {
			items[index].PostID = post.ID
		}
		if len(items) > 0 {
			if err := tx.Create(&items).Error; err != nil {
				return fmt.Errorf("failed to create post media: %w", err)
			}
		}
		if err := attachCrafts(tx, post.ID, craftSlugs); err != nil {
			return err
		}
		if err := attachTags(tx, post.ID, tagNames); err != nil {
			return err
		}
		final, created = post, true
		return nil
	})
	if err != nil {
		return nil, false, err
	}
	return final, created, nil
}

// FindByIdempotencyKey returns the post created with this finalize idempotency
// key, or nil if none — the fast path so a double-click doesn't re-adopt bytes.
func (r *PostRepository) FindByIdempotencyKey(ctx context.Context, key string) (*models.Post, error) {
	if _, err := uuid.Parse(key); err != nil {
		return nil, nil
	}
	var post models.Post
	err := r.db.WithContext(ctx).Where("source_idempotency_key = ?", key).First(&post).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to look up post by idempotency key: %w", err)
	}
	return &post, nil
}

// MediaFor returns a post's media items ordered by position (the gallery order).
func (r *PostRepository) MediaFor(ctx context.Context, postID string) ([]models.PostMedia, error) {
	var items []models.PostMedia
	err := r.db.WithContext(ctx).Where("post_id = ?", postID).Order("position").Find(&items).Error
	if err != nil {
		return nil, fmt.Errorf("failed to load post media: %w", err)
	}
	return items, nil
}

// UpdateItemProcessing records the outcome of a video item's background
// processing, then recomputes the post's rollup status and — if the item is the
// cover (position 0) — refreshes the post's cover columns too. All in one tx.
func (r *PostRepository) UpdateItemProcessing(ctx context.Context, mediaID, mediaKey string, thumbnailKey *string, durationSeconds *int, status string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var item models.PostMedia
		if err := tx.Where("id = ?", mediaID).First(&item).Error; err != nil {
			return fmt.Errorf("failed to load post media item: %w", err)
		}
		itemUpdates := map[string]any{"processing_status": status, "media_key": mediaKey}
		if thumbnailKey != nil {
			itemUpdates["thumbnail_key"] = *thumbnailKey
		}
		if durationSeconds != nil {
			itemUpdates["duration_seconds"] = *durationSeconds
		}
		if err := tx.Model(&models.PostMedia{}).Where("id = ?", mediaID).Updates(itemUpdates).Error; err != nil {
			return fmt.Errorf("failed to update post media item: %w", err)
		}

		rollup, err := rollupStatus(tx, item.PostID.String())
		if err != nil {
			return err
		}
		postUpdates := map[string]any{"processing_status": rollup}
		if item.Position == 0 {
			postUpdates["media_key"] = mediaKey
			if thumbnailKey != nil {
				postUpdates["thumbnail_key"] = *thumbnailKey
			}
			if durationSeconds != nil {
				postUpdates["duration_seconds"] = *durationSeconds
			}
		}
		if err := tx.Model(&models.Post{}).Where("id = ?", item.PostID).Updates(postUpdates).Error; err != nil {
			return fmt.Errorf("failed to update post rollup: %w", err)
		}
		return nil
	})
}

// rollupStatus computes a post's overall processing status from its items:
// FAILED if any failed, else PROCESSING if any isn't ready, else READY.
func rollupStatus(tx *gorm.DB, postID string) (string, error) {
	var statuses []string
	if err := tx.Model(&models.PostMedia{}).Where("post_id = ?", postID).Pluck("processing_status", &statuses).Error; err != nil {
		return "", fmt.Errorf("failed to read item statuses: %w", err)
	}
	anyProcessing := false
	for _, status := range statuses {
		if status == config.ProcessingFailed {
			return config.ProcessingFailed, nil
		}
		if status != config.ProcessingReady {
			anyProcessing = true
		}
	}
	if anyProcessing {
		return config.ProcessingProcessing, nil
	}
	return config.ProcessingReady, nil
}

// BackfillPostMedia creates one PostMedia row (position 0) for every post that
// has no media items yet, copying the post's cover columns. It is idempotent —
// posts that already have items are skipped — so it is safe to run at startup.
func (r *PostRepository) BackfillPostMedia(ctx context.Context) (int64, error) {
	result := r.db.WithContext(ctx).Exec(`
		INSERT INTO post_media (id, post_id, position, media_type, media_key, thumbnail_key, duration_seconds, processing_status, created_at, updated_at)
		SELECT gen_random_uuid(), p.id, 0, p.media_type, p.media_key, p.thumbnail_key, p.duration_seconds, p.processing_status, now(), now()
		FROM posts p
		WHERE p.deleted_at IS NULL
		  AND NOT EXISTS (SELECT 1 FROM post_media m WHERE m.post_id = p.id)`)
	if result.Error != nil {
		return 0, fmt.Errorf("failed to backfill post media: %w", result.Error)
	}
	return result.RowsAffected, nil
}

// attachCrafts tags a post with the given active category slugs inside tx.
// ErrInvalidInput if any slug is unknown or inactive.
func attachCrafts(tx *gorm.DB, postID uuid.UUID, craftSlugs []string) error {
	slugs := dedupeNonEmpty(craftSlugs)
	if len(slugs) == 0 {
		return nil
	}
	var categories []usermodels.Category
	if err := tx.Where("is_active AND slug IN ?", slugs).Find(&categories).Error; err != nil {
		return err
	}
	if len(categories) != len(slugs) {
		return apperrors.ErrInvalidInput
	}
	rows := make([]models.PostCategory, 0, len(categories))
	for _, category := range categories {
		rows = append(rows, models.PostCategory{PostID: postID, CategoryID: category.ID})
	}
	return tx.Create(&rows).Error
}

// attachTags links a post to the given already-normalized topic names inside tx,
// creating any topic not yet in the dictionary and bumping its usage_count once
// per newly-linked post. Re-linking the same (post, topic) pair is a no-op, so
// the count stays correct under retries and concurrent first-use.
func attachTags(tx *gorm.DB, postID uuid.UUID, names []string) error {
	for _, name := range names {
		tag := models.Tag{Name: name}
		if err := tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "name"}},
			DoNothing: true,
		}).Create(&tag).Error; err != nil {
			return fmt.Errorf("failed to upsert tag: %w", err)
		}
		if tag.ID == 0 {
			// The topic already existed (insert did nothing); load its id.
			if err := tx.Where("name = ?", name).First(&tag).Error; err != nil {
				return fmt.Errorf("failed to load existing tag: %w", err)
			}
		}
		link := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&models.PostTag{PostID: postID, TagID: tag.ID})
		if link.Error != nil {
			return fmt.Errorf("failed to link tag to post: %w", link.Error)
		}
		if link.RowsAffected == 1 {
			if err := tx.Model(&models.Tag{}).Where("id = ?", tag.ID).
				UpdateColumn("usage_count", gorm.Expr("usage_count + 1")).Error; err != nil {
				return fmt.Errorf("failed to bump tag usage: %w", err)
			}
		}
	}
	return nil
}

// TagsFor returns a post's topic names in the order they were attached.
func (r *PostRepository) TagsFor(ctx context.Context, postID string) ([]string, error) {
	var names []string
	err := r.db.WithContext(ctx).
		Model(&models.Tag{}).
		Joins("JOIN post_tags pt ON pt.tag_id = tags.id").
		Where("pt.post_id = ?", postID).
		Order("pt.created_at, tags.name").
		Pluck("tags.name", &names).Error
	if err != nil {
		return nil, fmt.Errorf("failed to load post tags: %w", err)
	}
	return names, nil
}

// GetByID returns the post, or ErrPostNotFound. Soft-deleted posts are excluded.
func (r *PostRepository) GetByID(ctx context.Context, id string) (*models.Post, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, apperrors.ErrPostNotFound
	}
	var post models.Post
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&post).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperrors.ErrPostNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to load post: %w", err)
	}
	return &post, nil
}

// CategoriesFor returns the active craft categories tagged on a post, ordered.
func (r *PostRepository) CategoriesFor(ctx context.Context, postID string) ([]usermodels.Category, error) {
	var categories []usermodels.Category
	err := r.db.WithContext(ctx).
		Joins("JOIN post_categories pc ON pc.category_id = categories.id").
		Where("pc.post_id = ?", postID).
		Order("categories.sort_order").
		Find(&categories).Error
	if err != nil {
		return nil, fmt.Errorf("failed to load post crafts: %w", err)
	}
	return categories, nil
}

// UpdateProcessing records the outcome of background video processing: the final
// media key (it can change if the video was remuxed), the thumbnail, the
// duration and the new processing status.
func (r *PostRepository) UpdateProcessing(ctx context.Context, postID, mediaKey string, thumbnailKey *string, durationSeconds *int, status string) error {
	updates := map[string]any{
		"processing_status": status,
		"media_key":         mediaKey,
	}
	if thumbnailKey != nil {
		updates["thumbnail_key"] = *thumbnailKey
	}
	if durationSeconds != nil {
		updates["duration_seconds"] = *durationSeconds
	}
	if err := r.db.WithContext(ctx).Model(&models.Post{}).Where("id = ?", postID).Updates(updates).Error; err != nil {
		return fmt.Errorf("failed to update post processing: %w", err)
	}
	return nil
}

// SoftDelete marks the post deleted, or ErrPostNotFound if it is already gone.
func (r *PostRepository) SoftDelete(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Where("id = ?", id).Delete(&models.Post{})
	if result.Error != nil {
		return fmt.Errorf("failed to delete post: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return apperrors.ErrPostNotFound
	}
	return nil
}

func dedupeNonEmpty(values []string) []string {
	seen := make(map[string]bool, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		result = append(result, value)
	}
	return result
}
