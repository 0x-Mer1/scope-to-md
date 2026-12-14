// Package export renders a collected program bundle as Markdown and JSON.
package export

import (
	"fmt"
	"strings"
	"time"

	"scope-to-md/internal/api"
)

// Currency formats a documented cent amount, for example 380000 -> "$3,800".
func Currency(cents *int64) string {
	if cents == nil {
		return "-"
	}
	v := *cents
	neg := v < 0
	if neg {
		v = -v
	}
	whole := v / 100
	frac := v % 100
	s := fmt.Sprintf("%d", whole)
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	out := "$" + b.String()
	if frac != 0 {
		out += fmt.Sprintf(".%02d", frac)
	}
	if neg {
		out = "-" + out
	}
	return out
}

// RewardRange renders the documented per-priority reward table.
func RewardRange(r *api.RewardRange) string {
	if r == nil {
		return ""
	}
	parts := []string{
		"P1 " + bounds(r.P1),
		"P2 " + bounds(r.P2),
		"P3 " + bounds(r.P3),
		"P4 " + bounds(r.P4),
		"P5 " + bounds(r.P5),
	}
	out := strings.Join(parts, " / ")
	if r.ProgramMaxCents != nil {
		out += " (program max " + Currency(r.ProgramMaxCents) + ")"
	}
	return out
}

func bounds(b api.RewardBounds) string {
	if b.MinCents == nil && b.MaxCents == nil {
		return "-"
	}
	return Currency(b.MinCents) + "–" + Currency(b.MaxCents)
}

// MustTime renders an RFC3339 timestamp as a stable UTC string, or the input.
func MustTime(s *string) string {
	if s == nil || *s == "" {
		return ""
	}
	t, err := time.Parse(time.RFC3339, *s)
	if err != nil {
		return *s
	}
	return t.UTC().Format("2006-01-02 15:04:05 UTC")
}

// Code renders an inline code span, escaping any backticks in the value.
func Code(s string) string {
	if s == "" {
		return "-"
	}
	return "`" + strings.ReplaceAll(s, "`", "'") + "`"
}

// Text renders a possibly-empty pointer as plain text or an explicit dash.
func Text(s *string) string {
	if s == nil {
		return "Not provided"
	}
	if strings.TrimSpace(*s) == "" {
		return "Not provided"
	}
	return *s
}

// OneLine collapses whitespace so a value fits a Markdown table cell.
func OneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// TableCell escapes the characters that would break a Markdown table row.
func TableCell(s string) string {
	s = OneLine(s)
	s = strings.ReplaceAll(s, "|", "\\|")
	if s == "" {
		return "-"
	}
	return s
}

// Bytes renders a documented size_bytes value.
func Bytes(n *int64) string {
	if n == nil {
		return "-"
	}
	const unit = 1024
	v := *n
	if v < unit {
		return fmt.Sprintf("%d B", v)
	}
	div, exp := int64(unit), 0
	for m := v / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(v)/float64(div), "KMGTPE"[exp])
}
