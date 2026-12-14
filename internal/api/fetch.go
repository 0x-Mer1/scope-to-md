package api

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// EngagementPath is the documented single-engagement path.
func EngagementPath(id string) string { return "/v1/engagements/" + url.PathEscape(id) }

// ListEngagements returns the first page of the documented engagement list.
func (c *Client) ListEngagements(ctx context.Context, offset, limit int) (*Page[Engagement], error) {
	q := url.Values{}
	q.Set("offset", strconv.Itoa(offset))
	q.Set("limit", strconv.Itoa(limit))
	var page Page[Engagement]
	if err := c.GetJSON(ctx, c.baseURL+"/v1/engagements?"+q.Encode(), &page); err != nil {
		return nil, err
	}
	return &page, nil
}

// Engagements returns every engagement visible to the token.
func (c *Client) Engagements(ctx context.Context) ([]Engagement, Pagination, error) {
	return Paginate(ctx, func(ctx context.Context, offset, limit int) (*Page[Engagement], error) {
		return c.ListEngagements(ctx, offset, limit)
	}, func(e Engagement) string { return e.ID })
}

// Engagement fetches one engagement by ID.
func (c *Client) Engagement(ctx context.Context, id string) (Engagement, error) {
	var env itemEnvelope[Engagement]
	if err := c.GetJSON(ctx, c.baseURL+EngagementPath(id), &env); err != nil {
		return Engagement{}, err
	}
	return env.Data, nil
}

// Scope fetches the published scope. The documented response is a bare object.
func (c *Client) Scope(ctx context.Context, link, id string) (Scope, error) {
	var scope Scope
	if err := c.GetJSON(ctx, c.JoinURL(link, EngagementPath(id)+"/scope"), &scope); err != nil {
		return Scope{}, err
	}
	return scope, nil
}

// Brief fetches one brief version, or the current brief when versionID is empty.
func (c *Client) Brief(ctx context.Context, link, id, versionID string) (Brief, error) {
	target := link
	if versionID != "" {
		u, err := url.Parse(c.JoinURL(link, EngagementPath(id)+"/brief"))
		if err != nil {
			return Brief{}, fmt.Errorf("invalid brief URL: %w", err)
		}
		q := u.Query()
		q.Set("version_id", versionID)
		u.RawQuery = q.Encode()
		target = u.String()
	}
	var brief Brief
	if err := c.GetJSON(ctx, c.JoinURL(target, EngagementPath(id)+"/brief"), &brief); err != nil {
		return Brief{}, err
	}
	return brief, nil
}

// BriefVersions returns every published brief version.
func (c *Client) BriefVersions(ctx context.Context, link, id string) ([]BriefVersion, Pagination, error) {
	base := c.JoinURL(link, EngagementPath(id)+"/brief/versions")
	return Paginate(ctx, func(ctx context.Context, offset, limit int) (*Page[BriefVersion], error) {
		page, err := c.briefVersionsPage(ctx, base, offset, limit)
		return page, err
	}, func(v BriefVersion) string { return v.ID })
}

func (c *Client) briefVersionsPage(ctx context.Context, base string, offset, limit int) (*Page[BriefVersion], error) {
	u, err := url.Parse(base)
	if err != nil {
		return nil, fmt.Errorf("invalid brief versions URL: %w", err)
	}
	q := u.Query()
	q.Set("offset", strconv.Itoa(offset))
	q.Set("limit", strconv.Itoa(limit))
	u.RawQuery = q.Encode()
	var page Page[BriefVersion]
	if err := c.GetJSON(ctx, u.String(), &page); err != nil {
		return nil, err
	}
	return &page, nil
}
