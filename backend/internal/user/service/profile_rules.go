package service

import (
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/models"
)

// This file holds the validation rules for profiles, creator applications and
// links (Profiles spec, PROF-001–018). Each function trims and normalizes the
// input and returns ErrInvalidInput with a message the user can act on.

var (
	usernamePattern       = regexp.MustCompile(config.UsernamePattern)
	youTubeVideoIDPattern = regexp.MustCompile(config.YouTubeVideoIDPattern)
)

// normalizeUserDetails checks the name, username and bio from profile setup or
// edit profile. The first name and username are required.
func normalizeUserDetails(input models.UserDetails) (models.UserDetails, error) {
	details := models.UserDetails{
		FirstName: strings.TrimSpace(input.FirstName),
		LastName:  strings.TrimSpace(input.LastName),
		Bio:       strings.TrimSpace(input.Bio),
	}
	if details.FirstName == config.EmptyString {
		return models.UserDetails{}, invalidInput("first name is required")
	}
	if tooLong(details.FirstName, config.MaxNameLength) || tooLong(details.LastName, config.MaxNameLength) {
		return models.UserDetails{}, invalidInput("first and last name must be at most %d characters", config.MaxNameLength)
	}
	if tooLong(details.Bio, config.MaxBioLength) {
		return models.UserDetails{}, invalidInput("bio must be at most %d characters", config.MaxBioLength)
	}
	username, err := normalizeUsername(input.Username)
	if err != nil {
		return models.UserDetails{}, err
	}
	details.Username = username
	return details, nil
}

// normalizeUsername lower-cases the username, drops a leading "@" and checks
// its length and characters.
func normalizeUsername(raw string) (string, error) {
	username := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(raw), config.UsernamePrefix))
	length := utf8.RuneCountInString(username)
	if length < config.MinUsernameLength || length > config.MaxUsernameLength {
		return config.EmptyString, invalidInput("username must be %d–%d characters", config.MinUsernameLength, config.MaxUsernameLength)
	}
	if !usernamePattern.MatchString(username) {
		return config.EmptyString, invalidInput("username can only use letters, numbers, dots and underscores")
	}
	return username, nil
}

// normalizeCategorySlugs lower-cases and de-duplicates the chosen category slugs
// and checks there are between 1 and MaxCreatorCategories.
func normalizeCategorySlugs(raw []string) ([]string, error) {
	slugs := make([]string, 0, len(raw))
	for _, slug := range raw {
		slug = strings.ToLower(strings.TrimSpace(slug))
		if slug != config.EmptyString && !slices.Contains(slugs, slug) {
			slugs = append(slugs, slug)
		}
	}
	if len(slugs) == 0 || len(slugs) > config.MaxCreatorCategories {
		return nil, invalidInput("choose between 1 and %d categories", config.MaxCreatorCategories)
	}
	return slugs, nil
}

// normalizeSocialProfile checks the platform and the link of a social profile.
func normalizeSocialProfile(input models.SocialProfileInput) (models.CreatorSocialProfile, error) {
	platform := strings.ToUpper(strings.TrimSpace(input.Platform))
	if !slices.Contains(config.SocialPlatforms, platform) {
		return models.CreatorSocialProfile{}, invalidInput("platform must be one of %s", strings.Join(config.SocialPlatforms, ", "))
	}
	link, err := normalizeLinkURL(input.URL)
	if err != nil {
		return models.CreatorSocialProfile{}, err
	}
	return models.CreatorSocialProfile{Platform: platform, URL: link}, nil
}

// normalizeWorkLink checks the link and optional title of a work link and adds
// a thumbnail for YouTube videos.
func normalizeWorkLink(input models.WorkLinkInput) (models.CreatorWorkLink, error) {
	link, err := normalizeLinkURL(input.URL)
	if err != nil {
		return models.CreatorWorkLink{}, err
	}
	title := strings.TrimSpace(input.Title)
	if tooLong(title, config.MaxLinkTitleLength) {
		return models.CreatorWorkLink{}, invalidInput("title must be at most %d characters", config.MaxLinkTitleLength)
	}
	workLink := models.CreatorWorkLink{URL: link, ThumbnailURL: youTubeThumbnailURL(link)}
	if title != config.EmptyString {
		workLink.Title = &title
	}
	return workLink, nil
}

// normalizeLinkURL accepts a link with or without "https://" and returns it as
// an https URL. Plain http links are refused (PROF-017).
func normalizeLinkURL(raw string) (string, error) {
	link := strings.TrimSpace(raw)
	if !strings.Contains(link, "://") {
		link = config.SecureURLScheme + "://" + link
	}
	if len(link) > config.MaxURLLength {
		return config.EmptyString, invalidInput("links must be at most %d characters", config.MaxURLLength)
	}
	parsed, err := url.Parse(link)
	if err != nil || parsed.Scheme != config.SecureURLScheme || !strings.Contains(parsed.Hostname(), ".") {
		return config.EmptyString, invalidInput("enter a valid https link, for example https://instagram.com/yourname")
	}
	return parsed.String(), nil
}

// youTubeThumbnailURL returns the thumbnail of a YouTube video link, or nil if
// the link isn't a YouTube video.
func youTubeThumbnailURL(link string) *string {
	parsed, err := url.Parse(link)
	if err != nil {
		return nil
	}
	host := strings.ToLower(parsed.Hostname())
	var videoID string
	switch {
	case host == config.YouTubeShortHost:
		videoID = strings.Trim(parsed.Path, "/")
	case slices.Contains(config.YouTubeHosts, host) && parsed.Path == config.YouTubeWatchPath:
		videoID = parsed.Query().Get(config.YouTubeVideoIDQueryParam)
	case slices.Contains(config.YouTubeHosts, host):
		for _, prefix := range config.YouTubeIDPathPrefixes {
			if rest, found := strings.CutPrefix(parsed.Path, prefix); found {
				videoID, _, _ = strings.Cut(rest, "/")
			}
		}
	}
	if !youTubeVideoIDPattern.MatchString(videoID) {
		return nil
	}
	thumbnail := fmt.Sprintf(config.YouTubeThumbnailURLFormat, videoID)
	return &thumbnail
}

func tooLong(value string, maxLength int) bool {
	return utf8.RuneCountInString(value) > maxLength
}

func invalidInput(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{apperrors.ErrInvalidInput}, args...)...)
}
