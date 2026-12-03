package service

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/google/uuid"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/models"
)

// fakeUserStore keeps one user in memory.
type fakeUserStore struct {
	user          *models.User
	takenUsername string
}

func (f *fakeUserStore) GetByID(context.Context, string) (*models.User, error) {
	if f.user == nil {
		return nil, apperrors.ErrUserNotFound
	}
	return f.user, nil
}

func (f *fakeUserStore) UpdateDetails(_ context.Context, _ string, details models.UserDetails) (*models.User, error) {
	if details.Username == f.takenUsername {
		return nil, apperrors.ErrUsernameTaken
	}
	f.user.FirstName, f.user.LastName, f.user.Username, f.user.Bio = &details.FirstName, &details.LastName, &details.Username, &details.Bio
	return f.user, nil
}

func (f *fakeUserStore) IsUsernameTaken(_ context.Context, username, _ string) (bool, error) {
	return username == f.takenUsername, nil
}

func (f *fakeUserStore) ReplacePhotoKey(_ context.Context, _, photoKey string) (*string, error) {
	previous := f.user.PhotoKey
	f.user.PhotoKey = &photoKey
	return previous, nil
}

// fakeFileStore keeps saved files in memory.
type fakeFileStore struct {
	files map[string][]byte
}

func newFakeFileStore() *fakeFileStore { return &fakeFileStore{files: map[string][]byte{}} }

func (f *fakeFileStore) Save(_ context.Context, key string, content io.Reader) error {
	data, err := io.ReadAll(content)
	f.files[key] = data
	return err
}

func (f *fakeFileStore) Delete(_ context.Context, key string) error {
	delete(f.files, key)
	return nil
}

func (f *fakeFileStore) URL(key string) string { return "https://media.test/" + key }

// fakeCreatorStore keeps one creator in memory.
type fakeCreatorStore struct {
	creator *models.Creator
}

func (f *fakeCreatorStore) Get(context.Context, string) (*models.Creator, error) {
	if f.creator == nil {
		return nil, apperrors.ErrCreatorNotFound
	}
	return f.creator, nil
}

func (f *fakeCreatorStore) Create(_ context.Context, creator *models.Creator) error {
	if f.creator != nil {
		return apperrors.ErrCreatorExists
	}
	f.creator = creator
	return nil
}

func (f *fakeCreatorStore) UpdateCategories(_ context.Context, _ string, categories []models.Category, _ []string, newStatus func(string) string) (*models.Creator, error) {
	if f.creator == nil {
		return nil, apperrors.ErrCreatorNotFound
	}
	f.creator.Categories = categories
	f.creator.Status = newStatus(f.creator.Status)
	return f.creator, nil
}

// pngHeader is enough of a PNG file for content sniffing.
var pngHeader = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")

func newTestUserService() (*UserService, *fakeUserStore, *fakeFileStore, *fakeSessionUpdater) {
	users := &fakeUserStore{user: &models.User{ID: uuid.New(), Status: config.StatusActive}}
	files := newFakeFileStore()
	sessions := &fakeSessionUpdater{sessions: []*models.UserSession{{UserID: users.user.ID.String()}}}
	return NewUserService(users, &fakeCreatorStore{}, files, sessions), users, files, sessions
}

func testSession(userID uuid.UUID) *models.UserSession {
	return &models.UserSession{UserType: config.AppUserType, UserID: userID.String()}
}

