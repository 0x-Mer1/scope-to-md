package export

import (
	"fmt"
	"sort"
	"strings"

	"scope-to-md/internal/api"
	"scope-to-md/internal/program"
)

// Counts summarises what the export contains, for the final CLI summary.
type Counts struct {
	InScope       int
	OutOfScope    int
	VRTExclusions int
	BriefVersions int
	BriefBodies   int
	Resources     int
}

// CountsOf returns the record counts for a bundle.
func CountsOf(b *program.Bundle) Counts {
	c := Counts{
		BriefVersions: len(b.BriefVersions),
		BriefBodies:   len(b.Briefs),
	}
	if b.Scope != nil {
		c.InScope = len(b.Scope.InScope)
		c.OutOfScope = len(b.Scope.OutOfScope)
		c.VRTExclusions = len(b.Scope.VRTExclusions)
	}
	for _, brief := range b.Briefs {
		c.Resources += len(brief.Resources)
	}
	return c
}

// Markdown renders the program document: seven numbered sections in a fixed
// order, the last-fetch timestamp in the header, and a closing note that lists
// anything the API could not provide.
func Markdown(b *program.Bundle, apiBase string, info *WebInfo) string {
	var sb strings.Builder
	e := b.Engagement
	attr := e.Attributes
	counts := CountsOf(b)

	fmt.Fprintf(&sb, "# %s\n\n", e.DisplayName())

	// ---- 1. Program -------------------------------------------------------
	sb.WriteString("## 1. Program\n\n")
	sb.WriteString("| Field | Value |\n|---|---|\n")
	row := func(k, v string) { fmt.Fprintf(&sb, "| %s | %s |\n", k, TableCell(v)) }
	row("Name", e.DisplayName())
	row("Code", attr.Code)
	row("Type", Text(attr.EngagementType))
	row("State", attr.State)
	if info != nil && info.StatusLabel != "" {
		status := info.StatusLabel
		if info.StatusAt != "" {
			status += " (since " + MustTime(&info.StatusAt) + ")"
		}
		row("Status", status)
	}
	row("Testing period", testingPeriod(attr.StartsAt, attr.EndsAt))
	if attr.PausedReason != nil {
		row("Paused reason", *attr.PausedReason)
	}
	if attr.CancellationReason != nil {
		row("Cancellation reason", *attr.CancellationReason)
	}
	row("Tagline", Text(attr.Tagline))
	row("Industry", Text(attr.Industry))
	row("Safe harbor", Text(attr.SafeHarborStatus))
	if info != nil {
		if info.Rewarded != nil {
			row("Vulnerabilities rewarded", fmt.Sprintf("%d", *info.Rewarded))
		}
		if info.AveragePayout != "" {
			row("Average payout", info.AveragePayout+" (last 3 months)")
		}
		if info.ValidationWithin != "" {
			row("Validation within", info.ValidationWithin)
		}
	} // The scope below breaks rewards down per target group; the program-wide
	// line is only needed when the scope cannot carry that detail.
	if !scopeHasRewards(b.Scope) {
		row("Rewards", rewardSummary(b))
	}
	row("Collaboration enabled", boolText(briefCollaboration(b)))
	row("Starts", MustTime(attr.StartsAt))
	row("Ends", MustTime(attr.EndsAt))
	row("Created", MustTime(&attr.CreatedAt))
	row("Updated", MustTime(&attr.UpdatedAt))
	row("Archived", MustTime(attr.ArchivedAt))
	row("Demo program", boolText(attr.IsDemo))
	fmt.Fprintf(&sb, "\n**Public page:** https://bugcrowd.com/engagements/%s\n\n", attr.Code)

	// ---- 2. Scope ---------------------------------------------------------
	fmt.Fprintf(&sb, "## 2. Scope (%d in scope, %d out of scope)\n\n", counts.InScope, counts.OutOfScope)
	if b.Scope == nil {
		sb.WriteString("_Scope could not be retrieved; see the export notes at the end._\n\n")
	} else {
		fmt.Fprintf(&sb, "VRT version `%s`", b.Scope.VRTVersion)
		if b.Scope.LastUpdatedAt != nil {
			fmt.Fprintf(&sb, ", last updated %s", MustTime(b.Scope.LastUpdatedAt))
		}
		sb.WriteString(".\n\n### In scope\n\n")
		if len(b.Scope.InScope) == 0 {
			sb.WriteString("No in-scope targets are published.\n\n")
		} else {
			sb.WriteString("Targets are grouped the way the program page groups them: the reward range\n")
			sb.WriteString("for the group once, then the targets it contains.\n\n")
			for _, g := range groupInScope(b.Scope.InScope) {
				fmt.Fprintf(&sb, "#### %s (%s)\n\n", TableCell(g.name), targetCount(len(g.targets)))
				if g.description != "" {
					fmt.Fprintf(&sb, "%s\n\n", g.description)
				}
				sb.WriteString(rewardTable(g.reward))
				if g.hasNotes {
					sb.WriteString("| # | Type | Target | Categories | Notes |\n|---|---|---|---|---|\n")
					for i, t := range g.targets {
						fmt.Fprintf(&sb, "| %d | %s | %s | %s | %s |\n", i+1,
							TableCell(t.Type), targetCell(t, info),
							TableCell(strings.Join(t.Categories, ", ")), TableCell(Text(t.Description)))
					}
				} else {
					sb.WriteString("| # | Type | Target | Categories |\n|---|---|---|---|\n")
					for i, t := range g.targets {
						fmt.Fprintf(&sb, "| %d | %s | %s | %s |\n", i+1,
							TableCell(t.Type), targetCell(t, info),
							TableCell(strings.Join(t.Categories, ", ")))
					}
				}
				sb.WriteString("\n")
			}
			sb.WriteString("Target links come from the public engagement page, which publishes a URI for every\n")
			sb.WriteString("target; the Hacker API scope endpoint carries only the display name. When no URI is\n")
			sb.WriteString("available the value is shown as-is.\n\n")
		}
		sb.WriteString("### Out of scope\n\n")
		if len(b.Scope.OutOfScope) == 0 {
			sb.WriteString("No out-of-scope entries are published for this engagement.\n\n")
		} else {
			sb.WriteString("| # | Type | Value | Reason |\n|---|---|---|---|\n")
			for i, t := range b.Scope.OutOfScope {
				fmt.Fprintf(&sb, "| %d | %s | %s | %s |\n", i+1,
					TableCell(t.Type), TableCell(Text(t.Value)), TableCell(Text(t.Reason)))
			}
			sb.WriteString("\n")
		}
	}

	// ---- 3. VRT exclusions -------------------------------------------------
	fmt.Fprintf(&sb, "## 3. VRT exclusions (%d)\n\n", counts.VRTExclusions)
	if b.Scope == nil {
		sb.WriteString("_Scope could not be retrieved._\n\n")
	} else if len(b.Scope.VRTExclusions) == 0 {
		sb.WriteString("No VRT exclusions are published for this engagement.\n\n")
	} else {
		sb.WriteString("| # | Rule | Type | VRT categories | Applies to | Notes |\n|---|---|---|---|---|---|\n")
		for i, ex := range b.Scope.VRTExclusions {
			ids := make([]string, 0, len(ex.VRTIDs))
			for _, ref := range ex.VRTIDs {
				ids = append(ids, fmt.Sprintf("%s (v%s)", ref.ID, ref.Version))
			}
			var applies []string
			if ex.AllTargets {
				applies = append(applies, "all targets")
			}
			for _, t := range ex.Targets {
				applies = append(applies, t.Name)
			}
			for _, g := range ex.TargetGroups {
				applies = append(applies, "group "+g.Name)
			}
			fmt.Fprintf(&sb, "| %d | %s | %s | %s | %s | %s |\n", i+1,
				Code(ex.ID), Code(ex.ExclusionType),
				TableCell(strings.Join(ids, ", ")),
				TableCell(strings.Join(applies, ", ")),
				TableCell(Text(ex.Notes)))
		}
		sb.WriteString("\n")
	}

	// ---- 4. Brief ----------------------------------------------------------
	sb.WriteString("## 4. Brief\n\n")
	if b.CurrentBrief == nil {
		sb.WriteString("_The brief is not published or could not be retrieved._\n\n")
	} else {
		sb.WriteString(renderBrief(b.CurrentBrief))
	}

	// ---- 5. Attachments ----------------------------------------------------
	sb.WriteString("## 5. Attachments\n\n")
	if resources := attachmentRows(b); len(resources) == 0 {
		sb.WriteString("The API lists no brief attachments for this engagement.\n\n")
	} else {
		sb.WriteString("The Hacker API 1.0.0 documents no download endpoint for brief resources, so only their metadata can be exported; the files themselves cannot be downloaded through the API.\n\n")
		sb.WriteString("| # | Name | Type | Size | Brief version | Description |\n|---|---|---|---|---|---|\n")
		for i, res := range resources {
			fmt.Fprintf(&sb, "| %d | %s | %s | %s | %s | %s |\n", i+1,
				TableCell(res.resource.Name), TableCell(Text(res.resource.FileType)),
				Bytes(res.resource.SizeBytes), Code(res.version),
				TableCell(Text(res.resource.Description)))
		}
		sb.WriteString("\n")
	}

	// ---- Export notes ------------------------------------------------------
	if len(b.Notes) > 0 || len(b.MissingVersions) > 0 {
		sb.WriteString("## Export notes\n\n")
		for _, n := range b.Notes {
			fmt.Fprintf(&sb, "- %s\n", n)
		}
		for _, id := range b.MissingVersions {
			fmt.Fprintf(&sb, "- Missing content for brief version %s\n", Code(id))
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

// renderBrief writes one brief version. With detailed set, resources are
// expanded; the full published text is always written.
func renderBrief(br *api.Brief) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "- Version ID: %s\n", Code(br.VersionID))
	fmt.Fprintf(&sb, "- Published: %s\n", MustTime(br.PublishedAt))
	fmt.Fprintf(&sb, "- Name: %s\n", TableCell(br.Name))
	if br.Tagline != nil {
		fmt.Fprintf(&sb, "- Tagline: %s\n", TableCell(*br.Tagline))
	}
	if br.Industry != nil {
		fmt.Fprintf(&sb, "- Industry: %s\n", TableCell(*br.Industry))
	}
	if br.SafeHarborStatus != nil {
		fmt.Fprintf(&sb, "- Safe harbor: %s\n", *br.SafeHarborStatus)
	}
	fmt.Fprintf(&sb, "- Collaboration enabled: %s\n", boolText(br.CollaborationEnabled))
	fmt.Fprintf(&sb, "- Coordinated disclosure: %s\n", boolText(br.Disclosure.CoordinatedDisclosure))
	sb.WriteString("\n### Description\n\n")
	sb.WriteString(demoteHeadings(orNone(br.Description)))
	sb.WriteString("\n\n### Targets overview\n\n")
	sb.WriteString(demoteHeadings(orNone(br.TargetsOverview)))
	sb.WriteString("\n\n### Additional information\n\n")
	sb.WriteString(demoteHeadings(orNone(br.AdditionalInformation)))
	sb.WriteString("\n")
	fmt.Fprintf(&sb, "\n### Resources (%d)\n\n", len(br.Resources))
	if len(br.Resources) == 0 {
		sb.WriteString("No resources are attached to this brief.\n")
	} else {
		for _, res := range br.Resources {
			fmt.Fprintf(&sb, "- **%s** (%s, %s)", res.Name, Text(res.FileType), Bytes(res.SizeBytes))
			if res.Description != nil && strings.TrimSpace(*res.Description) != "" {
				fmt.Fprintf(&sb, " \u2014 %s", OneLine(*res.Description))
			}
			sb.WriteString("\n")
		}
	}
	sb.WriteString("\n")
	return sb.String()
}

// demoteHeadings shifts the ATX headings inside an API-provided Markdown body
// three levels down, so the published brief text can never collide with the
// numbered sections of this document. Fenced code blocks are left untouched.
func demoteHeadings(body string) string {
	lines := strings.Split(body, "\n")
	inFence := false
	var fence string
	for i, line := range lines {
		trimmed := strings.TrimLeft(line, " \t")
		if !inFence {
			if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
				inFence = true
				fence = trimmed[:3]
				continue
			}
		} else {
			if strings.HasPrefix(trimmed, fence) {
				inFence = false
			}
			continue
		}
		level := 0
		for level < len(trimmed) && level < 6 && trimmed[level] == '#' {
			level++
		}
		if level == 0 || level >= len(trimmed) {
			continue
		}
		// Customers write headings without a space after the hashes, and then
		// Markdown renderers such as Obsidian show the raw "##Title" text.
		// Add the missing space so the heading actually renders.
		rest := trimmed[level:]
		if len(rest) > 0 && rest[0] != ' ' && rest[0] != '\t' {
			rest = " " + strings.TrimLeft(rest, " \t")
		}
		newLevel := level + 1
		if newLevel < 3 {
			newLevel = 3
		}
		if newLevel > 6 {
			newLevel = 6
		}
		indent := line[:len(line)-len(trimmed)]
		lines[i] = indent + strings.Repeat("#", newLevel) + rest
	}
	return strings.Join(lines, "\n")
}

