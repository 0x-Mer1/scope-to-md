// Package program turns a user-supplied program reference into one engagement and
// collects everything the documented Hacker API exposes for it.
package program

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

var (
	// markdownLink matches [text](url) so the URL inside a pasted link wins.
	markdownLink = regexp.MustCompile(`\[([^\]]*)\]\(([^)\s]+)\)`)
	// noise strips Markdown emphasis characters that carry no meaning in a name.
	noise = strings.NewReplacer(
		"*", "",
		"_", "",
		"~", "",
		"\x60", "",
		"'", "",
		"\u201c", "",
		"\u201d", "",
		":", " ",
	)
)

// Input is a parsed program reference.
type Input struct {
	// Raw is the argument exactly as the user typed it.
	Raw string
	// Text is the cleaned human-readable program name.
	Text string
	// URL is the engagement URL when the input contained one.
	URL *url.URL
	// Code is the engagement code taken from a URL path, when present.
	Code string
}

// ParseInput cleans one argument: it accepts a plain program name, a Bugcrowd
// engagement URL, or Markdown such as "## Vinted Bug Bounty".
func ParseInput(raw string) (Input, error) {
	in := Input{Raw: raw}
	s := strings.TrimSpace(raw)
	if s == "" {
		return in, fmt.Errorf("empty program reference")
	}
	if m := markdownLink.FindStringSubmatch(s); m != nil {
		// Prefer the link target, keeping its label as fallback text.
		s = strings.TrimSpace(m[2])
		if s == "" {
			s = strings.TrimSpace(m[1])
		}
	}
	s = strings.TrimSpace(strings.TrimLeft(s, "#>-*+ \t"))
	if s == "" {
		return in, fmt.Errorf("no program name found in %q", raw)
	}
	if looksLikeURL(s) {
		u, err := parseEngagementURL(s)
		if err != nil {
			return in, err
		}
		in.URL = u
		in.Code = codeFromPath(u.Path)
		in.Text = in.Code
		if in.Text == "" {
			in.Text = strings.TrimSpace(strings.Trim(u.Path, "/"))
		}
		return in, nil
	}

	// Everything else is a name, possibly still dressed in Markdown emphasis.
	s = strings.Join(strings.Fields(noise.Replace(s)), " ")
	if s == "" {
		return in, fmt.Errorf("no program name found in %q", raw)
	}
	// A bare code like "vinted-uab-mbb" is a text reference too, but remembering
	// it costs nothing and makes exact-code matching cheap.
	if looksLikeCode(s) {
		in.Code = strings.ToLower(s)
	}
	in.Text = s
	return in, nil
}

// looksLikeURL reports whether the reference is a URL rather than a name.
func looksLikeURL(s string) bool {
	if strings.Contains(s, "://") {
		return true
	}
	lower := strings.ToLower(s)
	return strings.HasPrefix(lower, "bugcrowd.com/") || strings.HasPrefix(lower, "www.bugcrowd.com/")
}

func parseEngagementURL(s string) (*url.URL, error) {
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil {
		return nil, fmt.Errorf("invalid URL %q: %w", s, err)
	}
	if u.Host == "" {
		return nil, fmt.Errorf("invalid URL %q: missing host", s)
	}
	host := strings.ToLower(u.Hostname())
	if host != "bugcrowd.com" && !strings.HasSuffix(host, ".bugcrowd.com") {
		return nil, fmt.Errorf("%q is not a bugcrowd.com URL", u.Host)
	}
	return u, nil
}

// codeFromPath extracts the engagement code from /engagements/<code>.
func codeFromPath(p string) string {
	parts := strings.Split(strings.Trim(p, "/"), "/")
	for i, part := range parts {
		if strings.EqualFold(part, "engagements") && i+1 < len(parts) {
			return strings.ToLower(parts[i+1])
		}
	}
	return ""
}

func looksLikeCode(s string) bool {
	if len(s) < 3 || strings.ContainsAny(s, " \t") {
		return false
	}
	dashes := 0
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case r == '-':
			dashes++
		default:
			return false
		}
	}
	return dashes > 0
}

// Normalize lowercases and collapses whitespace for comparison.
func Normalize(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(strings.TrimSpace(s))), " ")
}

// slugify builds a filesystem-safe slug: lowercase alphanumerics and single
// dashes, with every other rune dropped.
func slugify(s string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			lastDash = false
		default:
			if !lastDash && b.Len() > 0 {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}
