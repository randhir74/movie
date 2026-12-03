package service

import (
	"errors"
	"strings"
	"testing"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/models"
)

func TestNormalizeUsername(t *testing.T) {
	cases := []struct {
		input, want string
		wantErr     bool
	}{
		{input: "asha.kapoor", want: "asha.kapoor"},
		{input: "  @Asha_K  ", want: "asha_k"},
		{input: "ab", wantErr: true},
		{input: strings.Repeat("a", config.MaxUsernameLength+1), wantErr: true},
		{input: "asha kapoor", wantErr: true},
		{input: "asha-kapoor", wantErr: true},
		{input: "आशा123", wantErr: true},
	}
	for _, tc := range cases {
		got, err := normalizeUsername(tc.input)
		if tc.wantErr {
			if !errors.Is(err, apperrors.ErrInvalidInput) {
				t.Errorf("normalizeUsername(%q) err = %v, want ErrInvalidInput", tc.input, err)
			}
			continue
		}
		if err != nil || got != tc.want {
			t.Errorf("normalizeUsername(%q) = %q, %v; want %q", tc.input, got, err, tc.want)
		}
	}
}

func TestNormalizeUserDetails(t *testing.T) {
	details, err := normalizeUserDetails(models.UserDetails{FirstName: " Rekha ", Username: "@Rekha", Bio: "  Actor  "})
	if err != nil {
		t.Fatal(err)
	}
	want := models.UserDetails{FirstName: "Rekha", Username: "rekha", Bio: "Actor"}
	if details != want {
		t.Errorf("details = %+v, want %+v (last name is optional)", details, want)
	}

	invalid := []models.UserDetails{
		{Username: "rekha"}, // no first name
		{FirstName: "Rekha", Username: "rekha", Bio: strings.Repeat("b", config.MaxBioLength+1)},
		{FirstName: strings.Repeat("n", config.MaxNameLength+1), Username: "rekha"},
		{FirstName: "Rekha", Username: "r"},
	}
	for _, input := range invalid {
		if _, err := normalizeUserDetails(input); !errors.Is(err, apperrors.ErrInvalidInput) {
			t.Errorf("normalizeUserDetails(%+v) err = %v, want ErrInvalidInput", input, err)
		}
	}
}

func TestNormalizeCategorySlugs(t *testing.T) {
	got, err := normalizeCategorySlugs([]string{" Acting", "acting", "DANCING", ""})
	if err != nil || strings.Join(got, ",") != "acting,dancing" {
		t.Errorf("got %v, %v; want [acting dancing]", got, err)
	}
	for _, slugs := range [][]string{nil, {" "}, {"a", "b", "c", "d"}} {
		if _, err := normalizeCategorySlugs(slugs); !errors.Is(err, apperrors.ErrInvalidInput) {
			t.Errorf("normalizeCategorySlugs(%v) err = %v, want ErrInvalidInput", slugs, err)
		}
	}
}

func TestNormalizeLinkURL(t *testing.T) {
	cases := []struct {
		input, want string
		wantErr     bool
	}{
		{input: "instagram.com/asha.kapoor", want: "https://instagram.com/asha.kapoor"},
		{input: " https://www.youtube.com/@ashakapoor ", want: "https://www.youtube.com/@ashakapoor"},
		{input: "http://instagram.com/asha", wantErr: true},
		{input: "javascript:alert(1)", wantErr: true},
		{input: "not a link", wantErr: true},
		{input: "", wantErr: true},
		{input: "https://example.com/" + strings.Repeat("a", config.MaxURLLength), wantErr: true},
	}
	for _, tc := range cases {
		got, err := normalizeLinkURL(tc.input)
		if tc.wantErr {
			if !errors.Is(err, apperrors.ErrInvalidInput) {
				t.Errorf("normalizeLinkURL(%q) = %q, %v; want ErrInvalidInput", tc.input, got, err)
			}
			continue
		}
		if err != nil || got != tc.want {
			t.Errorf("normalizeLinkURL(%q) = %q, %v; want %q", tc.input, got, err, tc.want)
		}
	}
}

func TestNormalizeSocialProfile(t *testing.T) {
	profile, err := normalizeSocialProfile(models.SocialProfileInput{Platform: "instagram", URL: "instagram.com/asha"})
	if err != nil || profile.Platform != config.PlatformInstagram || profile.URL != "https://instagram.com/asha" {
		t.Errorf("got %+v, %v", profile, err)
	}
	if _, err := normalizeSocialProfile(models.SocialProfileInput{Platform: "MYSPACE", URL: "myspace.com/asha"}); !errors.Is(err, apperrors.ErrInvalidInput) {
		t.Errorf("unknown platform: err = %v, want ErrInvalidInput", err)
	}
}

func TestYouTubeThumbnailURL(t *testing.T) {
	const videoID = "dQw4w9WgXcQ"
	want := "https://img.youtube.com/vi/" + videoID + "/hqdefault.jpg"
	for _, link := range []string{
		"https://www.youtube.com/watch?v=" + videoID,
		"https://youtube.com/watch?v=" + videoID + "&t=42",
		"https://m.youtube.com/watch?v=" + videoID,
		"https://youtu.be/" + videoID,
		"https://www.youtube.com/shorts/" + videoID,
		"https://www.youtube.com/embed/" + videoID,
	} {
		if got := youTubeThumbnailURL(link); got == nil || *got != want {
			t.Errorf("youTubeThumbnailURL(%q) = %v, want %q", link, got, want)
		}
	}
	for _, link := range []string{
		"https://vimeo.com/123456",
		"https://www.youtube.com/@ashakapoor",
		"https://www.youtube.com/watch?v=short",
		"https://notyoutube.com/watch?v=" + videoID,
	} {
		if got := youTubeThumbnailURL(link); got != nil {
			t.Errorf("youTubeThumbnailURL(%q) = %q, want nil", link, *got)
		}
	}
}

func TestNormalizeWorkLink(t *testing.T) {
	link, err := normalizeWorkLink(models.WorkLinkInput{URL: "youtu.be/dQw4w9WgXcQ", Title: "  Monologue  "})
	if err != nil {
		t.Fatal(err)
	}
	if link.Title == nil || *link.Title != "Monologue" || link.ThumbnailURL == nil {
		t.Errorf("link = %+v, want trimmed title and a thumbnail", link)
	}
	untitled, err := normalizeWorkLink(models.WorkLinkInput{URL: "vimeo.com/123"})
	if err != nil || untitled.Title != nil || untitled.ThumbnailURL != nil {
		t.Errorf("untitled = %+v, %v; want no title or thumbnail", untitled, err)
	}
	if _, err := normalizeWorkLink(models.WorkLinkInput{URL: "vimeo.com/1", Title: strings.Repeat("t", config.MaxLinkTitleLength+1)}); !errors.Is(err, apperrors.ErrInvalidInput) {
		t.Errorf("long title: err = %v, want ErrInvalidInput", err)
	}
}