func briefCollaboration(b *program.Bundle) bool {
	return b.CurrentBrief != nil && b.CurrentBrief.CollaborationEnabled
}

func orNone(s *string) string {
	if s == nil || strings.TrimSpace(*s) == "" {
		return "_Not provided._"
	}
	return strings.TrimSpace(*s)
}

func boolText(v bool) string {
	if v {
		return "yes"
	}
	return "no"
}

// scopeGroup is one target group with the reward range that applies to every
// target inside it, which is how the program page presents scope.
type scopeGroup struct {
	name        string
	description string
	reward      *api.RewardRange
	targets     []api.ScopeTarget
	hasNotes    bool
}

// groupInScope buckets targets by group name, keeping the API order.
func groupInScope(list []api.ScopeTarget) []scopeGroup {
	var groups []scopeGroup
	index := map[string]int{}
	for _, t := range list {
		name := "Other targets"
		if t.TargetGroupName != nil && strings.TrimSpace(*t.TargetGroupName) != "" {
			name = strings.TrimSpace(*t.TargetGroupName)
		}
		i, ok := index[name]
		if !ok {
			i = len(groups)
			index[name] = i
			groups = append(groups, scopeGroup{name: name})
		}
		g := &groups[i]
		g.targets = append(g.targets, t)
		if g.reward == nil && t.RewardRange != nil {
			g.reward = t.RewardRange
		}
		if g.description == "" && t.TargetGroupDescription != nil {
			g.description = OneLine(*t.TargetGroupDescription)
		}
		if t.Description != nil && strings.TrimSpace(*t.Description) != "" {
			g.hasNotes = true
		}
	}
	return groups
}

