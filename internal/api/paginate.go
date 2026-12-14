package api

import (
	"context"
	"fmt"
)

// PageSize is the documented maximum for every list endpoint (limit 1..100).
const PageSize = 100

// PageFetcher fetches one page of a documented list endpoint.
type PageFetcher[T any] func(ctx context.Context, offset, limit int) (*Page[T], error)

// KeyFunc returns a stable identity for one record, used to deduplicate pages.
type KeyFunc[T any] func(T) string

// Paginate walks a documented list endpoint until the API reports no more
// pages. It requests PageSize records per page, deduplicates by key, never
// skips a page, and cross-checks the collected count against total_count.
func Paginate[T any](ctx context.Context, fetch PageFetcher[T], key KeyFunc[T]) ([]T, Pagination, error) {
	var (
		out     []T
		seen    = map[string]struct{}{}
		total   int
		lastPag Pagination
		offset  int
	)
	for page := 1; ; page++ {
		if err := ctx.Err(); err != nil {
			return nil, lastPag, err
		}
		res, err := fetch(ctx, offset, PageSize)
		if err != nil {
			return nil, lastPag, fmt.Errorf("fetching page %d (offset %d): %w", page, offset, err)
		}
		if res == nil {
			return nil, lastPag, fmt.Errorf("fetching page %d (offset %d): empty response", page, offset)
		}
		lastPag = res.Pagination
		total = res.Pagination.TotalCount

		added := 0
		for _, item := range res.Data {
			k := key(item)
			if k != "" {
				if _, dup := seen[k]; dup {
					continue
				}
				seen[k] = struct{}{}
			}
			out = append(out, item)
			added++
		}

		if !res.Pagination.HasMore {
			break
		}
		if len(res.Data) == 0 {
			return nil, lastPag, fmt.Errorf("page %d at offset %d reported has_more with no records; refusing to loop", page, offset)
		}
		if added == 0 && page > 1 {
			// A page that adds nothing new means the endpoint ignored offset.
			return out, lastPag, fmt.Errorf("page %d at offset %d repeated previous records; refusing to loop", page, offset)
		}
		offset += len(res.Data)
		if total > 0 && offset >= total {
			break
		}
	}

	if total > 0 && len(out) != total {
		return out, lastPag, fmt.Errorf("pagination mismatch: API reports %d records, collected %d", total, len(out))
	}
	return out, lastPag, nil
}
