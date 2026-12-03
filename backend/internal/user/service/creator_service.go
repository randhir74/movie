package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/models"
)

// CreatorService handles a user's creator application: applying with
// categories and links in one step, and changing categories later.
type CreatorService struct {
	users      userStore
	creators   creatorStore
	categories categoryFinder
	sessions   sessionUpdater
}

func NewCreatorService(users userStore, creators creatorStore, categories categoryFinder, sessions sessionUpdater) *CreatorService {
	return &CreatorService{users: users, creators: creators, categories: categories, sessions: sessions}
}

// ListCategories returns the categories a creator can choose, in display order.
func (s *CreatorService) ListCategories(ctx context.Context) ([]models.Category, error) {
	return s.categories.ListActive(ctx)
}

// CreateCreatorProfile submits the user's creator application: their
// categories, social profiles and work links are stored together, with status
// SUBMITTED. The user must have finished step 1 of profile setup (name and
// username) and add at least one social profile or work link (PROF-018).
func (s *CreatorService) CreateCreatorProfile(ctx context.Context, sess *models.UserSession, application models.CreatorApplication) (*models.Creator, *models.UserSession, error) {
	user, err := s.users.GetByID(ctx, sess.UserID)
	if err != nil {
		return nil, nil, err
	}
	if !user.HasCompletedSetup() {
		return nil, nil, apperrors.ErrProfileIncomplete
	}

	categories, err := s.findCategories(ctx, application.CategorySlugs)
	if err != nil {
		return nil, nil, err
	}
	socialProfiles, workLinks, err := normalizeApplicationLinks(application)
	if err != nil {
		return nil, nil, err
	}

	creator := &models.Creator{
		UserID:         user.ID,
		Status:         config.CreatorStatusSubmitted,
		SubmittedAt:    time.Now(),
		Categories:     categories,
		SocialProfiles: socialProfiles,
		WorkLinks:      workLinks,
	}
	if err := s.creators.Create(ctx, creator); err != nil {
		return nil, nil, err
	}

	updated := updateAllSessions(ctx, s.sessions, sess, func(userSession *models.UserSession) {
		userSession.CreatorStatus = creator.Status
	})
	return creator, updated, nil
}

// UpdateCreatorProfile replaces the creator's categories. An application that
// was returned for changes goes back to SUBMITTED, so the team reviews it again
// (CRE-006).
func (s *CreatorService) UpdateCreatorProfile(ctx context.Context, sess *models.UserSession, categorySlugs []string) (*models.Creator, *models.UserSession, error) {
	categories, err := s.findCategories(ctx, categorySlugs)
	if err != nil {
		return nil, nil, err
	}
	creator, err := s.creators.UpdateCategories(ctx, sess.UserID, categories, config.EditableCreatorStatuses, statusAfterEdit)
	if err != nil {
		return nil, nil, err
	}
	updated := updateAllSessions(ctx, s.sessions, sess, func(userSession *models.UserSession) {
		userSession.CreatorStatus = creator.Status
	})
	return creator, updated, nil
}

// findCategories returns the active categories for the slugs, refusing unknown ones.
func (s *CreatorService) findCategories(ctx context.Context, rawSlugs []string) ([]models.Category, error) {
	slugs, err := normalizeCategorySlugs(rawSlugs)
	if err != nil {
		return nil, err
	}
	categories, err := s.categories.FindActiveBySlugs(ctx, slugs)
	if err != nil {
		return nil, err
	}
	if len(categories) != len(slugs) {
		return nil, invalidInput("choose categories from the list")
	}
	return categories, nil
}

// normalizeApplicationLinks checks every link in the application, its limits,
// and that there is at least one.
func normalizeApplicationLinks(application models.CreatorApplication) ([]models.CreatorSocialProfile, []models.CreatorWorkLink, error) {
	if len(application.SocialProfiles) > config.MaxSocialProfiles {
		return nil, nil, invalidInput("add at most %d social profiles", config.MaxSocialProfiles)
	}
	if len(application.WorkLinks) > config.MaxWorkLinks {
		return nil, nil, invalidInput("add at most %d work links", config.MaxWorkLinks)
	}
	if len(application.SocialProfiles)+len(application.WorkLinks) == 0 {
		return nil, nil, invalidInput("%s", apperrors.ErrLastLinkRequired.Error())
	}

	socialProfiles := make([]models.CreatorSocialProfile, 0, len(application.SocialProfiles))
	for index, input := range application.SocialProfiles {
		profile, err := normalizeSocialProfile(input)
		if err != nil {
			return nil, nil, err
		}
		profile.ID = uuid.New()
		profile.Position = index + 1
		socialProfiles = append(socialProfiles, profile)
	}
	workLinks := make([]models.CreatorWorkLink, 0, len(application.WorkLinks))
	for index, input := range application.WorkLinks {
		link, err := normalizeWorkLink(input)
		if err != nil {
			return nil, nil, err
		}
		link.ID = uuid.New()
		link.Position = index + 1
		workLinks = append(workLinks, link)
	}
	return socialProfiles, workLinks, nil
}

// statusAfterEdit is the creator's status after they change their profile.
func statusAfterEdit(current string) string {
	if current == config.CreatorStatusChangesRequested {
		return config.CreatorStatusSubmitted
	}
	return current
}