// rewardTable renders one group reward range.
func rewardTable(r *api.RewardRange) string {
	if r == nil {
		return "No reward range is published for this group.\n\n"
	}
	var sb strings.Builder
	sb.WriteString("| Priority | Minimum | Maximum |\n|---|---|---|\n")
	for i, b := range []api.RewardBounds{r.P1, r.P2, r.P3, r.P4, r.P5} {
		fmt.Fprintf(&sb, "| P%d | %s | %s |\n", i+1, Currency(b.MinCents), Currency(b.MaxCents))
	}
	sb.WriteString("\n")
	return sb.String()
}

// targetCell renders a target value. An operator-supplied link wins; otherwise
// the value is linked only when it already is a hostname. A display name never
// gets a guessed URL.
func targetCell(t api.ScopeTarget, info *WebInfo) string {
	v := t.Value
	if v == nil || strings.TrimSpace(*v) == "" {
		return "-"
	}
	s := strings.TrimSpace(*v)
	if info != nil {
		if url := info.TargetURIs[t.ID]; url != "" {
			return "[" + TableCell(s) + "](" + url + ")"
		}
	}
	if isHostname(s) {
		return "[" + s + "](https://" + s + ")"
	}
	return TableCell(s)
}

// isHostname reports whether s is a bare DNS name such as www.vinted.com.
func isHostname(s string) bool {
	if len(s) < 4 || strings.ContainsAny(s, " /:") {
		return false
	}
	dot := strings.LastIndexByte(s, 46)
	if dot <= 0 || len(s)-dot-1 < 2 {
		return false
	}
	for _, r := range s {
		ok := r == 46 || r == 45 || (r >= 97 && r <= 122) || (r >= 48 && r <= 57)
		if !ok {
			return false
		}
	}
	return true
}

