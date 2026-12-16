package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/models"
)

type CreatorRepository struct {
	db *gorm.DB
}

func NewCreatorRepository(db *gorm.DB) *CreatorRepository {
	return &CreatorRepository{db: db}
}

// Create stores a new creator with its categories, social profiles and work
// links in one transaction. The categories must already exist. Returns
// ErrCreatorExists if the user has already applied.
func (r *CreatorRepository) Create(ctx context.Context, creator *models.Creator) error {
	err := r.db.WithContext(ctx).Omit("User", "Categories.*").Create(creator).Error
	if isUniqueViolation(err) {
		return apperrors.ErrCreatorExists
	}
	if err != nil {
		return fmt.Errorf("failed to create creator: %w", err)
	}
	return nil
}

// Get returns the user's creator row with its categories and links in display
// order, or ErrCreatorNotFound.
func (r *CreatorRepository) Get(ctx context.Context, userID string) (*models.Creator, error) {
	var creator models.Creator
	query := r.db.WithContext(ctx).
		Preload("Categories", func(db *gorm.DB) *gorm.DB { return db.Order("sort_order") }).
		Preload("SocialProfiles", func(db *gorm.DB) *gorm.DB { return db.Order("position") }).
		Preload("WorkLinks", func(db *gorm.DB) *gorm.DB { return db.Order("position") })
	if err := firstOrError(query, &creator, apperrors.ErrCreatorNotFound, "user_id = ?", userID); err != nil {
		return nil, err
	}
	return &creator, nil
}

// Status returns the user's creator status, or ErrCreatorNotFound.
func (r *CreatorRepository) Status(ctx context.Context, userID string) (string, error) {
	var creator models.Creator
	if err := firstOrError(r.db.WithContext(ctx).Select("status"), &creator, apperrors.ErrCreatorNotFound, "user_id = ?", userID); err != nil {
		return "", err
	}
	return creator.Status, nil
}

// UpdateCategories replaces the creator's categories and sets their status, in
// one transaction. Only a creator whose status is in editableStatuses is
// changed; otherwise it returns ErrCreatorNotEditable (or ErrCreatorNotFound).
func (r *CreatorRepository) UpdateCategories(ctx context.Context, userID string, categories []models.Category, editableStatuses []string, newStatus func(current string) string) (*models.Creator, error) {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		creator, err := lockEditableCreator(tx, userID, editableStatuses)
		if err != nil {
			return err
		}
		if err := tx.Model(creator).Omit("Categories.*").Association("Categories").Replace(categories); err != nil {
			return fmt.Errorf("failed to replace categories: %w", err)
		}
		if status := newStatus(creator.Status); status != creator.Status {
			return tx.Model(creator).Updates(map[string]any{"status": status, "submitted_at": time.Now()}).Error
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return r.Get(ctx, userID)
}

// AddSocialProfile appends a social profile after the creator's others. Returns
// ErrLinkLimitReached if they already have maxCount.
func (r *CreatorRepository) AddSocialProfile(ctx context.Context, profile *models.CreatorSocialProfile, editableStatuses []string, maxCount int) error {
	return r.addLink(ctx, profile.UserID, &models.CreatorSocialProfile{}, editableStatuses, maxCount, func(tx *gorm.DB, position int) error {
		profile.ID = uuid.New()
		profile.Position = position
		return tx.Create(profile).Error
	})
}

// AddWorkLink appends a work link after the creator's others. Returns
// ErrLinkLimitReached if they already have maxCount.
func (r *CreatorRepository) AddWorkLink(ctx context.Context, link *models.CreatorWorkLink, editableStatuses []string, maxCount int) error {
	return r.addLink(ctx, link.UserID, &models.CreatorWorkLink{}, editableStatuses, maxCount, func(tx *gorm.DB, position int) error {
		link.ID = uuid.New()
		link.Position = position
		return tx.Create(link).Error
	})
}

// UpdateSocialProfile changes one of the creator's social profiles. Returns
// ErrLinkNotFound if it isn't theirs.
func (r *CreatorRepository) UpdateSocialProfile(ctx context.Context, profile *models.CreatorSocialProfile, editableStatuses []string) error {
	return r.updateLink(ctx, profile.UserID, profile.ID, profile, editableStatuses, map[string]any{
		"platform": profile.Platform,
		"url":      profile.URL,
	})
}

// UpdateWorkLink changes one of the creator's work links. Returns
// ErrLinkNotFound if it isn't theirs.
func (r *CreatorRepository) UpdateWorkLink(ctx context.Context, link *models.CreatorWorkLink, editableStatuses []string) error {
	return r.updateLink(ctx, link.UserID, link.ID, link, editableStatuses, map[string]any{
		"url":           link.URL,
		"title":         link.Title,
		"thumbnail_url": link.ThumbnailURL,
	})
}

// DeleteSocialProfile removes one of the creator's social profiles. Returns
// ErrLastLinkRequired if it is their only link of either kind.
func (r *CreatorRepository) DeleteSocialProfile(ctx context.Context, userID, profileID string, editableStatuses []string) error {
	return r.deleteLink(ctx, userID, profileID, &models.CreatorSocialProfile{}, editableStatuses)
}

// DeleteWorkLink removes one of the creator's work links. Returns
// ErrLastLinkRequired if it is their only link of either kind.
func (r *CreatorRepository) DeleteWorkLink(ctx context.Context, userID, linkID string, editableStatuses []string) error {
	return r.deleteLink(ctx, userID, linkID, &models.CreatorWorkLink{}, editableStatuses)
}

// addLink locks the creator row so concurrent additions can't pass the limit,
// then inserts the link at the next position.
func (r *CreatorRepository) addLink(ctx context.Context, userID uuid.UUID, model any, editableStatuses []string, maxCount int, insert func(tx *gorm.DB, position int) error) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if _, err := lockEditableCreator(tx, userID.String(), editableStatuses); err != nil {
			return err
		}
		var stats struct {
			Count       int64
			MaxPosition int
		}
		err := tx.Model(model).Select("COUNT(*) AS count, COALESCE(MAX(position), 0) AS max_position").
			Where("user_id = ?", userID).Scan(&stats).Error
		if err != nil {
			return fmt.Errorf("failed to count links: %w", err)
		}
		if stats.Count >= int64(maxCount) {
			return apperrors.ErrLinkLimitReached
		}
		if err := insert(tx, stats.MaxPosition+1); err != nil {
			return fmt.Errorf("failed to add link: %w", err)
		}
		return nil
	})
}

