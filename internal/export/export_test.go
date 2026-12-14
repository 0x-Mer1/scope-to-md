package export_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"scope-to-md/internal/api"
	"scope-to-md/internal/export"
	"scope-to-md/internal/program"
)

const (
	testID    = "587bcf67-4ba8-44d3-bfd9-831a7b7a7a93"
	testCode  = "vinted-uab-mbb"
	testV1    = "fc3310d2-8533-461e-9c92-5dd38dbf3d04"
	testV2    = "11111111-2222-3333-4444-555555555555"
	testAnnID = "74ec02be-a8a5-4914-a8e3-1a3d2d82aa6f"
)

// fakeAPI implements the documented endpoints this tool uses. Every handler
// asserts the documented request shape so a client regression is caught here.
func fakeAPI(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()

	mux.HandleFunc("/v1/engagements", func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Token test:secret" {
			t.Errorf("Authorization = %q", got)
		}
		if limit := r.URL.Query().Get("limit"); limit != "" {
			n, _ := strconv.Atoi(limit)
			if n < 1 || n > 100 {
				t.Errorf("limit %d is outside the documented 1..100 range", n)
			}
		}
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
		all := []map[string]any{
			engagementJSON("8a2f0c11-0000-4a2b-9c3d-00000000000a", "another-program", "Another Program"),
			engagementJSON(testID, testCode, "Vinted Bug Bounty"),
		}
		page := []map[string]any{}
		if offset < len(all) {
			page = all[offset:]
		}
		writeJSON(t, w, map[string]any{
			"data": page,
			"pagination": map[string]any{
				"offset": offset, "limit": 100, "total_count": len(all), "has_more": false,
			},
		})
	})

	mux.HandleFunc("/v1/engagements/"+testID, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(t, w, map[string]any{"data": engagementJSON(testID, testCode, "Vinted Bug Bounty")})
	})

	mux.HandleFunc("/v1/engagements/"+testID+"/scope", func(w http.ResponseWriter, r *http.Request) {
		// Documented as a bare object, without a "data" wrapper.
		writeJSON(t, w, map[string]any{
			"engagement_id":   testID,
			"vrt_version":     "1.19.1",
			"last_updated_at": "2026-11-13T10:41:12Z",
			"in_scope": []map[string]any{
				{
					"id": "t1", "type": "website", "value": "vinted.example",
					"description": "Main app", "target_group_name": "Core",
					"categories": []string{"web"},
					"reward_range": map[string]any{
						"p1": map[string]any{"min_cents": 380000, "max_cents": 500000},
					},
				},
			},
			"out_of_scope": []map[string]any{
				{"type": "website", "value": "blog.vinted.example", "reason": "Third party"},
			},
			"vrt_exclusions": []map[string]any{
				{
					"id": "ex1", "exclusion_type": "out_of_scope",
					"vrt_ids":     []map[string]any{{"id": "broken_access_control", "version": "1.19.1"}},
					"all_targets": false,
					"targets":     []map[string]any{{"id": "t1", "name": "vinted.example"}},
					"notes":       "Rate limiting reports are excluded.",
				},
			},
		})
	})

	mux.HandleFunc("/v1/engagements/"+testID+"/brief", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("version_id") {
		case "":
			writeJSON(t, w, briefJSON(testV2, "Current brief description."))
		case testV1:
			writeJSON(t, w, briefJSON(testV1, "Older brief description, still archived."))
		case testV2:
			writeJSON(t, w, briefJSON(testV2, "Current brief description."))
		default:
			w.WriteHeader(404)
			writeJSON(t, w, map[string]any{"errors": []map[string]any{
				{"status": "404", "code": "brief_version_not_found", "detail": "no such version"},
			}})
		}
	})

	mux.HandleFunc("/v1/engagements/"+testID+"/brief/versions", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(t, w, map[string]any{
			"data": []map[string]any{
				{"id": testV2, "published_at": "2026-11-13T10:41:12Z", "published_label": "today", "tags": []string{"current"}, "latest": true},
				{"id": testV1, "published_at": "2026-09-01T09:00:00Z", "published_label": "September", "tags": []string{}, "latest": false},
			},
			"pagination": map[string]any{"offset": 0, "limit": 100, "total_count": 2, "has_more": false},
		})
	})

	mux.HandleFunc("/v1/engagements/"+testID+"/announcements", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(t, w, map[string]any{
			"data": []map[string]any{
				{
					"id":   testAnnID,
					"type": "announcement",
					"attributes": map[string]any{
						"title":        "The engagement transitioned to public",
						"body":         "## Now public" + "\n\n" + "All researchers may now submit.",
						"body_html":    "<h2>Now public</h2>",
						"published_by": "Bugcrowd",
						"published_at": "2026-11-01T12:00:00Z",
					},
				},
			},
			"pagination": map[string]any{"offset": 0, "limit": 100, "total_count": 1, "has_more": false},
		})
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func engagementJSON(id, code, name string) map[string]any {
	return map[string]any{
		"id":   id,
		"type": "engagement",
		"attributes": map[string]any{
			"code": code, "name": name, "state": "in_progress",
			"tagline": "Ship it", "industry": "eCommerce",
			"safe_harbor_status": "full", "is_demo": false,
			"created_at": "2026-01-02T03:04:05Z", "updated_at": "2026-11-13T10:41:12Z",
		},
		"links": map[string]any{
			"self":           "/v1/engagements/" + id,
			"scope":          "/v1/engagements/" + id + "/scope",
			"brief":          "/v1/engagements/" + id + "/brief",
			"brief_versions": "/v1/engagements/" + id + "/brief/versions",
			"announcements":  "/v1/engagements/" + id + "/announcements",
		},
	}
}

func briefJSON(versionID, description string) map[string]any {
	return map[string]any{
		"engagement_id":          testID,
		"version_id":             versionID,
		"published_at":           "2026-11-13T10:41:12Z",
		"name":                   "Vinted Bug Bounty",
		"tagline":                "Ship it",
		"industry":               "eCommerce",
		"collaboration_enabled":  true,
		"description":            description,
		"targets_overview":       "Everything listed in scope.",
		"additional_information": "Report through the platform only.",
		"resources": []map[string]any{
			{"id": "r1", "name": "rules.pdf", "file_type": "pdf", "size_bytes": 2048},
		},
		"disclosure": map[string]any{"coordinated_disclosure": true},
		"reward_range": map[string]any{
			"p1":                map[string]any{"min_cents": 380000, "max_cents": 500000},
			"p2":                map[string]any{"min_cents": 100000, "max_cents": 200000},
			"program_max_cents": 500000,
		},
	}
}

func writeJSON(t *testing.T, w http.ResponseWriter, v any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		t.Errorf("encoding fixture: %v", err)
	}
}

