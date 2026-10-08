package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"backend/internal/user/models"
	"backend/internal/user/repository"
)

var (
	ErrIdeaNotFound = fmt.Errorf("idea not found")
	ErrNotOwner     = fmt.Errorf("idea not found or not yours")
)

type IdeaService struct {
	ideaRepo *repository.IdeaRepository
}

func NewIdeaService(ideaRepo *repository.IdeaRepository) *IdeaService {
	return &IdeaService{ideaRepo: ideaRepo}
}

func (s *IdeaService) ListAll(ctx context.Context, page, pageSize int) ([]models.Idea, int64, error) {
	return s.ideaRepo.ListAll(ctx, page, pageSize)
}

func (s *IdeaService) Create(ctx context.Context, userID uuid.UUID, title, description string, tags []string) (*models.Idea, error) {
	if title == "" {
		return nil, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}
	return s.ideaRepo.Create(ctx, userID, title, description, tags)
}

func (s *IdeaService) GetByID(ctx context.Context, id string) (*models.Idea, error) {
	idea, err := s.ideaRepo.FindByID(ctx, id)
	if err != nil {
		return nil, ErrIdeaNotFound
	}
	return idea, nil
}

func (s *IdeaService) Delete(ctx context.Context, id string, userID uuid.UUID) error {
	if err := s.ideaRepo.DeleteByIDAndUserID(ctx, id, userID); err != nil {
		return ErrNotOwner
	}
	return nil
}

func (s *IdeaService) ListByUserID(ctx context.Context, userID uuid.UUID, page, pageSize int) ([]models.Idea, int64, error) {
	return s.ideaRepo.ListByUserID(ctx, userID, page, pageSize)
}
