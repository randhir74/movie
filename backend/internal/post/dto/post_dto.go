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

// PostMediaDTO is one item in a post's gallery, in display order.
type PostMediaDTO struct {
	Position         int    `json:"position"`
	MediaType        string `json:"media_type"`
	MediaURL         string `json:"media_url"`
	ThumbnailURL     string `json:"thumbnail_url"`
	DurationSeconds  *int   `json:"duration_seconds"`
	AltText          string `json:"alt_text"`
	ProcessingStatus string `json:"processing_status"`
}

// PostResponse is a post as the watch page and profile grid show it. The
// top-level media fields mirror the cover (item 0); Media is the ordered gallery.
type PostResponse struct {
	ID                string         `json:"id"`
	MediaType         string         `json:"media_type"`
	MediaURL          string         `json:"media_url"`
	ThumbnailURL      string         `json:"thumbnail_url"`
	DurationSeconds   *int           `json:"duration_seconds"`
	MediaCount        int            `json:"media_count"`
	Media             []PostMediaDTO `json:"media"`
	Caption           string         `json:"caption"`
	Crafts            []CraftDTO     `json:"crafts"`
	Tags              []string       `json:"tags"`
	ProcessingStatus  string         `json:"processing_status"`
	PublicationStatus string         `json:"publication_status"`
	PublishedAt       *time.Time     `json:"published_at"`
	CreatedAt         time.Time      `json:"created_at"`
	Author            PostAuthorDTO  `json:"author"`
}

func ToPostResponse(view *service.PostView) PostResponse {
	post := view.Post
	crafts := make([]CraftDTO, 0, len(view.Crafts))
	for _, category := range view.Crafts {
		crafts = append(crafts, CraftDTO{Slug: category.Slug, Name: category.Name})
	}
	topics := view.Tags
	if topics == nil {
		topics = []string{}
	}
	gallery := make([]PostMediaDTO, 0, len(view.Media))
	for _, item := range view.Media {
		gallery = append(gallery, PostMediaDTO{
			Position:         item.Position,
			MediaType:        item.MediaType,
			MediaURL:         item.MediaURL,
			ThumbnailURL:     item.ThumbnailURL,
			DurationSeconds:  item.DurationSeconds,
			AltText:          deref(item.AltText),
			ProcessingStatus: item.ProcessingStatus,
		})
	}
	author := view.Author
	response := PostResponse{
		ID:                post.ID.String(),
		MediaType:         post.MediaType,
		MediaURL:          view.MediaURL,
		ThumbnailURL:      view.ThumbnailURL,
		DurationSeconds:   post.DurationSeconds,
		MediaCount:        post.MediaCount,
		Media:             gallery,
		Caption:           deref(post.Caption),
		Crafts:            crafts,
		Tags:              topics,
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
