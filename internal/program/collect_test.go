package program

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"scope-to-md/internal/api"
)

const (
	collectID = "587bcf67-4ba8-44d3-bfd9-831a7b7a7a93"
	goodVer   = "aaaaaaaa-1111-4222-8333-444444444444"
	badVer    = "bbbbbbbb-1111-4222-8333-444444444444"
)

func engagementWithLinks() api.Engagement {
	name := "Vinted Bug Bounty"
	code := "vinted-uab-mbb"
	id := collectID
	return api.Engagement{
		ID:         id,
		Type:       "engagement",
		Attributes: api.EngagementAttributes{Code: code, Name: &name},
		Links: api.Links{
			Self:          "/v1/engagements/" + id,
			Scope:         "/v1/engagements/" + id + "/scope",
			Brief:         "/v1/engagements/" + id + "/brief",
			BriefVersions: "/v1/engagements/" + id + "/brief/versions",
			Announcements: "/v1/engagements/" + id + "/announcements",
		},
	}
}

// collectServer serves one scope, one current brief, one announcement, and a
// version list whose second entry cannot be fetched.
func collectServer(t *testing.T, scopeCode string) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()

	mux.HandleFunc("/v1/engagements/"+collectID+"/scope", func(w http.ResponseWriter, r *http.Request) {
		if scopeCode != "" {
			w.WriteHeader(404)
			json.NewEncoder(w).Encode(map[string]any{"errors": []map[string]any{
				{"status": "404", "code": scopeCode, "detail": "not published"},
			}})
			return
		}
		json.NewEncoder(w).Encode(map[string]any{
			"engagement_id": collectID, "vrt_version": "1.19.1",
			"in_scope":     []map[string]any{{"id": "t1", "type": "website", "value": "vinted.example"}},
			"out_of_scope": []map[string]any{},
		})
	})

	mux.HandleFunc("/v1/engagements/"+collectID+"/brief", func(w http.ResponseWriter, r *http.Request) {
		v := r.URL.Query().Get("version_id")
		if v == badVer {
			w.WriteHeader(404)
			json.NewEncoder(w).Encode(map[string]any{"errors": []map[string]any{
				{"status": "404", "code": "brief_version_not_found", "detail": "gone"},
			}})
			return
		}
		id := goodVer
		if v != "" {
			id = v
		}
		json.NewEncoder(w).Encode(map[string]any{
			"engagement_id": collectID, "version_id": id,
			"name": "Vinted Bug Bounty", "description": "Full brief body.",
		})
	})

	mux.HandleFunc("/v1/engagements/"+collectID+"/brief/versions", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{"id": goodVer, "published_at": "2026-11-13T10:41:12Z", "latest": true},
				{"id": badVer, "published_at": "2026-01-01T00:00:00Z", "latest": false},
			},
			"pagination": map[string]any{"offset": 0, "limit": 25, "total_count": 2, "has_more": false},
		})
	})

	mux.HandleFunc("/v1/engagements/"+collectID+"/announcements", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{{
				"id": "a1", "type": "announcement",
				"attributes": map[string]any{"title": "Public now", "body": "Body.", "published_at": "2026-11-01T12:00:00Z"},
			}},
			"pagination": map[string]any{"offset": 0, "limit": 20, "total_count": 1, "has_more": false},
		})
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func newCollectClient(t *testing.T, srv *httptest.Server) *api.Client {
	t.Helper()
	c, err := api.NewClient(api.Config{BaseURL: srv.URL, Token: "Token t:s", Limiter: api.NewLimiter(0)})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return c
}

func TestCollectStoresEveryBriefBody(t *testing.T) {
	srv := collectServer(t, "")
	c := newCollectClient(t, srv)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	b, err := Collect(ctx, c, engagementWithLinks(), Options{FetchBriefVersions: true})
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}
	if b.Scope == nil || len(b.Scope.InScope) != 1 {
		t.Fatalf("scope not collected: %+v", b.Scope)
	}
	if b.CurrentBrief == nil || b.CurrentBrief.VersionID != goodVer {
		t.Fatalf("current brief not collected: %+v", b.CurrentBrief)
	}
	if _, ok := b.Briefs[goodVer]; !ok {
		t.Error("the current brief body was not indexed by version id")
	}
	if len(b.BriefVersions) != 2 {
		t.Errorf("brief versions = %d, want 2", len(b.BriefVersions))
	}
}

func TestCollectRecordsUnavailableBriefVersionWithoutFailing(t *testing.T) {
	srv := collectServer(t, "")
	c := newCollectClient(t, srv)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	b, err := Collect(ctx, c, engagementWithLinks(), Options{FetchBriefVersions: true})
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}
	if len(b.MissingVersions) != 1 || b.MissingVersions[0] != badVer {
		t.Fatalf("MissingVersions = %v, want [%s]", b.MissingVersions, badVer)
	}
	var noted bool
	for _, n := range b.Notes {
		if len(n) > 0 {
			noted = true
		}
	}
	if !noted {
		t.Error("a missing brief version must be recorded as an export note")
	}
}

func TestCollectNotesUnpublishedScope(t *testing.T) {
	srv := collectServer(t, "scope_not_published")
	c := newCollectClient(t, srv)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	b, err := Collect(ctx, c, engagementWithLinks(), Options{FetchBriefVersions: false})
	if err != nil {
		t.Fatalf("Collect must not fail on an unpublished scope: %v", err)
	}
	if b.Scope != nil {
		t.Errorf("scope = %+v, want nil", b.Scope)
	}
	if len(b.Notes) == 0 {
		t.Error("an unpublished scope must be recorded as an export note")
	}
}
