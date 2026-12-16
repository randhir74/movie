package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/models"
)

// UserService manages a user's own profile: name, username, bio and photo.
type UserService struct {
	users    userStore
	creators creatorReader
	files    fileStore
	sessions sessionUpdater
}

func NewUserService(users userStore, creators creatorReader, files fileStore, sessions sessionUpdater) *UserService {
	return &UserService{users: users, creators: creators, files: files, sessions: sessions}
}

// Profile is everything the user's own profile page shows. Creator is nil until
// they apply as a creator.
type Profile struct {
	User     *models.User
	PhotoURL string
	Creator  *models.Creator
}

// GetProfile returns the signed-in user's profile, including their creator
// application if they have one.
func (s *UserService) GetProfile(ctx context.Context, sess *models.UserSession) (*Profile, error) {
	user, err := s.users.GetProfileByID(ctx, sess.UserID)
	if err != nil {
		return nil, err
	}
	creator, err := s.creators.Get(ctx, sess.UserID)
	if errors.Is(err, apperrors.ErrCreatorNotFound) {
		creator = nil
	} else if err != nil {
		return nil, err
	}
	return &Profile{User: user, PhotoURL: photoURL(s.files, user.PhotoKey), Creator: creator}, nil
}

// PublicProfile is another person's public creative profile: no contact details
// and no creator-application internals.
type PublicProfile struct {
	User     *models.User
	PhotoURL string
}

// GetPublicProfile returns the public profile for a username. Only active users
// are shown; anything else returns ErrUserNotFound so suspended or deleted
// accounts are not exposed.
func (s *UserService) GetPublicProfile(ctx context.Context, rawUsername string) (*PublicProfile, error) {
	username := strings.ToLower(strings.TrimSpace(rawUsername))
	if username == "" {
		return nil, apperrors.ErrUserNotFound
	}
	user, err := s.users.GetByUsername(ctx, username)
	if err != nil {
		return nil, err
	}
	if !user.IsActive() {
		return nil, apperrors.ErrUserNotFound
	}
	return &PublicProfile{User: user, PhotoURL: photoURL(s.files, user.PhotoKey)}, nil
}

// UpdateUser sets the user's name, username and bio. It is step 1 of profile
// setup and also edit profile. Returns ErrUsernameTaken if someone else has the
// username.
func (s *UserService) UpdateUser(ctx context.Context, sess *models.UserSession, input models.UserDetails) (*models.UserSession, error) {
	details, err := normalizeUserDetails(input)
	if err != nil {
		return nil, err
	}
	user, err := s.users.UpdateDetails(ctx, sess.UserID, details)
	if err != nil {
		return nil, err
	}
	return updateAllSessions(ctx, s.sessions, sess, func(userSession *models.UserSession) {
		userSession.Username = deref(user.Username)
		userSession.FirstName = deref(user.FirstName)
		userSession.LastName = deref(user.LastName)
	}), nil
}

// UpdateProfile sets the user's extended creative-profile fields (city,
// availability) and returns the full profile.
func (s *UserService) UpdateProfile(ctx context.Context, sess *models.UserSession, input models.ProfileInput) (*Profile, error) {
	if _, err := s.users.UpdateProfile(ctx, sess.UserID, input); err != nil {
		return nil, err
	}
	return s.GetProfile(ctx, sess)
}

// IsUsernameAvailable reports whether the username is valid and free. The
// user's own current username counts as available.
func (s *UserService) IsUsernameAvailable(ctx context.Context, sess *models.UserSession, rawUsername string) (bool, error) {
	username, err := normalizeUsername(rawUsername)
	if err != nil {
		return false, err
	}
	taken, err := s.users.IsUsernameTaken(ctx, username, sess.UserID)
	if err != nil {
		return false, err
	}
	return !taken, nil
}

// UploadPhoto stores a new profile photo and returns its URL. The photo must be
// a JPEG, PNG or WebP of at most config.MaxPhotoBytes; the type is read from
// the file's content, not its name. The previous photo is deleted.
func (s *UserService) UploadPhoto(ctx context.Context, sess *models.UserSession, content io.Reader) (string, error) {
	photo, err := io.ReadAll(io.LimitReader(content, config.MaxPhotoBytes+1))
	if err != nil {
		return config.EmptyString, fmt.Errorf("failed to read photo: %w", err)
	}
	if len(photo) > config.MaxPhotoBytes {
		return config.EmptyString, apperrors.ErrPhotoTooLarge
	}
	extension, ok := config.PhotoExtensions[http.DetectContentType(photo)]
	if !ok {
		return config.EmptyString, apperrors.ErrUnsupportedPhoto
	}

	key := config.PhotoKeyPrefix + sess.UserID + "/" + uuid.NewString() + extension
	if err := s.files.Save(ctx, key, bytes.NewReader(photo)); err != nil {
		return config.EmptyString, err
	}
	previousKey, err := s.users.ReplacePhotoKey(ctx, sess.UserID, key)
	if err != nil {
		_ = s.files.Delete(ctx, key)
		return config.EmptyString, err
	}
	if previousKey != nil {
		if err := s.files.Delete(ctx, *previousKey); err != nil {
			log.Printf("[USER] failed to delete old photo %s: %v", *previousKey, err)
		}
	}

	url := s.files.URL(key)
	updateAllSessions(ctx, s.sessions, sess, func(userSession *models.UserSession) { userSession.PhotoURL = url })
	return url, nil
}

// updateAllSessions applies update to every live session of the user and
// returns the updated copy of sess. The database is already changed when it is
// called, so a Redis failure is logged, not returned: /me catches up at the next
// login.
func updateAllSessions(ctx context.Context, sessions sessionUpdater, sess *models.UserSession, update func(*models.UserSession)) *models.UserSession {
	if err := sessions.UpdateUserSessions(ctx, sess.UserType, sess.UserID, update); err != nil {
		log.Printf("[SESSION] failed to update sessions for user %s: %v", sess.UserID, err)
	}
	updated := *sess
	update(&updated)
	return &updated
}