// collectFixture runs the real client against the fake API and returns a bundle.
func collectFixture(t *testing.T) (*program.Bundle, string) {
	t.Helper()
	srv := fakeAPI(t)
	client, err := api.NewClient(api.Config{
		BaseURL: srv.URL,
		Token:   "Token test:secret",
		Limiter: api.NewLimiter(0), // no throttling in tests
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	in, err := program.ParseInput("## Vinted Bug Bounty")
	if err != nil {
		t.Fatalf("ParseInput: %v", err)
	}
	list, _, err := client.Engagements(ctx)
	if err != nil {
		t.Fatalf("Engagements: %v", err)
	}
	match, err := program.Resolve(in, list)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	bundle, err := program.Collect(ctx, client, match.Engagement, program.Options{FetchBriefVersions: true})
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}
	bundle.FetchedAt = "2026-12-13T16:00:00Z"
	return bundle, srv.URL
}

func TestMarkdownPersistsEverySection(t *testing.T) {
	bundle, base := collectFixture(t)
	doc := export.Markdown(bundle, base, nil)

	for _, want := range []string{
		"# Vinted Bug Bounty",
		"## 1. Program",
		"## 2. Scope (1 in scope, 1 out of scope)",
		"## 3. VRT exclusions (1)",
		"## 4. Brief",
		"## 5. Attachments",
		"vinted.example",
		"blog.vinted.example",
		"broken_access_control",
		"Current brief description.",
		"$3,800",
		"rules.pdf",
		testV1,
		testV2,
		"#### Core (1 target)",
		"[vinted.example](https://vinted.example)",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("markdown is missing %q", want)
		}
	}
	// A missing download route must be stated plainly, never invented.
	if !strings.Contains(doc, "no download endpoint") {
		t.Error("markdown must state that attachments cannot be downloaded")
	}
	// The engagement id is noise in a reader-facing document.
	if strings.Contains(doc, testID) {
		t.Error("markdown must not carry the engagement id")
	}
}

// TestMarkdownStatesInstructionsOnce guards the regression that repeated the
// published instructions once per brief version.
func TestMarkdownStatesInstructionsOnce(t *testing.T) {
	bundle, base := collectFixture(t)
	doc := export.Markdown(bundle, base, nil)

	if n := strings.Count(doc, "Current brief description."); n != 1 {
		t.Errorf("the current brief body appears %d times, want exactly once", n)
	}
	if strings.Contains(doc, "Older brief description, still archived.") {
		t.Error("an earlier version body was repeated in the markdown")
	}
	if strings.Contains(doc, "## 5. Brief versions") {
		t.Error("the brief version index must not be rendered")
	}
}

