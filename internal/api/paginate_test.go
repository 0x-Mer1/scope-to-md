package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

// engagementListServer serves n engagements with the documented pagination
// envelope. failFirst makes the first page request fail once with 500.
func engagementListServer(t *testing.T, n int, failFirst *int32) *httptest.Server {
	t.Helper()
	all := make([]map[string]any, n)
	for i := 0; i < n; i++ {
		all[i] = map[string]any{
			"id":   fmt.Sprintf("00000000-0000-0000-0000-%012d", i),
			"type": "engagement",
			"attributes": map[string]any{
				"code": fmt.Sprintf("program-%03d", i),
				"name": fmt.Sprintf("Program %03d", i),
			},
		}
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/engagements", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Token test:secret" {
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(map[string]any{"errors": []map[string]any{{"status": "401", "code": "invalid_token", "detail": "bad token"}}})
			return
		}
		if failFirst != nil && atomic.CompareAndSwapInt32(failFirst, 0, 1) {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]any{"errors": []map[string]any{{"status": "500", "code": "internal_server_error", "detail": "boom"}}})
			return
		}
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		if limit <= 0 || limit > 100 {
			t.Errorf("limit must be 1..100, got %d", limit)
		}
		if offset < 0 || offset > len(all) {
			t.Errorf("offset out of range: %d", offset)
		}
		end := offset + limit
		if end > len(all) {
			end = len(all)
		}
		pageItems := all[offset:end]
		pageLimit := limit
		json.NewEncoder(w).Encode(map[string]any{
			"data": pageItems,
			"pagination": map[string]any{
				"offset":      offset,
				"limit":       pageLimit,
				"total_count": len(all),
				"has_more":    end < len(all),
			},
		})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func newTestClient(t *testing.T, base string, attempts int) *Client {
	t.Helper()
	c, err := NewClient(Config{
		BaseURL:        base,
		Token:          "Token test:secret",
		Limiter:        NewLimiter(0),
		MaxAttempts:    attempts,
		RequestTimeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return c
}

func TestPaginateCollectsEveryRecordWithoutLossOrDuplicates(t *testing.T) {
	for _, n := range []int{0, 1, 100, 101, 250, 505} {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			srv := engagementListServer(t, n, nil)
			c := newTestClient(t, srv.URL, 3)
			got, pag, err := c.Engagements(context.Background())
			if err != nil {
				t.Fatalf("Engagements: %v", err)
			}
			if len(got) != n {
				t.Fatalf("collected %d records, want %d", len(got), n)
			}
			if pag.TotalCount != n {
				t.Fatalf("total_count %d, want %d", pag.TotalCount, n)
			}
			seen := map[string]bool{}
			for _, e := range got {
				if seen[e.ID] {
					t.Fatalf("duplicate record %s", e.ID)
				}
				seen[e.ID] = true
			}
		})
	}
}

func TestPaginateRetriesFailedPageWithoutLosingRecords(t *testing.T) {
	var first int32
	srv := engagementListServer(t, 250, &first)
	c := newTestClient(t, srv.URL, 5)
	got, _, err := c.Engagements(context.Background())
	if err != nil {
		t.Fatalf("Engagements: %v", err)
	}
	if len(got) != 250 {
		t.Fatalf("collected %d records after a transient failure, want 250", len(got))
	}
}

func TestPaginateReportsCountMismatch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Claims 10 total but only ever returns one record with has_more=false.
		json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{{"id": "a", "type": "engagement"}},
			"pagination": map[string]any{
				"offset": 0, "limit": 100, "total_count": 10, "has_more": false,
			},
		})
	}))
	defer srv.Close()
	c := newTestClient(t, srv.URL, 2)
	if _, _, err := c.Engagements(context.Background()); err == nil {
		t.Fatal("expected a pagination mismatch error, got nil")
	}
}

func TestRetryAfterIsHonouredOn429(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&calls, 1) == 1 {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			// Documented plain-text body variant.
			fmt.Fprint(w, "Retry later")
			return
		}
		json.NewEncoder(w).Encode(map[string]any{
			"data":       []map[string]any{},
			"pagination": map[string]any{"offset": 0, "limit": 100, "total_count": 0, "has_more": false},
		})
	}))
	defer srv.Close()
	c := newTestClient(t, srv.URL, 3)
	start := time.Now()
	if _, _, err := c.Engagements(context.Background()); err != nil {
		t.Fatalf("Engagements: %v", err)
	}
	if elapsed := time.Since(start); elapsed < 900*time.Millisecond {
		t.Fatalf("retried after %s, expected to honour Retry-After of 1s", elapsed)
	}
	if n := atomic.LoadInt32(&calls); n != 2 {
		t.Fatalf("made %d requests, want 2", n)
	}
}

func TestAuthFailureIsNotRetried(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]any{"errors": []map[string]any{{"status": "401", "code": "invalid_token", "detail": "The token is invalid"}}})
	}))
	defer srv.Close()
	c := newTestClient(t, srv.URL, 5)
	_, _, err := c.Engagements(context.Background())
	if err == nil {
		t.Fatal("expected an authentication error")
	}
	if !IsUnauthorized(err) {
		t.Fatalf("expected IsUnauthorized, got %v", err)
	}
	if n := atomic.LoadInt32(&calls); n != 1 {
		t.Fatalf("made %d requests, want exactly 1 (401 must not be retried)", n)
	}
}

func TestClientRejectsMissingToken(t *testing.T) {
	if _, err := NewClient(Config{BaseURL: BaseUS}); err == nil {
		t.Fatal("expected an error when no token is configured")
	}
}

func TestParseRetryAfter(t *testing.T) {
	if got := parseRetryAfter("7"); got != 7*time.Second {
		t.Fatalf("got %v, want 7s", got)
	}
	if got := parseRetryAfter(""); got != 0 {
		t.Fatalf("got %v, want 0", got)
	}
	if got := parseRetryAfter("not-a-date"); got != 0 {
		t.Fatalf("got %v, want 0", got)
	}
}
