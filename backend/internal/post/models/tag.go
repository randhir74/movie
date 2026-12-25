package models

import (
	"time"

	"github.com/google/uuid"
)

// Tag is one open, free-text topic in the shared dictionary. Name is the
// canonical normalized form (see common-pkg/tags). UsageCount and CreatedAt are
// the frequency and age signals the feed ranking uses to weight new/rare topics
// lower than established ones.
type Tag struct {
	ID         uint   `gorm:"primaryKey"`
	Name       string `gorm:"not null;uniqueIndex"`
	UsageCount int    `gorm:"not null;default:0"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// PostTag links a post to a topic. The composite primary key makes a (post, tag)
// pair unique, so re-attaching the same topic is a no-op; the tag_id index serves
// the future "posts with topic X" query.
type PostTag struct {
	PostID    uuid.UUID `gorm:"type:uuid;primaryKey"`
	TagID     uint      `gorm:"primaryKey;index"`
	CreatedAt time.Time
}
