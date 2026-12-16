// Package models holds the post domain's data: a Post (a photo or video a user
// publishes) and its craft tags.
package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Post is one piece of published content — the portfolio work a user is
// discovered by.
type Post struct {
	ID                uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	AuthorUserID      uuid.UUID `gorm:"type:uuid;not null;index"`
	MediaType         string    `gorm:"not null"` // config.MediaType*
	MediaKey          string    `gorm:"not null"` // storage key of the video/photo
	ThumbnailKey      *string
	DurationSeconds   *int
	Caption           *string
	ProcessingStatus  string `gorm:"not null"`       // config.Processing*
	PublicationStatus string `gorm:"not null;index"` // config.Publication*
	Visibility        string `gorm:"not null"`       // config.Visibility*
	PublishedAt       *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
	DeletedAt         gorm.DeletedAt `gorm:"index"`
}

// PostCategory tags a post with a craft (category). One row per craft.
type PostCategory struct {
	PostID     uuid.UUID `gorm:"type:uuid;primaryKey"`
	CategoryID uint      `gorm:"primaryKey"`
}

// CreatePostInput is what the service needs to create a post; the video itself
// is passed separately as a stream.
type CreatePostInput struct {
	MediaType string
	Caption   string
	Crafts    []string // category slugs
}
