package models

import (
	"time"

	"github.com/google/uuid"
)

// Creator is a user's creator application and, once approved, their creator
// privileges. There is at most one per user; the user row itself never changes
// when someone becomes a creator or stops being one.
type Creator struct {
	UserID         uuid.UUID `gorm:"type:uuid;primaryKey"`
	User           *User     `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
	Status         string    `gorm:"not null;index"` // config.CreatorStatus*
	ReviewNote     *string   // shown to the applicant when rejected or asked for changes
	SubmittedAt    time.Time `gorm:"not null"`
	ReviewedAt     *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
	Categories     []Category             `gorm:"many2many:creator_categories;joinForeignKey:UserID;joinReferences:CategoryID;constraint:OnDelete:CASCADE"`
	SocialProfiles []CreatorSocialProfile `gorm:"foreignKey:UserID;references:UserID;constraint:OnDelete:CASCADE"`
	WorkLinks      []CreatorWorkLink      `gorm:"foreignKey:UserID;references:UserID;constraint:OnDelete:CASCADE"`
}

// CreatorSocialProfile is a link to one of the creator's social media profiles.
type CreatorSocialProfile struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;index"`
	Platform  string    `gorm:"not null"` // config.Platform*
	URL       string    `gorm:"not null"`
	Position  int       `gorm:"not null"` // display order, from 1
	CreatedAt time.Time
	UpdatedAt time.Time
}

// CreatorWorkLink is a link to a video of the creator's best work.
type CreatorWorkLink struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID       uuid.UUID `gorm:"type:uuid;not null;index"`
	URL          string    `gorm:"not null"`
	Title        *string
	ThumbnailURL *string // set automatically for YouTube links
	Position     int     `gorm:"not null"` // display order, from 1
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Category is a creator category such as Acting or Direction. The list lives in
// the database so it can change without a release.
type Category struct {
	ID        uint   `gorm:"primaryKey"`
	Slug      string `gorm:"uniqueIndex;not null"`
	Name      string `gorm:"not null"`
	SortOrder int    `gorm:"not null"`
	IsActive  bool   `gorm:"not null;default:true"`
}

// SocialProfileInput is a social profile as the user sends it.
type SocialProfileInput struct {
	Platform string
	URL      string
}

// WorkLinkInput is a work link as the user sends it.
type WorkLinkInput struct {
	URL   string
	Title string
}

// CreatorApplication is everything a user sends when they apply as a creator.
type CreatorApplication struct {
	CategorySlugs  []string
	SocialProfiles []SocialProfileInput
	WorkLinks      []WorkLinkInput
}
