package service

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/models"
)

// fakeCategoryFinder knows the categories in its list.
type fakeCategoryFinder struct {
	categories []models.Category
}

func (f *fakeCategoryFinder) ListActive(context.Context) ([]models.Category, error) {
	return f.categories, nil
}

func (f *fakeCategoryFinder) FindActiveBySlugs(_ context.Context, slugs []string) ([]models.Category, error) {
	var found []models.Category
	for _, category := range f.categories {
		if slices.Contains(slugs, category.Slug) {
			found = append(found, category)
		}
	}
	return found, nil
}

func newTestCreatorService() (*CreatorService, *fakeUserStore, *fakeCreatorStore, *fakeSessionUpdater) {
	username, firstName := "asha.kapoor", "Asha"
	users := &fakeUserStore{user: &models.User{ID: uuid.New(), Username: &username, FirstName: &firstName, Status: config.StatusActive}}
	creators := &fakeCreatorStore{}
	categories := &fakeCategoryFinder{categories: []models.Category{
		{ID: 1, Slug: "acting", Name: "Acting"},
		{ID: 2, Slug: "dancing", Name: "Dancing"},
	}}
	sessions := &fakeSessionUpdater{sessions: []*models.UserSession{{UserID: users.user.ID.String()}}}
	return NewCreatorService(users, creators, categories, sessions), users, creators, sessions
}

func validApplication() models.CreatorApplication {
	return models.CreatorApplication{
		CategorySlugs:  []string{"Acting", "dancing"},
		SocialProfiles: []models.SocialProfileInput{{Platform: "instagram", URL: "instagram.com/asha.kapoor"}},
		WorkLinks: []models.WorkLinkInput{
			{URL: "youtu.be/dQw4w9WgXcQ", Title: "Monologue"},
			{URL: "vimeo.com/123456"},
		},
	}
}

func TestCreateCreatorProfileSubmitsTheApplication(t *testing.T) {
	svc, users, creators, sessions := newTestCreatorService()

	creator, updated, err := svc.CreateCreatorProfile(context.Background(), testSession(users.user.ID), validApplication())
	if err != nil {
		t.Fatal(err)
	}
	if creator.Status != config.CreatorStatusSubmitted || creators.creator != creator {
		t.Errorf("creator = %+v, want it stored as SUBMITTED", creator)
	}
	if len(creator.Categories) != 2 || len(creator.SocialProfiles) != 1 || len(creator.WorkLinks) != 2 {
		t.Errorf("creator has %d categories, %d social profiles, %d work links; want 2, 1, 2",
			len(creator.Categories), len(creator.SocialProfiles), len(creator.WorkLinks))
	}
	if creator.WorkLinks[0].Position != 1 || creator.WorkLinks[1].Position != 2 {
		t.Error("work links must keep the order they were sent in")
	}
	if updated.CreatorStatus != config.CreatorStatusSubmitted || sessions.sessions[0].CreatorStatus != config.CreatorStatusSubmitted {
		t.Error("sessions must show the creator status")
	}
}

func TestCreateCreatorProfileNeedsFinishedProfileSetup(t *testing.T) {
	svc, users, creators, _ := newTestCreatorService()
	users.user.Username = nil

	_, _, err := svc.CreateCreatorProfile(context.Background(), testSession(users.user.ID), validApplication())
	if !errors.Is(err, apperrors.ErrProfileIncomplete) || creators.creator != nil {
		t.Errorf("err = %v, want ErrProfileIncomplete and nothing stored", err)
	}
}

func TestCreateCreatorProfileRefusesInvalidApplications(t *testing.T) {
	tooManySocial := validApplication()
	for range config.MaxSocialProfiles {
		tooManySocial.SocialProfiles = append(tooManySocial.SocialProfiles, models.SocialProfileInput{Platform: "x", URL: "x.com/asha"})
	}
	cases := map[string]func(*models.CreatorApplication){
		"unknown category":    func(a *models.CreatorApplication) { a.CategorySlugs = []string{"acting", "juggling"} },
		"too many categories": func(a *models.CreatorApplication) { a.CategorySlugs = []string{"a", "b", "c", "d"} },
		"no links":            func(a *models.CreatorApplication) { a.SocialProfiles, a.WorkLinks = nil, nil },
		"too many social":     func(a *models.CreatorApplication) { a.SocialProfiles = tooManySocial.SocialProfiles },
		"http link":           func(a *models.CreatorApplication) { a.WorkLinks = []models.WorkLinkInput{{URL: "http://vimeo.com/1"}} },
		"unknown platform":    func(a *models.CreatorApplication) { a.SocialProfiles[0].Platform = "myspace" },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			svc, users, creators, _ := newTestCreatorService()
			application := validApplication()
			change(&application)
			_, _, err := svc.CreateCreatorProfile(context.Background(), testSession(users.user.ID), application)
			if !errors.Is(err, apperrors.ErrInvalidInput) || creators.creator != nil {
				t.Errorf("err = %v, want ErrInvalidInput and nothing stored", err)
			}
		})
	}
}

func TestCreateCreatorProfileOnlyOnce(t *testing.T) {
	svc, users, _, _ := newTestCreatorService()
	sess := testSession(users.user.ID)
	if _, _, err := svc.CreateCreatorProfile(context.Background(), sess, validApplication()); err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.CreateCreatorProfile(context.Background(), sess, validApplication()); !errors.Is(err, apperrors.ErrCreatorExists) {
		t.Errorf("second application: err = %v, want ErrCreatorExists", err)
	}
}

func TestUpdateCreatorProfileResubmitsReturnedApplications(t *testing.T) {
	svc, users, creators, _ := newTestCreatorService()
	creators.creator = &models.Creator{UserID: users.user.ID, Status: config.CreatorStatusChangesRequested}

	creator, updated, err := svc.UpdateCreatorProfile(context.Background(), testSession(users.user.ID), []string{"dancing"})
	if err != nil {
		t.Fatal(err)
	}
	if creator.Status != config.CreatorStatusSubmitted || updated.CreatorStatus != config.CreatorStatusSubmitted {
		t.Errorf("status = %q, want SUBMITTED after editing a returned application", creator.Status)
	}
	if len(creator.Categories) != 1 || creator.Categories[0].Slug != "dancing" {
		t.Errorf("categories = %+v, want [dancing]", creator.Categories)
	}
}

func TestStatusAfterEditKeepsOtherStatuses(t *testing.T) {
	for _, status := range []string{config.CreatorStatusSubmitted, config.CreatorStatusApproved} {
		if got := statusAfterEdit(status); got != status {
			t.Errorf("statusAfterEdit(%q) = %q, want unchanged", status, got)
		}
	}
}

func TestLinkServicesRefuseMalformedIDs(t *testing.T) {
	sess := testSession(uuid.New())
	social := NewSocialProfileService(nil)
	work := NewWorkLinkService(nil)

	if err := social.DeleteSocialProfile(context.Background(), sess, "not-a-uuid"); !errors.Is(err, apperrors.ErrInvalidInput) {
		t.Errorf("social delete: err = %v, want ErrInvalidInput", err)
	}
	if err := work.DeleteWorkLink(context.Background(), sess, "not-a-uuid"); !errors.Is(err, apperrors.ErrInvalidInput) {
		t.Errorf("work delete: err = %v, want ErrInvalidInput", err)
	}
	_, err := work.UpdateWorkLink(context.Background(), sess, "not-a-uuid", models.WorkLinkInput{URL: "vimeo.com/1"})
	if !errors.Is(err, apperrors.ErrInvalidInput) {
		t.Errorf("work update: err = %v, want ErrInvalidInput", err)
	}
}
