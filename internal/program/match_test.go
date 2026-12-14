package program

import (
	"errors"
	"testing"

	"scope-to-md/internal/api"
)

func namePtr(s string) *string { return &s }

// engagement builds the minimum engagement shape the matcher inspects.
func engagement(id, code, name string) api.Engagement {
	return api.Engagement{
		ID:   id,
		Type: "engagement",
		Attributes: api.EngagementAttributes{
			Code: code,
			Name: namePtr(name),
		},
		Links: api.Links{Self: "/v1/engagements/" + id},
	}
}

// fixture mirrors a small slice of a real account listing.
func fixture() []api.Engagement {
	return []api.Engagement{
		engagement("587bcf67-4ba8-44d3-bfd9-831a7b7a7a93", "vinted-uab-mbb", "Vinted Bug Bounty"),
		engagement("3a1d0e6c-1111-4a2b-9c3d-000000000001", "acme-web", "Acme Web"),
		engagement("3a1d0e6c-2222-4a2b-9c3d-000000000002", "acme-mobile", "Acme Mobile"),
		engagement("3a1d0e6c-3333-4a2b-9c3d-000000000003", "acme-api", "Acme API"),
	}
}

func TestResolveExactNameFromMarkdown(t *testing.T) {
	in, err := ParseInput("## Vinted Bug Bounty")
	if err != nil {
		t.Fatalf("ParseInput: %v", err)
	}
	m, err := Resolve(in, fixture())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if m.Kind != MatchExact || m.Field != "name" {
		t.Fatalf("kind/field = %s/%s, want exact/name", m.Kind, m.Field)
	}
	if m.Engagement.Attributes.Code != "vinted-uab-mbb" {
		t.Fatalf("resolved %s", m.Engagement.Attributes.Code)
	}
}

func TestResolveExactCodeFromURL(t *testing.T) {
	in, err := ParseInput("https://bugcrowd.com/engagements/vinted-uab-mbb")
	if err != nil {
		t.Fatalf("ParseInput: %v", err)
	}
	m, err := Resolve(in, fixture())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if m.Field != "code" || m.Kind != MatchExact {
		t.Fatalf("kind/field = %s/%s, want exact/code", m.Kind, m.Field)
	}
}

func TestResolveExactEngagementID(t *testing.T) {
	in, err := ParseInput("587bcf67-4ba8-44d3-bfd9-831a7b7a7a93")
	if err != nil {
		t.Fatalf("ParseInput: %v", err)
	}
	m, err := Resolve(in, fixture())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if m.Field != "id" {
		t.Fatalf("field = %s, want id", m.Field)
	}
}

func TestResolveUniquePartialMatch(t *testing.T) {
	in, err := ParseInput("Vinted")
	if err != nil {
		t.Fatalf("ParseInput: %v", err)
	}
	m, err := Resolve(in, fixture())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if m.Kind != MatchPartial {
		t.Fatalf("kind = %s, want partial", m.Kind)
	}
	if m.Engagement.Attributes.Code != "vinted-uab-mbb" {
		t.Fatalf("resolved %s", m.Engagement.Attributes.Code)
	}
}

func TestResolveSimilarNamesAreReportedNotGuessed(t *testing.T) {
	in, err := ParseInput("Acme")
	if err != nil {
		t.Fatalf("ParseInput: %v", err)
	}
	_, err = Resolve(in, fixture())
	var ambiguous *AmbiguousError
	if !errors.As(err, &ambiguous) {
		t.Fatalf("Resolve(Acme) error = %v, want AmbiguousError", err)
	}
	if len(ambiguous.Candidates) != 3 {
		t.Fatalf("got %d candidates, want 3", len(ambiguous.Candidates))
	}
	// Candidates must be ordered for a stable prompt.
	if ambiguous.Candidates[0].DisplayName() > ambiguous.Candidates[1].DisplayName() {
		t.Fatal("candidates are not sorted by name")
	}
}

func TestResolveNoMatchIsNotAnAccessProblem(t *testing.T) {
	in, err := ParseInput("Definitely Not A Program Here")
	if err != nil {
		t.Fatalf("ParseInput: %v", err)
	}
	_, err = Resolve(in, fixture())
	var missing *NotFoundError
	if !errors.As(err, &missing) {
		t.Fatalf("error = %v, want NotFoundError", err)
	}
	if missing.Access {
		t.Fatal("a plain name that matched nothing must not be reported as an access problem")
	}
}

func TestResolveUnknownCodeIsAnAccessProblem(t *testing.T) {
	in, err := ParseInput("https://bugcrowd.com/engagements/unknown-private-program")
	if err != nil {
		t.Fatalf("ParseInput: %v", err)
	}
	_, err = Resolve(in, fixture())
	var missing *NotFoundError
	if !errors.As(err, &missing) {
		t.Fatalf("error = %v, want NotFoundError", err)
	}
	if !missing.Access {
		t.Fatal("an engagement URL that is not visible to the token must be reported as an access problem")
	}
}

func TestResolveEmptyListing(t *testing.T) {
	in, _ := ParseInput("Anything")
	_, err := Resolve(in, nil)
	var missing *NotFoundError
	if !errors.As(err, &missing) {
		t.Fatalf("error = %v, want NotFoundError", err)
	}
}

func TestSlugPrefersNameAndStaysSafe(t *testing.T) {
	if got := Slug(fixture()[0]); got != "vinted-bug-bounty" {
		t.Fatalf("Slug = %q, want vinted-bug-bounty", got)
	}
	e := fixture()[0]
	e.Attributes.Name = nil
	if got := Slug(e); got != "vinted-uab-mbb" {
		t.Fatalf("Slug without name = %q, want the code", got)
	}
}
