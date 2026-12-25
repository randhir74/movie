// Package tags normalizes open, free-text "topic" tags into canonical storable
// form. It is pure (no I/O) and the single source of truth the frontend mirrors,
// so it can be reused and unit-tested wherever topics are accepted.
package tags

import (
	"strings"

	"backend/config"
)

// Normalize cleans a caller's raw topic strings into the final, ordered,
// de-duplicated, capped list to store. Invalid entries (empty, symbol-only, or
// longer than config.MaxTagLength) are dropped silently; the result holds at
// most config.MaxPostTags tags, in first-appearance order.
func Normalize(raw []string) []string {
	seen := make(map[string]bool, len(raw))
	result := make([]string, 0, len(raw))
	for _, value := range raw {
		name := normalizeOne(value)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		result = append(result, name)
		if len(result) >= config.MaxPostTags {
			break
		}
	}
	return result
}

// normalizeOne turns one raw topic into its canonical form, or "" to drop it:
// strip a leading '#', lowercase, and reduce every run of non-[a-z0-9] characters
// (spaces, punctuation, user-typed hyphens) to a single '-', trimmed at the ends.
// Returns "" if nothing usable remains or the result exceeds config.MaxTagLength.
func normalizeOne(raw string) string {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "#")
	raw = strings.ToLower(raw)

	var builder strings.Builder
	pendingSeparator := false
	for _, r := range raw {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			if pendingSeparator && builder.Len() > 0 {
				builder.WriteByte('-')
			}
			pendingSeparator = false
			builder.WriteRune(r)
			continue
		}
		pendingSeparator = true
	}

	name := builder.String()
	if name == "" || len(name) > config.MaxTagLength {
		return ""
	}
	return name
}
