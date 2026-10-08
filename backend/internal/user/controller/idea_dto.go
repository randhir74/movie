package controller

import (
	"time"

	"github.com/google/uuid"

	"backend/internal/user/models"
)

type CreateIdeaRequest struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
}

type IdeaResponse struct {
	ID          uuid.UUID `json:"id"`
	UserID      uuid.UUID `json:"user_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Tags        []string  `json:"tags"`
	CreatedAt   time.Time `json:"created_at"`
}

type IdeaListResponse struct {
	Ideas    []IdeaResponse `json:"ideas"`
	Total    int64          `json:"total"`
	Page     int            `json:"page"`
	PageSize int            `json:"page_size"`
}

func toIdeaResponse(idea *models.Idea) IdeaResponse {
	return IdeaResponse{
		ID:          idea.ID,
		UserID:      idea.UserID,
		Title:       idea.Title,
		Description: idea.Description,
		Tags:        idea.Tags,
		CreatedAt:   idea.CreatedAt,
	}
}

func toIdeaListResponse(ideas []models.Idea, total int64, page, pageSize int) IdeaListResponse {
	resp := IdeaListResponse{
		Ideas:    make([]IdeaResponse, len(ideas)),
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}
	for i, idea := range ideas {
		resp.Ideas[i] = toIdeaResponse(&idea)
	}
	return resp
}
