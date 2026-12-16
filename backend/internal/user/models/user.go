package models

import (
	"time"

	"github.com/google/uuid"

	"backend/config"
)

// User is one person's Filmera account. Every user can watch and interact;
// creator privileges are a separate Creator row (ADR 0008, 0010). The account is
// created at the first OTP login with the verified phone number; the name,
// username, bio and photo are set during profile setup.
type User struct {
	ID                  uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	PhoneNumber         *string   `gorm:"uniqueIndex" json:"phone_number"` // E.164, verified
	Email               *string   `gorm:"uniqueIndex" json:"email"`        // lower-case, verified
	Username            *string   `gorm:"uniqueIndex" json:"username"`     // lower-case
	FirstName           *string   `json:"first_name"`
	LastName            *string   `json:"last_name"` // optional: stage names and single names are common
	Bio                 *string   `json:"bio"`
	PhotoKey            *string   `json:"-"`                                                   // storage key; the URL is built by the file storage
	City                *string   `json:"city"`                                                // NEW (A1) — for discovery
	OpenToOpportunities bool      `gorm:"not null;default:false" json:"open_to_opportunities"` // NEW (A1)
	IsIdentityVerified  bool      `gorm:"not null;default:false" json:"-"`                     // NEW (A1) — identity checkmark; set by admin/Pro
	Status              string    `gorm:"not null" json:"status"`                              // config.Status*
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`

	Categories []Category     `gorm:"many2many:user_categories;constraint:OnDelete:CASCADE" json:"-"` // NEW (A1b) crafts
	Languages  []UserLanguage `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"-"`         // NEW (A1b)
}

func (u *User) IsActive() bool { return u.Status == config.StatusActive }

// HasCompletedSetup reports whether step 1 of profile setup (name and username)
// is done.
func (u *User) HasCompletedSetup() bool {
	return u.Username != nil && u.FirstName != nil
}

// UserDetails are the fields a user sets in profile setup and edit profile.
type UserDetails struct {
	FirstName string
	LastName  string
	Username  string
	Bio       string
}

// ProfileInput are the extended creative-profile fields a user sets (A1): their
// city and whether they are open to opportunities. Crafts and languages are set
// separately (A1b).
type ProfileInput struct {
	City                string
	OpenToOpportunities bool
	Crafts              []string // category slugs
	Languages           []string
}

// UserLanguage is one language a user speaks, used by discovery. (A1b)
type UserLanguage struct {
	UserID   uuid.UUID `gorm:"type:uuid;primaryKey"`
	Language string    `gorm:"primaryKey"`
}
