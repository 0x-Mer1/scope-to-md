package program

import (
	"strings"

	"scope-to-md/internal/api"
)

// Slug builds a path-safe directory name for one engagement. It prefers the
// human name and falls back to the code, so two programs that share a name are
// still distinguishable by their code suffix.
func Slug(e api.Engagement) string {
	if s := slugify(e.DisplayName()); s != "" {
		return s
	}
	if s := slugify(e.Attributes.Code); s != "" {
		return s
	}
	if s := slugify(e.ID); s != "" {
		return s
	}
	return "program"
}

// Slugify exposes slug building for callers that need the same rules.
func Slugify(s string) string { return slugify(s) }

// TrimSuffix removes a trailing "-bug-bounty" style noise word set from a slug
// so directories stay short and readable.
func TrimSuffix(slug string) string {
	for _, suffix := range []string{"-bug-bounty-program", "-bug-bounty", "-bounty"} {
		if strings.HasSuffix(slug, suffix) && len(slug) > len(suffix)+2 {
			return strings.TrimSuffix(slug, suffix)
		}
	}
	return slug
}