// targetCount renders a target count with correct pluralisation.
func targetCount(n int) string {
	if n == 1 {
		return "1 target"
	}
	return fmt.Sprintf("%d targets", n)
}

// rewardSummary renders the program-wide reward range as one line, so the
// document carries it once and leaves the per-group breakdown to the scope.
func rewardSummary(b *program.Bundle) string {
	if b.CurrentBrief == nil {
		return "Not provided"
	}
	if rr := RewardRange(b.CurrentBrief.RewardRange); rr != "" {
		return rr
	}
	return "Not provided"
}

// scopeHasRewards reports whether the scope already carries per-group rewards.
func scopeHasRewards(s *api.Scope) bool {
	if s == nil {
		return false
	}
	for _, t := range s.InScope {
		if t.RewardRange != nil {
			return true
		}
	}
	return false
}

// WebInfo is optional data read from the public engagement page: the URI of
// each target, the status claim and the public statistics. The Hacker API does
// not expose any of it, so every field may be empty.
type WebInfo struct {
	TargetURIs       map[string]string
	StatusLabel      string
	StatusAt         string
	Rewarded         *int
	AveragePayout    string
	ValidationWithin string
}

// testingPeriod summarises the run of the program the way the public page does.
func testingPeriod(starts, ends *string) string {
	start := MustTime(starts)
	end := MustTime(ends)
	switch {
	case start == "" && end == "":
		return "-"
	case start != "" && end == "":
		return "Ongoing, started " + start
	case start == "":
		return "Ended " + end
	default:
		return start + " – " + end
	}
}

// attachmentRow is one brief resource together with the version it belongs to.
type attachmentRow struct {
	version  string
	resource api.Resource
}

// attachmentRows lists the resources of the current brief first, then any other
// brief body that was archived, so the table never depends on the version
// index being fetched.
func attachmentRows(b *program.Bundle) []attachmentRow {
	var rows []attachmentRow
	seen := map[string]bool{}
	if b.CurrentBrief != nil {
		seen[b.CurrentBrief.VersionID] = true
		for _, res := range b.CurrentBrief.Resources {
			rows = append(rows, attachmentRow{version: b.CurrentBrief.VersionID, resource: res})
		}
	}
	ids := make([]string, 0, len(b.Briefs))
	for id := range b.Briefs {
		if !seen[id] {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	for _, id := range ids {
		brief := b.Briefs[id]
		for _, res := range brief.Resources {
			rows = append(rows, attachmentRow{version: id, resource: res})
		}
	}
	return rows
}
