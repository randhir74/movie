package config

import "time"

// All constants used by the backend live in this file. Values that differ per
// environment are read from config/<env>.yml (which may reference .env variables);
// the Default* constants below are used when a yml value is not set.

const (
	// Environment variable keys
	EnvKeyHostType   = "HOST_TYPE"
	EnvKeyConfigPath = "CONFIG_PATH"

	// Environment types
	Local = "local"
	UAT   = "uat"
	Prod  = "prod"

	// Config file settings
	ConfigPath  = "./config"
	ConfigType  = "yml"
	DefaultEnv  = Local
	EmptyString = ""
	EnvFileName = ".env"
	GoModFile   = "go.mod"

	// HTTP
	APIPrefix      = "/api"
	MediaRoutePath = "/media" // uploaded files are served here from storage.local_dir

	// Startup timeouts
	DBConnectTimeout    = 30 * time.Second
	RedisConnectTimeout = 5 * time.Second
)

// Postgres
const (
	DefaultPGMaxIdleConns       = 2
	DefaultPGMaxOpenConns       = 5
	DefaultPGConnMaxLifetimeSec = 3600
	DefaultPGRetryAttempts      = 3
	DefaultPGRetryDelaySec      = 5
	PGSlowQueryThreshold        = time.Second
	PGBouncerPort               = 6543 // DSN gets pgbouncer=true on this port
	PGSSLModeLocal              = "disable"
	PGSSLModeRemote             = "require"
	PGUniqueViolationCode       = "23505"
)

// PGLocalHosts are hosts that connect without SSL.
var PGLocalHosts = []string{"localhost", "127.0.0.1"}

// Session
const (
	SessionCookie          = "session_id"
	CookiePath             = "/"
	SessionKeyPrefix       = "session:"       // session:{sessionID} -> UserSession JSON
	UserSessionsKeyPrefix  = "user_sessions:" // user_sessions:{userType}:{userID} -> SET of session IDs
	DefaultSessionTTLHours = 7 * 24

	// Context keys
	ContextSessionKey = "session"
)

// OTP (keys are scoped by user type, purpose and contact: otp:{userType}:{purpose}:{contactType}:{value})
const (
	OTPKeyPrefix                    = "otp:"
	OTPAttemptsKeyPrefix            = "otp_attempts:"
	OTPCooldownKeyPrefix            = "otp_cooldown:"
	OTPDigits                       = 6
	DefaultOTP                      = "123456" // used only when auth.use_default_otp is true
	DefaultOTPTTLSeconds            = 300
	DefaultOTPResendCooldownSeconds = 30
	DefaultOTPMaxAttempts           = 5
)

// OTP purposes: a code is only valid for the purpose it was sent for, so a login
// code can't be used to add a contact and vice versa.
const (
	OTPPurposeLogin      = "login"
	OTPPurposeAddContact = "add_contact"
)

// Phone numbers
const (
	DefaultPhoneRegion = "IN" // numbers typed without a "+" country code are read as this country's
)

// Login targets
const (
	Email       = "email"
	PhoneNumber = "phone_number"
)

// User types: scope OTP codes and sessions. Filmera has one app, so one type.
const (
	AppUserType = "user"
)

// Account statuses
const (
	StatusActive    = "active"
	StatusSuspended = "suspended"
	StatusDeleted   = "deleted"
)

// Profile rules (PROF-001, PROF-010, PROF-011)
const (
	MaxNameLength     = 100
	MinUsernameLength = 3
	MaxUsernameLength = 30
	UsernamePattern   = `^[a-z0-9._]+$` // usernames are stored lower-case
	UsernamePrefix    = "@"             // stripped if the user types it
	MaxBioLength      = 300
)

// Profile photos (PROF-012)
const (
	MaxPhotoBytes       = 5 << 20 // 5 MB
	PhotoFormField      = "photo"
	PhotoKeyPrefix      = "profile-photos/" // storage key: profile-photos/{userID}/{fileID}{ext}
	ContentSniffLength  = 512               // bytes http.DetectContentType looks at
	MultipartFormMemory = 1 << 20           // form bytes kept in memory; the rest spills to temp files
)

// PhotoExtensions maps each accepted photo type to its file extension.
var PhotoExtensions = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

// Creator profile rules (PROF-009, PROF-017, PROF-018)
const (
	MaxCreatorCategories = 3
	MaxSocialProfiles    = 6
	MaxWorkLinks         = 5
	MaxLinkTitleLength   = 100
	MaxURLLength         = 2048
	SecureURLScheme      = "https"
)

// Creator application statuses (data model §2.2)
const (
	CreatorStatusSubmitted        = "SUBMITTED"
	CreatorStatusChangesRequested = "CHANGES_REQUESTED"
	CreatorStatusApproved         = "APPROVED"
	CreatorStatusRejected         = "REJECTED"
	CreatorStatusDeactivated      = "DEACTIVATED" // the creator went back to being a regular user
	CreatorStatusRevoked          = "REVOKED"     // the platform team removed creator privileges
)

