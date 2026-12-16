package dto

import (
	"strings"
	"time"

	"backend/internal/post/service"
)

// CraftDTO is a craft (category) tag on a post.
type CraftDTO struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

// PostAuthorDTO is the public author summary shown with a post.
type PostAuthorDTO struct {
	UserID              string `json:"user_id"`
	Username            string `json:"username"`
	Name                string `json:"name"`
	PhotoURL            string `json:"photo_url"`
	IsVerified          bool   `json:"is_verified"`
	OpenToOpportunities bool   `json:"open_to_opportunities"`
}

// PostResponse is a post as the watch page and profile grid show it.
type PostResponse struct {
	ID                string        `json:"id"`
	MediaType         string        `json:"media_type"`
	MediaURL          string        `json:"media_url"`
	ThumbnailURL      string        `json:"thumbnail_url"`
	DurationSeconds   *int          `json:"duration_seconds"`
	Caption           string        `json:"caption"`
	Crafts            []CraftDTO    `json:"crafts"`
	ProcessingStatus  string        `json:"processing_status"`
	PublicationStatus string        `json:"publication_status"`
	PublishedAt       *time.Time    `json:"published_at"`
	CreatedAt         time.Time     `json:"created_at"`
	Author            PostAuthorDTO `json:"author"`
}

func ToPostResponse(view *service.PostView) PostResponse {
	post := view.Post
	crafts := make([]CraftDTO, 0, len(view.Crafts))
	for _, category := range view.Crafts {
		crafts = append(crafts, CraftDTO{Slug: category.Slug, Name: category.Name})
	}
	author := view.Author
	response := PostResponse{
		ID:                post.ID.String(),
		MediaType:         post.MediaType,
		MediaURL:          view.MediaURL,
		ThumbnailURL:      view.ThumbnailURL,
		DurationSeconds:   post.DurationSeconds,
		Caption:           deref(post.Caption),
		Crafts:            crafts,
		ProcessingStatus:  post.ProcessingStatus,
		PublicationStatus: post.PublicationStatus,
		PublishedAt:       post.PublishedAt,
		CreatedAt:         post.CreatedAt,
		Author: PostAuthorDTO{
			UserID:              author.ID.String(),
			Username:            deref(author.Username),
			Name:                strings.TrimSpace(deref(author.FirstName) + " " + deref(author.LastName)),
			PhotoURL:            view.AuthorPhotoURL,
			IsVerified:          author.IsIdentityVerified,
			OpenToOpportunities: author.OpenToOpportunities,
		},
	}
	return response
}

func deref(text *string) string {
	if text == nil {
		return ""
	}
	return *text
}
