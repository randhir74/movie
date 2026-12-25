package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/upload/models"
)

type UploadRepository struct {
	db *gorm.DB
}

func NewUploadRepository(db *gorm.DB) *UploadRepository {
	return &UploadRepository{db: db}
}

// Insert creates a new upload session row.
func (r *UploadRepository) Insert(ctx context.Context, session *models.UploadSession) error {
	if err := r.db.WithContext(ctx).Create(session).Error; err != nil {
		return fmt.Errorf("failed to create upload session: %w", err)
	}
	return nil
}

// GetByID returns the session, or ErrUploadNotFound.
func (r *UploadRepository) GetByID(ctx context.Context, id string) (*models.UploadSession, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, apperrors.ErrUploadNotFound
	}
	var session models.UploadSession
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&session).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperrors.ErrUploadNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to load upload session: %w", err)
	}
	return &session, nil
}

// UpdateReceived records the new durable byte count and status, and pushes the
// expiry out so an actively-progressing upload is never reaped mid-flight.
func (r *UploadRepository) UpdateReceived(ctx context.Context, id string, receivedBytes int64, status string, expiresAt time.Time) error {
	updates := map[string]any{
		"received_bytes": receivedBytes,
		"status":         status,
		"expires_at":     expiresAt,
	}
	if err := r.db.WithContext(ctx).Model(&models.UploadSession{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return fmt.Errorf("failed to update upload session: %w", err)
	}
	return nil
}

// MarkStatus sets only the lifecycle status (e.g. ABORTED, EXPIRED).
func (r *UploadRepository) MarkStatus(ctx context.Context, id, status string) error {
	if err := r.db.WithContext(ctx).Model(&models.UploadSession{}).Where("id = ?", id).Update("status", status).Error; err != nil {
		return fmt.Errorf("failed to update upload status: %w", err)
	}
	return nil
}

// MarkFinalized records that the upload became a post: COMPLETED with its post id.
func (r *UploadRepository) MarkFinalized(ctx context.Context, id string, postID uuid.UUID) error {
	updates := map[string]any{
		"status":  config.UploadStatusCompleted,
		"post_id": postID,
	}
	if err := r.db.WithContext(ctx).Model(&models.UploadSession{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return fmt.Errorf("failed to finalize upload session: %w", err)
	}
	return nil
}

// CountInProgress counts a user's unfinished uploads, to enforce the per-user cap.
func (r *UploadRepository) CountInProgress(ctx context.Context, userID string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.UploadSession{}).
		Where("user_id = ? AND status = ?", userID, config.UploadStatusInProgress).
		Count(&count).Error
	if err != nil {
		return 0, fmt.Errorf("failed to count uploads in progress: %w", err)
	}
	return count, nil
}

// ListExpired returns up to limit unfinished uploads whose expiry has passed,
// for the reaper to clean up.
func (r *UploadRepository) ListExpired(ctx context.Context, now time.Time, limit int) ([]models.UploadSession, error) {
	var sessions []models.UploadSession
	err := r.db.WithContext(ctx).
		Where("status = ? AND expires_at < ?", config.UploadStatusInProgress, now).
		Limit(limit).
		Find(&sessions).Error
	if err != nil {
		return nil, fmt.Errorf("failed to list expired uploads: %w", err)
	}
	return sessions, nil
}
