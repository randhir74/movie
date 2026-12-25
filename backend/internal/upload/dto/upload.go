// Package dto shapes the resumable-upload API's JSON bodies.
package dto

// CreateUploadResponse is returned when an upload session is created. The tus
// protocol carries the resume URL and offset in headers (Location,
// Upload-Offset); this body repeats them so plain HTTP clients and curl can read
// them without parsing headers.
type CreateUploadResponse struct {
	ID         string `json:"id"`
	UploadURL  string `json:"upload_url"`
	Offset     int64  `json:"offset"`
	TotalBytes int64  `json:"total_bytes"`
}