// TestMarkdownRewardsAppearPerGroupNotPerTarget keeps the reward table out of
// every target row, which is what made the document so repetitive.
func TestMarkdownRewardsAppearPerGroupNotPerTarget(t *testing.T) {
	bundle, base := collectFixture(t)
	doc := export.Markdown(bundle, base, nil)

	if n := strings.Count(doc, "| P1 | $3,800 | $5,000 |"); n != 1 {
		t.Errorf("the group reward table appears %d times, want once", n)
	}
	if strings.Count(doc, "P1 $3,800–$5,000") > 0 {
		t.Error("rewards must not be repeated inline per target")
	}
}

func TestRawJSONKeepsEveryRecord(t *testing.T) {
	bundle, base := collectFixture(t)
	raw, err := export.RawJSON(bundle, base)
	if err != nil {
		t.Fatalf("RawJSON: %v", err)
	}
	var doc struct {
		Engagement    map[string]any            `json:"engagement"`
		Scope         map[string]any            `json:"scope"`
		BriefVersions []map[string]any          `json:"brief_versions"`
		BriefBodies   map[string]map[string]any `json:"brief_bodies"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if doc.Engagement["id"] != testID {
		t.Errorf("engagement id = %v", doc.Engagement["id"])
	}
	if len(doc.BriefVersions) != 2 {
		t.Errorf("brief_versions = %d, want 2", len(doc.BriefVersions))
	}
	for _, id := range []string{testV1, testV2} {
		if _, ok := doc.BriefBodies[id]; !ok {
			t.Errorf("brief body for %s is missing", id)
		}
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(raw, &top); err != nil {
		t.Fatalf("unmarshal top level: %v", err)
	}
	if _, ok := top["announcements"]; ok {
		t.Error("the raw document must not carry a top-level announcements field")
	}
	if doc.Scope["vrt_version"] != "1.19.1" {
		t.Errorf("scope vrt_version = %v", doc.Scope["vrt_version"])
	}
}

func TestWriteProducesProgramFile(t *testing.T) {
	bundle, base := collectFixture(t)
	doc := export.Markdown(bundle, base, nil)
	out := t.TempDir()
	paths, err := export.Write(doc, []byte("{}"), export.Options{
		OutputDir: out, Slug: "vinted-bug-bounty", RawJSON: true,
	})
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if filepath.Dir(paths.ProgramFile) != filepath.Join(out, "vinted-bug-bounty") {
		t.Errorf("program file landed at %s", paths.ProgramFile)
	}
	got, err := os.ReadFile(paths.ProgramFile)
	if err != nil {
		t.Fatalf("reading program.md: %v", err)
	}
	if string(got) != doc {
		t.Error("program.md does not match the rendered document")
	}
	if _, err := os.Stat(paths.RawJSONFile); err != nil {
		t.Errorf("raw JSON was not written: %v", err)
	}
}

func TestWriteRefusesTraversal(t *testing.T) {
	out := t.TempDir()
	for _, slug := range []string{"../escape", "..", ".", "a/b", "/abs", "a\\b", "Uppercase"} {
		if _, err := export.Write("x", nil, export.Options{OutputDir: out, Slug: slug}); err == nil {
			t.Errorf("Write accepted the unsafe slug %q", slug)
		}
	}
	entries, err := os.ReadDir(out)
	if err != nil {
		t.Fatalf("reading temp dir: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("a rejected slug still created %d entries", len(entries))
	}
}

// TestMarkdownLinksTargetsFromThePublicPage proves the Hacker API limitation is
// covered: the URI comes from the public page, keyed by target id.
func TestMarkdownLinksTargetsFromThePublicPage(t *testing.T) {
	bundle, base := collectFixture(t)
	info := &export.WebInfo{
		TargetURIs:       map[string]string{"t1": "https://news.example.com"},
		StatusLabel:      "In progress",
		StatusAt:         "2026-08-11T18:01:00Z",
		Rewarded:         ptrInt(21),
		AveragePayout:    "$757.35",
		ValidationWithin: "13 days",
	}
	doc := export.Markdown(bundle, base, info)

	for _, want := range []string{
		"[vinted.example](https://news.example.com)",
		"| Status | In progress (since 2026-08-11 18:01:00 UTC) |",
		"| Vulnerabilities rewarded | 21 |",
		"| Average payout | $757.35 (last 3 months) |",
		"| Validation within | 13 days |",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("markdown is missing %q", want)
		}
	}
}

func ptrInt(v int) *int { return &v }
