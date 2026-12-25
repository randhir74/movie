package tags

import (
	"reflect"
	"strings"
	"testing"

	"backend/config"
)

func TestNormalizeOne(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"hash stripped + lowercased", "#Noir", "noir"},
		{"spaces and punctuation to single dash", "  #Short Film!! ", "short-film"},
		{"underscores and repeats collapse", "Color___Grade", "color-grade"},
		{"user hyphens collapse and trim", "--on--set--", "on-set"},
		{"digits kept", "Super8", "super8"},
		{"empty dropped", "   ", ""},
		{"symbol only dropped", "!!!", ""},
		{"lone hash dropped", "#", ""},
		{"over length dropped", strings.Repeat("a", config.MaxTagLength+1), ""},
		{"exactly max length kept", strings.Repeat("a", config.MaxTagLength), strings.Repeat("a", config.MaxTagLength)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := normalizeOne(c.in); got != c.want {
				t.Fatalf("normalizeOne(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}

func TestNormalizeDedupeKeepsFirstOrder(t *testing.T) {
	got := Normalize([]string{"Noir", "#noir", "short film", "NOIR"})
	want := []string{"noir", "short-film"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Normalize dedupe = %v, want %v", got, want)
	}
}

func TestNormalizeDropsInvalidKeepsValid(t *testing.T) {
	got := Normalize([]string{"#Noir", "noir", "!!!", "  ", "Short Film"})
	want := []string{"noir", "short-film"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Normalize = %v, want %v", got, want)
	}
}

func TestNormalizeCaps(t *testing.T) {
	raw := make([]string, 0, config.MaxPostTags+5)
	for i := 0; i < config.MaxPostTags+5; i++ {
		raw = append(raw, string(rune('a'+i))+"tag")
	}
	got := Normalize(raw)
	if len(got) != config.MaxPostTags {
		t.Fatalf("Normalize cap = %d tags, want %d", len(got), config.MaxPostTags)
	}
}

func TestNormalizeEmptyInput(t *testing.T) {
	if got := Normalize(nil); len(got) != 0 {
		t.Fatalf("Normalize(nil) = %v, want empty", got)
	}
}
