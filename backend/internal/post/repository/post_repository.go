package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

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
func (r *PostRepository) Insert(ctx context.Context, post *models.Post, craftSlugs []string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(post).Error; err != nil {
			return fmt.Errorf("failed to create post: %w", err)
		}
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
			rows = append(rows, models.PostCategory{PostID: post.ID, CategoryID: category.ID})
		}
		return tx.Create(&rows).Error
	})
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
