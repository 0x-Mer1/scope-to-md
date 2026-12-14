package export

import (
	"strings"
	"testing"

	"scope-to-md/internal/api"
	"scope-to-md/internal/program"
)

func TestDemoteHeadingsKeepsBriefTextOutOfTheDocumentOutline(t *testing.T) {
	body := "Intro." + "\n" + "## Scope and Rewards" + "\n" + "Text." + "\n" + "#### Deep" + "\n"
	got := demoteHeadings(body)
	if strings.Contains(got, "\n## Scope and Rewards") {
		t.Fatalf("a level-2 heading survived: %q", got)
	}
	if !strings.Contains(got, "\n### Scope and Rewards") {
		t.Errorf("a level-2 heading was not demoted to level 3: %q", got)
	}
	if !strings.Contains(got, "\n##### Deep") {
		t.Errorf("a level-4 heading must stop at level 5: %q", got)
	}
	if !strings.Contains(got, "Intro.") || !strings.Contains(got, "Text.") {
		t.Errorf("body text was changed: %q", got)
	}
}

func TestDemoteHeadingsLeavesCodeFencesAlone(t *testing.T) {
	body := "Example:" + "\n" + "```sh" + "\n" + "# not a heading" + "\n" + "## also not" + "\n" + "```" + "\n" + "## Real" + "\n"
	got := demoteHeadings(body)
	if !strings.Contains(got, "```sh"+"\n"+"# not a heading"+"\n"+"## also not") {
		t.Errorf("fenced block was rewritten: %q", got)
	}
	if !strings.Contains(got, "### Real") {
		t.Errorf("the heading after the fence was not demoted: %q", got)
	}
}

// TestMarkdownBriefHeadingsStaySubordinate guarantees that the published brief
// text, which is arbitrary Markdown, never introduces a second-level section
// that competes with the seven export sections.
func TestMarkdownBriefHeadingsStaySubordinate(t *testing.T) {
	name := "Example Program"
	code := "example-program"
	desc := "Body." + "\n\n" + "## Scope and Rewards" + "\n\nMore."
	b := &program.Bundle{
		Engagement: api.Engagement{
			ID:         "11111111-2222-3333-4444-555555555555",
			Attributes: api.EngagementAttributes{Code: code, Name: &name, State: "in_progress"},
		},
		CurrentBrief: &api.Brief{Name: name, Description: &desc},
		FetchedAt:    "2026-12-13T00:00:00Z",
	}
	doc := Markdown(b, "https://hacker-api.bugcrowd.com", nil)
	for _, line := range strings.Split(doc, "\n") {
		if !strings.HasPrefix(line, "## ") {
			continue
		}
		if !isNumberedSection(line) {
			t.Errorf("brief or announcement text produced a competing heading: %q", line)
		}
	}
	for _, want := range []string{"## 1. Program", "## 4. Brief", "## 5. Attachments"} {
		if !strings.Contains(doc, want) {
			t.Errorf("document is missing %q", want)
		}
	}
}

func isNumberedSection(line string) bool {
	for _, n := range []string{"## 1.", "## 2.", "## 3.", "## 4.", "## 5.", "## 6.", "## 7.", "## Export notes"} {
		if strings.HasPrefix(line, n) {
			return true
		}
	}
	return false
}