// updateLink changes the link with linkID if userID owns it, and reads the
// updated row back into link. The ID is always filtered explicitly: GORM drops
// the primary-key condition for a zero UUID, which would update every link of
// the creator.
func (r *CreatorRepository) updateLink(ctx context.Context, userID, linkID uuid.UUID, link any, editableStatuses []string, changes map[string]any) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if _, err := lockEditableCreator(tx, userID.String(), editableStatuses); err != nil {
			return err
		}
		result := tx.Model(link).Clauses(clause.Returning{}).Where("id = ? AND user_id = ?", linkID, userID).Updates(changes)
		if result.Error != nil {
			return fmt.Errorf("failed to update link: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return apperrors.ErrLinkNotFound
		}
		return nil
	})
}

// deleteLink locks the creator row so two deletions can't together remove the
// last link.
func (r *CreatorRepository) deleteLink(ctx context.Context, userID, linkID string, model any, editableStatuses []string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if _, err := lockEditableCreator(tx, userID, editableStatuses); err != nil {
			return err
		}
		var socialCount, workCount int64
		if err := tx.Model(&models.CreatorSocialProfile{}).Where("user_id = ?", userID).Count(&socialCount).Error; err != nil {
			return fmt.Errorf("failed to count links: %w", err)
		}
		if err := tx.Model(&models.CreatorWorkLink{}).Where("user_id = ?", userID).Count(&workCount).Error; err != nil {
			return fmt.Errorf("failed to count links: %w", err)
		}
		result := tx.Where("id = ? AND user_id = ?", linkID, userID).Delete(model)
		if result.Error != nil {
			return fmt.Errorf("failed to delete link: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return apperrors.ErrLinkNotFound
		}
		if socialCount+workCount <= 1 {
			return apperrors.ErrLastLinkRequired // rolls the delete back
		}
		return nil
	})
}

// lockEditableCreator loads the creator row FOR UPDATE and checks its status.
func lockEditableCreator(tx *gorm.DB, userID string, editableStatuses []string) (*models.Creator, error) {
	var creator models.Creator
	if err := firstOrError(tx.Clauses(clause.Locking{Strength: "UPDATE"}), &creator, apperrors.ErrCreatorNotFound, "user_id = ?", userID); err != nil {
		return nil, err
	}
	for _, status := range editableStatuses {
		if creator.Status == status {
			return &creator, nil
		}
	}
	return nil, apperrors.ErrCreatorNotEditable
}
