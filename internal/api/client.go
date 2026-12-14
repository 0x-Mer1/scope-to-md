package api

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Documented API bases. Tokens are scoped to one platform, so the base must
// match the platform the token was issued for.
const (
	BaseUS = "https://hacker-api.bugcrowd.com"
	BaseEU = "https://hacker-api.eu.bugcrowd.net"

	// EnvToken is the documented environment variable holding the Hacker API
	// token. Its value already carries the "Token " scheme.
	EnvToken    = "HACKER_API_TOKEN_US"
	EnvTokenAlt = "BUGCROWD_API_TOKEN"

	// EnvBaseURL overrides the API base URL.
	EnvBaseURL = "BUGCROWD_API_BASE_URL"

	// DefaultReadPerMinute is the documented read budget for one token.
	DefaultReadPerMinute = 60
)

// Config configures a Client.
type Config struct {
	// BaseURL is the API root, for example BaseUS. Required.
	BaseURL string
	// Token is the env value, used verbatim in the Authorization header.
	Token string
	// HTTPClient performs requests. Optional.
	HTTPClient *http.Client
	// Limiter spaces requests. Optional; one is created when nil.
	Limiter *Limiter
	// MaxAttempts bounds retries for rate limits, 5xx, and transport errors.
	MaxAttempts int
	// RequestTimeout bounds a single attempt, header to body.
	RequestTimeout time.Duration
}

// Client talks to the documented Bugcrowd Hacker API.
type Client struct {
	baseURL        string
	token          string
	http           *http.Client
	limiter        *Limiter
	maxAttempts    int
	requestTimeout time.Duration
}

// NewClient validates the configuration and returns a ready client.
func NewClient(cfg Config) (*Client, error) {
	base := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if base == "" {
		return nil, fmt.Errorf("API base URL is required")
	}
	if _, err := url.Parse(base); err != nil {
		return nil, fmt.Errorf("invalid API base URL: %w", err)
	}
	token := strings.TrimSpace(cfg.Token)
	if token == "" {
		return nil, fmt.Errorf("no API token: set %s to the token value from your Bugcrowd API credentials", EnvToken)
	}
	hc := cfg.HTTPClient
	if hc == nil {
		hc = &http.Client{
			Transport: &http.Transport{
				Proxy: http.ProxyFromEnvironment,
				DialContext: (&net.Dialer{
					Timeout:   15 * time.Second,
					KeepAlive: 30 * time.Second,
				}).DialContext,
				TLSClientConfig:     &tls.Config{MinVersion: tls.VersionTLS12},
				TLSHandshakeTimeout: 15 * time.Second,
				MaxIdleConns:        16,
				MaxIdleConnsPerHost: 8,
				IdleConnTimeout:     90 * time.Second,
			},
		}
	}
	limiter := cfg.Limiter
	if limiter == nil {
		limiter = NewLimiter(DefaultReadPerMinute)
	}
	maxAttempts := cfg.MaxAttempts
	if maxAttempts <= 0 {
		maxAttempts = 5
	}
	timeout := cfg.RequestTimeout
	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	return &Client{
		baseURL:        base,
		token:          token,
		http:           hc,
		limiter:        limiter,
		maxAttempts:    maxAttempts,
		requestTimeout: timeout,
	}, nil
}

// BaseURL is the API root this client talks to.
func (c *Client) BaseURL() string { return c.baseURL }

// GetJSON GETs rawurl and decodes the JSON body into out.
func (c *Client) GetJSON(ctx context.Context, rawurl string, out any) error {
	body, err := c.get(ctx, rawurl)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("decoding response from %s: %w", redactURL(rawurl), err)
	}
	return nil
}

// get performs a GET with throttling and retries and returns the raw body.
func (c *Client) get(ctx context.Context, rawurl string) ([]byte, error) {
	var lastErr error
	for attempt := 1; attempt <= c.maxAttempts; attempt++ {
		if err := c.limiter.Wait(ctx); err != nil {
			return nil, err
		}
		body, retryAfter, err := c.attempt(ctx, rawurl)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if !retryable(err) {
			return nil, err
		}
		if attempt == c.maxAttempts {
			break
		}
		delay := retryAfter
		if delay <= 0 {
			delay = Jitter(500*time.Millisecond, attempt, 20*time.Second)
		} else {
			// Never hammer a throttled endpoint, and keep a small margin.
			delay += 250 * time.Millisecond
			c.limiter.Pause(delay)
		}
		if err := SleepContext(ctx, delay); err != nil {
			return nil, err
		}
	}
	return nil, lastErr
}

// attempt performs one HTTP GET. retryAfter reports a documented Retry-After.
func (c *Client) attempt(ctx context.Context, rawurl string) ([]byte, time.Duration, error) {
	reqCtx, cancel := context.WithTimeout(ctx, c.requestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, rawurl, nil)
	if err != nil {
		return nil, 0, fmt.Errorf("building request for %s: %w", redactURL(rawurl), err)
	}
	// The documented header is "Authorization: Token <id>:<secret>" and the env
	// value already contains the "Token " scheme, so it is sent verbatim.
	req.Header.Set("Authorization", c.token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "scope-to-md/1.0")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return nil, 0, err
	}
	if resp.StatusCode >= 200 && resp.StatusCode <= 299 {
		return body, 0, nil
	}
	apiErr := newAPIError(resp, body)
	return nil, apiErr.RetryAfter, apiErr
}

// retryable reports whether the error is transient by the documented contract:
// rate limits, server faults, and transport failures.
func retryable(err error) bool {
	if err == nil {
		return false
	}
	if IsRateLimited(err) {
		return true
	}
	var apiErr *APIError
	if asAPIError(err, &apiErr) {
		return apiErr.Status >= 500
	}
	// Transport-level failures (DNS, TLS, timeouts) are worth another attempt.
	return true
}

// JoinURL resolves a documented link to an absolute URL. The API advertises
// absolute links; a relative one is resolved against the API base rather than
// failing, so a link is always followed instead of hardcoding a path.
func (c *Client) JoinURL(link, fallbackPath string) string {
	link = strings.TrimSpace(link)
	if link == "" {
		return c.baseURL + fallbackPath
	}
	ref, err := url.Parse(link)
	if err != nil {
		return c.baseURL + fallbackPath
	}
	if ref.IsAbs() {
		return ref.String()
	}
	base, err := url.Parse(c.baseURL + "/")
	if err != nil {
		return c.baseURL + fallbackPath
	}
	return base.ResolveReference(ref).String()
}

// redactURL drops query values that could carry credentials.
func redactURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	return u.Scheme + "://" + u.Host + u.Path
}
