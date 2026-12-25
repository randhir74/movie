// Package models holds the post domain's data: a Post (a photo or video a user
// publishes) and its craft tags.
package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Post is one piece of published content — an ordered gallery of one or more
// media items — the portfolio work a user is discovered by. The MediaKey /
// ThumbnailKey / DurationSeconds / MediaType fields mirror the COVER item
// (position 0) so feeds and grids can read a post's cover cheaply without
// loading its items; ProcessingStatus is the rollup across all items.
type Post struct {
	ID                uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	AuthorUserID      uuid.UUID `gorm:"type:uuid;not null;index"`
	MediaType         string    `gorm:"not null"` // cover item's config.MediaType*
	MediaKey          string    `gorm:"not null"` // cover item's storage key
	ThumbnailKey      *string   // cover item's thumbnail
	DurationSeconds   *int      // cover item's duration
	MediaCount        int       `gorm:"not null;default:1"` // number of items in the gallery
	Caption           *string
	ProcessingStatus  string `gorm:"not null"`       // rollup: FAILED > PROCESSING > READY
	PublicationStatus string `gorm:"not null;index"` // config.Publication*
	Visibility        string `gorm:"not null"`       // config.Visibility*
	PublishedAt       *time.Time
	// SourceUploadID is kept from the single-upload era (unused by the gallery
	// path); the gallery path records the upload on each PostMedia item instead.
	SourceUploadID *uuid.UUID `gorm:"type:uuid;uniqueIndex"`
	// SourceIdempotencyKey makes finalizing the same set of uploads twice create
	// at most one post (a double-click guard). Nulls are distinct in Postgres.
	SourceIdempotencyKey *uuid.UUID `gorm:"type:uuid;uniqueIndex"`
	CreatedAt            time.Time
	UpdatedAt            time.Time
	DeletedAt            gorm.DeletedAt `gorm:"index"`
}

// PostMedia is one item in a post's gallery. Position 0 is the cover. Each item
// processes independently (videos transcode; photos are READY at once).
type PostMedia struct {
	ID               uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	PostID           uuid.UUID `gorm:"type:uuid;not null;index:idx_post_media_post_position,unique,priority:1"`
	Position         int       `gorm:"not null;index:idx_post_media_post_position,unique,priority:2"`
	MediaType        string    `gorm:"not null"` // config.MediaType*
	MediaKey         string    `gorm:"not null"`
	ThumbnailKey     *string
	DurationSeconds  *int
	Width            *int
	Height           *int
	AltText          *string
	ProcessingStatus string     `gorm:"not null"`              // per item: config.Processing*
	SourceUploadID   *uuid.UUID `gorm:"type:uuid;uniqueIndex"` // idempotent adopt of an upload
	CreatedAt        time.Time
	UpdatedAt        time.Time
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
	Tags      []string // open topics (free text); normalized by the service
}

// FinalizeItem is one item in a gallery-finalize request: the completed upload
// to adopt, and (for photos) optional alt text.
type FinalizeItem struct {
	UploadID string
	AltText  string
}
