package web

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// DefaultBase is the public Bugcrowd site.
const DefaultBase = "https://bugcrowd.com"

// Config configures the public-page client.
type Config struct {
	BaseURL string
	Timeout time.Duration
}

// Client reads the JSON the public engagement page itself loads.
type Client struct {
	base string
	http *http.Client
}

// New builds a public-page client.
func New(cfg Config) *Client {
	base := strings.TrimRight(cfg.BaseURL, "/")
	if base == "" {
		base = DefaultBase
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	return &Client{base: base, http: &http.Client{Timeout: timeout}}
}

// Info is the extra data the public page provides.
type Info struct {
	TargetURIs    map[string]string
	StatusLabel   string
	StatusAt      string
	LatestVersion string
	Statistics    *Statistics
	Notes         []string
}

// Fetch reads the public changelog and statistics for an engagement code.
// Every failure is recorded in Notes: this data is an optional enrichment.
func (c *Client) Fetch(ctx context.Context, code string) *Info {
	info := &Info{TargetURIs: map[string]string{}}
	if code == "" {
		info.Notes = append(info.Notes, "No engagement code was known, so the public page was not read.")
		return info
	}

	var list ChangelogList
	if err := c.getJSON(ctx, code, "changelog.json", &list); err != nil {
		info.Notes = append(info.Notes, fmt.Sprintf("The public brief history could not be read: %v", err))
		return info
	}
	version := ""
	for _, ref := range list.Changelogs {
		if strings.EqualFold(ref.ChangelogState, "Latest") {
			version = ref.ID
			break
		}
	}
	if version == "" && len(list.Changelogs) > 0 {
		version = list.Changelogs[0].ID
	}
	if version == "" {
		info.Notes = append(info.Notes, "The public page lists no brief version.")
		return info
	}
	info.LatestVersion = version

	var cl Changelog
	if err := c.getJSON(ctx, code, "changelog/"+version+".json", &cl); err != nil {
		info.Notes = append(info.Notes, fmt.Sprintf("The public brief could not be read: %v", err))
		return info
	}
	info.StatusLabel = cl.StatusLabel
	info.StatusAt = cl.LastTransitionAt
	for _, g := range cl.Data.Scope {
		for _, t := range g.Targets {
			if t.ID != "" && t.URI != "" {
				info.TargetURIs[t.ID] = t.URI
			}
		}
	}

	var stats Statistics
	if err := c.getJSON(ctx, code, "statistics", &stats); err != nil {
		info.Notes = append(info.Notes, fmt.Sprintf("The public statistics could not be read: %v", err))
	} else {
		info.Statistics = &stats
	}
	return info
}

// getJSON reads one public endpoint of the engagement page.
func (c *Client) getJSON(ctx context.Context, code, path string, out any) error {
	url := c.base + "/engagements/" + code + "/" + path
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Referer", c.base+"/engagements/"+code)
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; scope-to-md)")
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s returned HTTP %d", path, resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("%s did not return the expected JSON: %w", path, err)
	}
	return nil
}
