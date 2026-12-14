package cli_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"scope-to-md/internal/api"
	"scope-to-md/internal/cli"
)

const (
	cliID   = "587bcf67-4ba8-44d3-bfd9-831a7b7a7a93"
	cliCode = "vinted-uab-mbb"
	cliVer  = "fc3310d2-8533-461e-9c92-5dd38dbf3d04"
)

// cliServer is the smallest complete program the real CLI can export.
func cliServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()

	mux.HandleFunc("/v1/engagements", func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Token test:secret" {
			w.WriteHeader(401)
			json.NewEncoder(w).Encode(map[string]any{"errors": []map[string]any{
				{"status": "401", "code": "invalid_token", "detail": "bad token"},
			}})
			return
		}
		json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{{
				"id": cliID, "type": "engagement",
				"attributes": map[string]any{"code": cliCode, "name": "Vinted Bug Bounty", "state": "in_progress"},
				"links": map[string]any{
					"self":           "/v1/engagements/" + cliID,
					"scope":          "/v1/engagements/" + cliID + "/scope",
					"brief":          "/v1/engagements/" + cliID + "/brief",
					"brief_versions": "/v1/engagements/" + cliID + "/brief/versions",
					"announcements":  "/v1/engagements/" + cliID + "/announcements",
				},
			}},
			"pagination": map[string]any{"offset": 0, "limit": 100, "total_count": 1, "has_more": false},
		})
	})

	mux.HandleFunc("/v1/engagements/"+cliID+"/scope", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{
			"engagement_id": cliID, "vrt_version": "1.19.1",
			"in_scope":     []map[string]any{{"id": "t1", "type": "website", "value": "vinted.example"}},
			"out_of_scope": []map[string]any{},
		})
	})

	mux.HandleFunc("/v1/engagements/"+cliID+"/brief", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{
			"engagement_id": cliID, "version_id": cliVer,
			"name": "Vinted Bug Bounty", "description": "Brief body text.",
		})
	})

	mux.HandleFunc("/v1/engagements/"+cliID+"/brief/versions", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{
			"data":       []map[string]any{{"id": cliVer, "published_at": "2026-11-13T10:41:12Z", "latest": true}},
			"pagination": map[string]any{"offset": 0, "limit": 25, "total_count": 1, "has_more": false},
		})
	})

	mux.HandleFunc("/v1/engagements/"+cliID+"/announcements", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{
			"data":       []map[string]any{},
			"pagination": map[string]any{"offset": 0, "limit": 20, "total_count": 0, "has_more": false},
		})
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request to %s", r.URL.Path)
		w.WriteHeader(404)
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func setupEnv(t *testing.T, srv *httptest.Server) {
	t.Helper()
	t.Setenv(api.EnvBaseURL, srv.URL)
	t.Setenv(api.EnvToken, "Token test:secret")
	t.Setenv(api.EnvTokenAlt, "")
}

func run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	// Tests must never reach the network, so the public-page enrichment is off.
	a := append([]string{"--public-page=false"}, args...)
	code := cli.Run(a, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestRunHelpSucceedsWithoutToken(t *testing.T) {
	t.Setenv(api.EnvToken, "")
	t.Setenv(api.EnvTokenAlt, "")
	code, out, _ := run(t, "--help")
	if code != cli.ExitOK {
		t.Fatalf("exit = %d, want %d", code, cli.ExitOK)
	}
	for _, want := range []string{"USAGE", "--raw-json", "-o, --output", "HACKER_API_TOKEN_US", "bugcrowd.com/engagements/"} {
		if !strings.Contains(out, want) {
			t.Errorf("--help is missing %q", want)
		}
	}
}

func TestRunRequiresAReference(t *testing.T) {
	code, _, errOut := run(t)
	if code != cli.ExitUsage {
		t.Fatalf("exit = %d, want %d", code, cli.ExitUsage)
	}
	if !strings.Contains(errOut, "required") {
		t.Errorf("stderr = %q", errOut)
	}
}

func TestRunExportsProgramFromMarkdownHeading(t *testing.T) {
	srv := cliServer(t)
	setupEnv(t, srv)
	out := t.TempDir()

	// Two positionals, exactly as a pasted "## Vinted Bug Bounty" arrives.
	code, stdout, stderr := run(t, "-o", out, "##", "Vinted", "Bug", "Bounty")
	if code != cli.ExitOK {
		t.Fatalf("exit = %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	file := filepath.Join(out, "vinted-bug-bounty", "program.md")
	body, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("reading %s: %v", file, err)
	}
	// The document is reader-facing only: no export banner, no version index.
	for _, want := range []string{"# Vinted Bug Bounty", "vinted.example", "Brief body text."} {
		if !strings.Contains(string(body), want) {
			t.Errorf("program.md is missing %q", want)
		}
	}
	if strings.Contains(string(body), "Last fetched:") || strings.Contains(string(body), "Brief versions") {
		t.Error("program.md still carries the export banner or the version index")
	}
	if !strings.Contains(stdout, "In-scope targets : 1") {
		t.Errorf("summary missing counts:\n%s", stdout)
	}
	if strings.Contains(stdout, "test:secret") || strings.Contains(stderr, "test:secret") {
		t.Fatal("the token leaked into the output")
	}
}

func TestRunWritesRawJSONOnRequest(t *testing.T) {
	srv := cliServer(t)
	setupEnv(t, srv)
	out := t.TempDir()
	code, _, stderr := run(t, "-o", out, "--raw-json", "https://bugcrowd.com/engagements/"+cliCode)
	if code != cli.ExitOK {
		t.Fatalf("exit = %d, stderr:\n%s", code, stderr)
	}
	raw, err := os.ReadFile(filepath.Join(out, "vinted-bug-bounty", "program.json"))
	if err != nil {
		t.Fatalf("reading raw json: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("raw json is invalid: %v", err)
	}
	if doc["api_base"] != srv.URL {
		t.Errorf("api_base = %v, want %s", doc["api_base"], srv.URL)
	}
}

func TestRunFailsWithAuthExitCode(t *testing.T) {
	srv := cliServer(t)
	t.Setenv(api.EnvBaseURL, srv.URL)
	t.Setenv(api.EnvToken, "Token wrong:value")
	t.Setenv(api.EnvTokenAlt, "")
	code, _, errOut := run(t, "-o", t.TempDir(), "Vinted Bug Bounty")
	if code != cli.ExitAuth {
		t.Fatalf("exit = %d, want %d\nstderr:\n%s", code, cli.ExitAuth, errOut)
	}
	if strings.Contains(errOut, "wrong:value") {
		t.Fatal("the token leaked into the error output")
	}
}

func TestRunRejectsMissingToken(t *testing.T) {
	t.Setenv(api.EnvToken, "")
	t.Setenv(api.EnvTokenAlt, "")
	code, _, errOut := run(t, "-o", t.TempDir(), "Vinted Bug Bounty")
	if code != cli.ExitAuth {
		t.Fatalf("exit = %d, want %d", code, cli.ExitAuth)
	}
	if !strings.Contains(errOut, api.EnvToken) {
		t.Errorf("stderr must name the missing environment variable:\n%s", errOut)
	}
}

func TestRunRefusesUnknownRegionBeforeAnyRequest(t *testing.T) {
	t.Setenv(api.EnvToken, "Token test:secret")
	code, _, errOut := run(t, "--region", "mars", "Vinted Bug Bounty")
	if code != cli.ExitUsage {
		t.Fatalf("exit = %d, want %d", code, cli.ExitUsage)
	}
	if !strings.Contains(errOut, "unknown region") {
		t.Errorf("stderr = %q", errOut)
	}
}
