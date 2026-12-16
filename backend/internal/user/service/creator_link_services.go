package service

import (
	"context"

	"github.com/google/uuid"

	"backend/config"
	"backend/internal/user/models"
)

// SocialProfileService adds, changes and removes a creator's social profiles
// after they have applied. Only creators in an editable status can change them.
type SocialProfileService struct {
	profiles socialProfileStore
}

func NewSocialProfileService(profiles socialProfileStore) *SocialProfileService {
	return &SocialProfileService{profiles: profiles}
}

// CreateSocialProfile adds a social profile after the creator's others.
func (s *SocialProfileService) CreateSocialProfile(ctx context.Context, sess *models.UserSession, input models.SocialProfileInput) (*models.CreatorSocialProfile, error) {
	profile, err := normalizeSocialProfile(input)
	if err != nil {
		return nil, err
	}
	if profile.UserID, err = uuid.Parse(sess.UserID); err != nil {
		return nil, err
	}
	if err := s.profiles.AddSocialProfile(ctx, &profile, config.EditableCreatorStatuses, config.MaxSocialProfiles); err != nil {
		return nil, err
	}
	return &profile, nil
}

// UpdateSocialProfile changes the platform and link of one of the creator's
// social profiles.
func (s *SocialProfileService) UpdateSocialProfile(ctx context.Context, sess *models.UserSession, profileID string, input models.SocialProfileInput) (*models.CreatorSocialProfile, error) {
	profile, err := normalizeSocialProfile(input)
	if err != nil {
		return nil, err
	}
	if err := setLinkOwner(&profile.ID, &profile.UserID, profileID, sess.UserID); err != nil {
		return nil, err
	}
	if err := s.profiles.UpdateSocialProfile(ctx, &profile, config.EditableCreatorStatuses); err != nil {
		return nil, err
	}
	return &profile, nil
}

// DeleteSocialProfile removes one of the creator's social profiles, unless it
// is their last link of either kind.
func (s *SocialProfileService) DeleteSocialProfile(ctx context.Context, sess *models.UserSession, profileID string) error {
	if err := uuid.Validate(profileID); err != nil {
		return invalidInput("invalid link id")
	}
	return s.profiles.DeleteSocialProfile(ctx, sess.UserID, profileID, config.EditableCreatorStatuses)
}

// WorkLinkService adds, changes and removes a creator's work links after they
// have applied. Only creators in an editable status can change them.
type WorkLinkService struct {
	links workLinkStore
}

func NewWorkLinkService(links workLinkStore) *WorkLinkService {
	return &WorkLinkService{links: links}
}

// CreateWorkLink adds a work link after the creator's others.
func (s *WorkLinkService) CreateWorkLink(ctx context.Context, sess *models.UserSession, input models.WorkLinkInput) (*models.CreatorWorkLink, error) {
	link, err := normalizeWorkLink(input)
	if err != nil {
		return nil, err
	}
	if link.UserID, err = uuid.Parse(sess.UserID); err != nil {
		return nil, err
	}
	if err := s.links.AddWorkLink(ctx, &link, config.EditableCreatorStatuses, config.MaxWorkLinks); err != nil {
		return nil, err
	}
	return &link, nil
}

// UpdateWorkLink changes the link and title of one of the creator's work links.
func (s *WorkLinkService) UpdateWorkLink(ctx context.Context, sess *models.UserSession, linkID string, input models.WorkLinkInput) (*models.CreatorWorkLink, error) {
	link, err := normalizeWorkLink(input)
	if err != nil {
		return nil, err
	}
	if err := setLinkOwner(&link.ID, &link.UserID, linkID, sess.UserID); err != nil {
		return nil, err
	}
	if err := s.links.UpdateWorkLink(ctx, &link, config.EditableCreatorStatuses); err != nil {
		return nil, err
	}
	return &link, nil
}

// DeleteWorkLink removes one of the creator's work links, unless it is their
// last link of either kind.
func (s *WorkLinkService) DeleteWorkLink(ctx context.Context, sess *models.UserSession, linkID string) error {
	if err := uuid.Validate(linkID); err != nil {
		return invalidInput("invalid link id")
	}
	return s.links.DeleteWorkLink(ctx, sess.UserID, linkID, config.EditableCreatorStatuses)
}

// setLinkOwner parses the link and user IDs into the link being updated.
func setLinkOwner(linkID, ownerID *uuid.UUID, rawLinkID, rawOwnerID string) error {
	parsedLinkID, err := uuid.Parse(rawLinkID)
	if err != nil {
		return invalidInput("invalid link id")
	}
	parsedOwnerID, err := uuid.Parse(rawOwnerID)
	if err != nil {
		return err
	}
	*linkID, *ownerID = parsedLinkID, parsedOwnerID
	return nil
}
