package repository

import (
	"context"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"backend/internal/user/models"
)

type CategoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

// ListActive returns the categories creators can choose, in display order.
func (r *CategoryRepository) ListActive(ctx context.Context) ([]models.Category, error) {
	var categories []models.Category
	if err := r.db.WithContext(ctx).Where("is_active").Order("sort_order").Find(&categories).Error; err != nil {
		return nil, fmt.Errorf("failed to list categories: %w", err)
	}
	return categories, nil
}

// FindActiveBySlugs returns the active categories with these slugs. Unknown or
// inactive slugs are left out, so the caller compares the counts.
func (r *CategoryRepository) FindActiveBySlugs(ctx context.Context, slugs []string) ([]models.Category, error) {
	var categories []models.Category
	err := r.db.WithContext(ctx).Where("is_active AND slug IN ?", slugs).Order("sort_order").Find(&categories).Error
	if err != nil {
		return nil, fmt.Errorf("failed to find categories: %w", err)
	}
	return categories, nil
}

// AddMissing inserts the categories whose slug isn't stored yet and leaves the
// rest unchanged, so the platform team's later edits are never overwritten.
func (r *CategoryRepository) AddMissing(ctx context.Context, categories []models.Category) error {
	err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "slug"}}, DoNothing: true}).
		Create(&categories).Error
	if err != nil {
		return fmt.Errorf("failed to add categories: %w", err)
	}
	return nil
}
