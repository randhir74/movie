package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"backend/internal/user/models"
)

type IdeaRepository struct {
	db *gorm.DB
}

func NewIdeaRepository(db *gorm.DB) *IdeaRepository {
	return &IdeaRepository{db: db}
}

func (r *IdeaRepository) ListAll(ctx context.Context, page, pageSize int) ([]models.Idea, int64, error) {
	var ideas []models.Idea
	var total int64

	offset := (page - 1) * pageSize

	if err := r.db.WithContext(ctx).Model(&models.Idea{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count ideas: %w", err)
	}

	if err := r.db.WithContext(ctx).Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&ideas).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list ideas: %w", err)
	}

	return ideas, total, nil
}

func (r *IdeaRepository) Create(ctx context.Context, userID uuid.UUID, title, description string, tags []string) (*models.Idea, error) {
	if tags == nil {
		tags = []string{}
	}

	idea := &models.Idea{
		ID:          uuid.New(),
		UserID:      userID,
		Title:       title,
		Description: description,
		Tags:        tags,
	}

	if err := r.db.WithContext(ctx).Create(idea).Error; err != nil {
		return nil, fmt.Errorf("failed to create idea: %w", err)
	}

	return idea, nil
}

func (r *IdeaRepository) FindByID(ctx context.Context, id string) (*models.Idea, error) {
	var idea models.Idea
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&idea).Error; err != nil {
		return nil, err
	}
	return &idea, nil
}

func (r *IdeaRepository) DeleteByIDAndUserID(ctx context.Context, id string, userID uuid.UUID) error {
	result := r.db.WithContext(ctx).Where("id = ? AND user_id = ?", id, userID).Delete(&models.Idea{})
	if result.Error != nil {
		return fmt.Errorf("failed to delete idea: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *IdeaRepository) ListByUserID(ctx context.Context, userID uuid.UUID, page, pageSize int) ([]models.Idea, int64, error) {
	var ideas []models.Idea
	var total int64

	offset := (page - 1) * pageSize

	if err := r.db.WithContext(ctx).Model(&models.Idea{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count ideas: %w", err)
	}

	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&ideas).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list ideas: %w", err)
	}

	return ideas, total, nil
}