func TestUpdateUserSavesDetailsAndUpdatesSessions(t *testing.T) {
	svc, users, _, sessions := newTestUserService()

	updated, err := svc.UpdateUser(context.Background(), testSession(users.user.ID), models.UserDetails{
		FirstName: "Asha", LastName: "Kapoor", Username: "@Asha.Kapoor", Bio: "Actor",
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Username != "asha.kapoor" || updated.FirstName != "Asha" || updated.LastName != "Kapoor" {
		t.Errorf("returned session = %+v", updated)
	}
	if other := sessions.sessions[0]; other.Username != "asha.kapoor" {
		t.Errorf("other session username = %q, want it updated", other.Username)
	}
}

func TestUpdateUserRefusesATakenUsername(t *testing.T) {
	svc, users, _, _ := newTestUserService()
	users.takenUsername = "asha"

	_, err := svc.UpdateUser(context.Background(), testSession(users.user.ID), models.UserDetails{FirstName: "Asha", Username: "asha"})
	if !errors.Is(err, apperrors.ErrUsernameTaken) {
		t.Errorf("err = %v, want ErrUsernameTaken", err)
	}
}

func TestIsUsernameAvailable(t *testing.T) {
	svc, users, _, _ := newTestUserService()
	users.takenUsername = "asha"
	sess := testSession(users.user.ID)

	if available, err := svc.IsUsernameAvailable(context.Background(), sess, "@ASHA"); err != nil || available {
		t.Errorf("taken username: available = %v, %v", available, err)
	}
	if available, err := svc.IsUsernameAvailable(context.Background(), sess, "asha.k"); err != nil || !available {
		t.Errorf("free username: available = %v, %v", available, err)
	}
	if _, err := svc.IsUsernameAvailable(context.Background(), sess, "a b"); !errors.Is(err, apperrors.ErrInvalidInput) {
		t.Errorf("invalid username: err = %v, want ErrInvalidInput", err)
	}
}

func TestUploadPhotoStoresItAndDeletesThePreviousOne(t *testing.T) {
	ctx := context.Background()
	svc, users, files, sessions := newTestUserService()
	sess := testSession(users.user.ID)

	firstURL, err := svc.UploadPhoto(ctx, sess, bytes.NewReader(pngHeader))
	if err != nil {
		t.Fatal(err)
	}
	firstKey := *users.user.PhotoKey
	if !strings.HasPrefix(firstKey, config.PhotoKeyPrefix+sess.UserID+"/") || !strings.HasSuffix(firstKey, ".png") {
		t.Errorf("photo key = %q, want it under the user's folder with a .png extension", firstKey)
	}
	if sessions.sessions[0].PhotoURL != firstURL {
		t.Errorf("session photo = %q, want %q", sessions.sessions[0].PhotoURL, firstURL)
	}

	if _, err := svc.UploadPhoto(ctx, sess, bytes.NewReader(pngHeader)); err != nil {
		t.Fatal(err)
	}
	if _, kept := files.files[firstKey]; kept {
		t.Error("previous photo was not deleted")
	}
	if len(files.files) != 1 {
		t.Errorf("stored files = %d, want 1", len(files.files))
	}
}

func TestUploadPhotoRefusesLargeOrUnsupportedFiles(t *testing.T) {
	svc, users, files, _ := newTestUserService()
	sess := testSession(users.user.ID)

	tooLarge := append(append([]byte{}, pngHeader...), make([]byte, config.MaxPhotoBytes)...)
	if _, err := svc.UploadPhoto(context.Background(), sess, bytes.NewReader(tooLarge)); !errors.Is(err, apperrors.ErrPhotoTooLarge) {
		t.Errorf("large photo: err = %v, want ErrPhotoTooLarge", err)
	}
	if _, err := svc.UploadPhoto(context.Background(), sess, strings.NewReader("%PDF-1.7 not an image")); !errors.Is(err, apperrors.ErrUnsupportedPhoto) {
		t.Errorf("pdf: err = %v, want ErrUnsupportedPhoto", err)
	}
	if len(files.files) != 0 {
		t.Errorf("refused photos were stored: %d files", len(files.files))
	}
}

func TestGetProfileIncludesTheCreatorApplication(t *testing.T) {
	svc, users, _, _ := newTestUserService()
	sess := testSession(users.user.ID)

	profile, err := svc.GetProfile(context.Background(), sess)
	if err != nil || profile.Creator != nil {
		t.Fatalf("before applying: profile = %+v, %v; want no creator", profile, err)
	}

	svc.creators = &fakeCreatorStore{creator: &models.Creator{UserID: users.user.ID, Status: config.CreatorStatusSubmitted}}
	profile, err = svc.GetProfile(context.Background(), sess)
	if err != nil || profile.Creator == nil || profile.Creator.Status != config.CreatorStatusSubmitted {
		t.Errorf("after applying: profile = %+v, %v; want the creator", profile, err)
	}
}
