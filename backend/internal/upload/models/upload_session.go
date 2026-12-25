// Package models holds the resumable-upload domain's data. An UploadSession
// tracks one in-progress chunked upload: how large it will be, how much has
// durably arrived, and when it expires if abandoned.
package models

import (
	"time"

	"github.com/google/uuid"
)

// UploadSession is one resumable upload. The byte count stored on disk is the
// source of truth for the resume offset; ReceivedBytes is a cache of it for
// listings and metrics.
type UploadSession struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID        uuid.UUID  `gorm:"type:uuid;not null;index"`             // owner; authorised on every operation
	MediaType     string     `gorm:"not null;default:'VIDEO'"`             // config.MediaType* — picks the size limit + adopt path
	StorageKey    string     `gorm:"not null"`                             // temp chunk key: uploads/{userID}/{id}
	TotalBytes    int64      `gorm:"not null"`                             // declared Upload-Length
	ReceivedBytes int64      `gorm:"not null;default:0"`                   // offset cache; truth = file size on disk
	Status        string     `gorm:"not null;default:'IN_PROGRESS';index"` // config.UploadStatus*
	ContentType   *string    // optional, from Upload-Metadata
	Filename      *string    // optional, for display
	PostID        *uuid.UUID `gorm:"type:uuid"` // set when finalized into a post
	CreatedAt     time.Time
	UpdatedAt     time.Time
	ExpiresAt     time.Time `gorm:"not null;index"` // the reaper scans IN_PROGRESS rows past this
}
