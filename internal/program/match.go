package program

import (
	"fmt"
	"sort"
	"strings"

	"scope-to-md/internal/api"
)

// MatchKind describes how confidently an input resolved to an engagement.
type MatchKind string

const (
	// MatchExact means the input equals a name, code, or ID exactly.
	MatchExact MatchKind = "exact"
	// MatchPartial means the input is a unique fragment of the name or code.
	MatchPartial MatchKind = "partial"
)

// Match is a successful resolution.
type Match struct {
	Engagement api.Engagement
	Kind       MatchKind
	// Field records what matched: "id", "code", or "name".
	Field string
}

// AmbiguousError lists the engagements that equally matched the input. The CLI
// prints this list and never picks one at random.
type AmbiguousError struct {
	Input      string
	Candidates []api.Engagement
	Kind       MatchKind
}

func (e *AmbiguousError) Error() string {
	return fmt.Sprintf("%q matches %d programs", e.Input, len(e.Candidates))
}

// NotFoundError reports that no engagement matched. Access is set when the
// input named a concrete program (URL or code) that this account cannot see,
// which is a different condition from a name that matched nothing.
type NotFoundError struct {
	Input   string
	Access  bool
	Details string
}

func (e *NotFoundError) Error() string {
	if e.Access {
		return fmt.Sprintf("this account cannot access the program %q", e.Input)
	}
	return fmt.Sprintf("no program matched %q", e.Input)
}

// Resolve maps a parsed input onto exactly one engagement. It prefers an exact
// match on ID, then code, then name, and only then falls back to a unique
// partial match. Ambiguity is always reported, never guessed.
func Resolve(in Input, engagements []api.Engagement) (Match, error) {
	if len(engagements) == 0 {
		return Match{}, &NotFoundError{Input: in.Raw,
			Details: "this token returned no engagements"}
	}
	want := Normalize(in.Text)
	code := Normalize(in.Code)

	// 1. Exact engagement ID, including a bare UUID argument.
	if looksLikeUUID(want) {
		for _, e := range engagements {
			if strings.EqualFold(e.ID, want) {
				return Match{Engagement: e, Kind: MatchExact, Field: "id"}, nil
			}
		}
	}
	// 2. Exact code, from a URL or from a bare code argument.
	for _, candidate := range []string{code, want} {
		if candidate == "" {
			continue
		}
		for _, e := range engagements {
			if Normalize(e.Attributes.Code) == candidate {
				return Match{Engagement: e, Kind: MatchExact, Field: "code"}, nil
			}
		}
	}
	// 3. Exact name.
	for _, e := range engagements {
		if e.Attributes.Name != nil && Normalize(*e.Attributes.Name) == want {
			return Match{Engagement: e, Kind: MatchExact, Field: "name"}, nil
		}
	}

	// 4. Unique partial match on name or code.
	type hit struct {
		engagement api.Engagement
		field      string
	}
	var partial []hit
	seen := map[string]int{}
	add := func(e api.Engagement, field string) {
		if i, ok := seen[e.ID]; ok {
			if partial[i].field != "name" {
				partial[i].field = field
			}
			return
		}
		seen[e.ID] = len(partial)
		partial = append(partial, hit{engagement: e, field: field})
	}
	for _, e := range engagements {
		name := ""
		if e.Attributes.Name != nil {
			name = Normalize(*e.Attributes.Name)
		}
		code := Normalize(e.Attributes.Code)
		switch {
		case name != "" && strings.Contains(name, want):
			add(e, "name")
		case code != "" && strings.Contains(code, want):
			add(e, "code")
		case name != "" && strings.Contains(want, name):
			// Tolerates a decorated input such as "Acme - Bug Bounty".
			add(e, "name")
		}
	}
	switch len(partial) {
	case 0:
		return Match{}, &NotFoundError{Input: in.Raw,
			Access:  in.URL != nil || in.Code != "",
			Details: "no program name or code contains this text"}
	case 1:
		return Match{Engagement: partial[0].engagement, Kind: MatchPartial, Field: partial[0].field}, nil
	}
	sort.SliceStable(partial, func(i, j int) bool {
		return strings.ToLower(partial[i].engagement.DisplayName()) < strings.ToLower(partial[j].engagement.DisplayName())
	})
	candidates := make([]api.Engagement, len(partial))
	for i, p := range partial {
		candidates[i] = p.engagement
	}
	return Match{}, &AmbiguousError{Input: in.Raw, Candidates: candidates, Kind: MatchPartial}
}

// looksLikeUUID reports whether s has the 8-4-4-4-12 shape of an engagement ID.
func looksLikeUUID(s string) bool {
	if len(s) != 36 || strings.Count(s, "-") != 4 {
		return false
	}
	parts := strings.Split(s, "-")
	for i, want := range []int{8, 4, 4, 4, 12} {
		if len(parts[i]) != want {
			return false
		}
	}
	return true
}