// EditableCreatorStatuses are the statuses in which a creator can change their
// categories and links.
var EditableCreatorStatuses = []string{CreatorStatusSubmitted, CreatorStatusChangesRequested, CreatorStatusApproved}

// Social platforms a creator can link (PROF-015)
const (
	PlatformInstagram = "INSTAGRAM"
	PlatformYouTube   = "YOUTUBE"
	PlatformFacebook  = "FACEBOOK"
	PlatformX         = "X"
	PlatformLinkedIn  = "LINKEDIN"
	PlatformOther     = "OTHER"
)

var SocialPlatforms = []string{PlatformInstagram, PlatformYouTube, PlatformFacebook, PlatformX, PlatformLinkedIn, PlatformOther}

// YouTube work links get a thumbnail from YouTube's public image host.
const (
	YouTubeThumbnailURLFormat = "https://img.youtube.com/vi/%s/hqdefault.jpg"
	YouTubeVideoIDPattern     = `^[A-Za-z0-9_-]{11}$`
	YouTubeWatchPath          = "/watch"
	YouTubeVideoIDQueryParam  = "v"
)

// YouTubeHosts are the hosts whose links are YouTube videos. The value says
// where the video ID is: in the "v" query parameter or as the path segment after
// one of YouTubeIDPathPrefixes.
var (
	YouTubeHosts          = []string{"youtube.com", "www.youtube.com", "m.youtube.com"}
	YouTubeShortHost      = "youtu.be"
	YouTubeIDPathPrefixes = []string{"/shorts/", "/embed/", "/live/"}
)

// Crypto
const (
	BcryptCost = 12
)

// Media — video posts (A2). Local storage + direct HTTP serving in dev; the
// internal/media facade can later point at Cloudflare Stream, Cloudinary, etc.
// The size limit and the resumable-upload lifetimes are read from config
// (media.* in config/<env>.yml); the Default* values below apply when unset.
const (
	DefaultMaxVideoBytes         = 500 << 20 // 500 MB — one limit for the single-POST and resumable paths
	DefaultUploadTTLHours        = 24        // an unfinished resumable upload lives this long before the reaper collects it
	DefaultReaperIntervalMinutes = 30        // how often the reaper scans for expired uploads

	VideoFormField          = "video"
	VideoKeyPrefix          = "videos/"           // storage key: videos/{userID}/{fileID}{ext}
	VideoThumbnailKeyPrefix = "video-thumbnails/" // storage key: video-thumbnails/{userID}/{fileID}.jpg
	PostPhotoKeyPrefix      = "post-photos/"      // storage key: post-photos/{userID}/{fileID}{ext}

	// Multi-media posts: a post is an ordered gallery of 1..N items.
	MaxPostMediaItems = 10  // most photos + videos in one post
	MaxAltTextLength  = 300 // per-photo alt text
	MaxPostTags       = 10  // most open topics (free-text tags) on one post
	MaxTagLength      = 30  // longest normalized topic

	MediaTypePhoto = "PHOTO"
	MediaTypeVideo = "VIDEO"

	ProcessingUploading  = "UPLOADING"
	ProcessingProcessing = "PROCESSING"
	ProcessingReady      = "READY"
	ProcessingFailed     = "FAILED"

	PublicationDraft     = "DRAFT"
	PublicationPublished = "PUBLISHED"
	PublicationRemoved   = "REMOVED"

	VisibilityPublic = "PUBLIC"
)

// Resumable / chunked upload (tus core 1.0). A client creates an upload session,
// PATCHes chunks at the current byte offset, and finalizes it into a post. The
// server's stored byte count (the temp file's size) is the source of truth for
// where to resume.
const (
	UploadKeyPrefix = "uploads/" // temp chunk key under the (non-served) upload temp dir: uploads/{userID}/{id}

	// DefaultUploadTempDir is where in-progress chunks are written when
	// storage.temp_dir is not set. It is outside storage.local_dir on purpose, so
	// partial uploads are never exposed by the /media static route.
	DefaultUploadTempDir = "./upload-tmp"

	// MaxConcurrentUploadsPerUser caps how many unfinished uploads one user may
	// hold open, so nobody can open thousands of sessions to fill the disk.
	MaxConcurrentUploadsPerUser = 3

	// Upload session lifecycle.
	UploadStatusInProgress = "IN_PROGRESS"
	UploadStatusCompleted  = "COMPLETED"
	UploadStatusAborted    = "ABORTED"
	UploadStatusExpired    = "EXPIRED"

	// tus protocol headers and values.
	TusResumableVersion   = "1.0.0"
	TusHeaderResumable    = "Tus-Resumable"
	TusHeaderVersion      = "Tus-Version"
	TusHeaderExtension    = "Tus-Extension"
	TusHeaderMaxSize      = "Tus-Max-Size"
	TusHeaderUploadOffset = "Upload-Offset"
	TusHeaderUploadLength = "Upload-Length"
	TusHeaderMetadata     = "Upload-Metadata"
	TusContentType        = "application/offset+octet-stream"
	TusExtensions         = "creation" // the tus extensions this server implements
)
