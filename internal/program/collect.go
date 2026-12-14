package program

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"

	"scope-to-md/internal/api"
)

// Bundle is everything the documented API returned for one program, plus the
// honest record of what could not be retrieved.
type Bundle struct {
	Engagement   api.Engagement
	Scope        *api.Scope
	CurrentBrief *api.Brief
	// BriefVersions is the published version index, newest first as returned.
	BriefVersions []api.BriefVersion
	// Briefs holds the full content of each version, keyed by version ID.
	Briefs map[string]api.Brief
	// MissingVersions lists version IDs whose content could not be fetched.
	MissingVersions []string
	// Notes records every unobtainable section with the documented reason.
	Notes []string
	// FetchedAt is when the export ran.
	FetchedAt string
}

// Options controls collection behaviour.
type Options struct {
	// FetchBriefVersions fetches the body of every published version.
	FetchBriefVersions bool
	// MaxBriefWorkers bounds concurrent brief-version requests. The limiter in
	// the client keeps the documented rate budget, so this only controls queueing.
	MaxBriefWorkers int
}

// Collect fetches the program data. Scope, announcements, and the current brief
// are requested first because they are the most important; a missing optional
// section becomes a note instead of failing the whole export, while a missing
// engagement is fatal.
func Collect(ctx context.Context, c *api.Client, e api.Engagement, opt Options) (*Bundle, error) {
	if opt.MaxBriefWorkers <= 0 {
		opt.MaxBriefWorkers = 4
	}
	b := &Bundle{
		Engagement: e,
		Briefs:     map[string]api.Brief{},
	}

	if scope, err := c.Scope(ctx, e.Links.Scope, e.ID); err != nil {
		if note, fatal := sectionError("scope", err); fatal {
			return nil, err
		} else {
			b.Notes = append(b.Notes, note)
		}
	} else {
		b.Scope = &scope
	}

	if brief, err := c.Brief(ctx, e.Links.Brief, e.ID, ""); err != nil {
		if note, fatal := sectionError("current brief", err); fatal {
			return nil, err
		} else {
			b.Notes = append(b.Notes, note)
		}
	} else {
		b.CurrentBrief = &brief
		b.Briefs[brief.VersionID] = brief
	}

	// The Markdown export renders the current brief only, so the version index
	// and every historical body are fetched only when they will be archived.
	if opt.FetchBriefVersions {
		if versions, _, err := c.BriefVersions(ctx, e.Links.BriefVersions, e.ID); err != nil {
			if note, fatal := sectionError("brief versions", err); fatal {
				return nil, err
			} else {
				b.Notes = append(b.Notes, note)
			}
		} else {
			b.BriefVersions = versions
			if len(versions) > 0 {
				b.fetchVersions(ctx, c, opt.MaxBriefWorkers)
			}
		}
	}
	return b, nil
}

// fetchVersions retrieves the full body of every version not already loaded.
func (b *Bundle) fetchVersions(ctx context.Context, c *api.Client, workers int) {
	type job struct{ id string }
	type result struct {
		id    string
		brief api.Brief
		err   error
	}
	var pending []string
	for _, v := range b.BriefVersions {
		if _, ok := b.Briefs[v.ID]; ok {
			continue
		}
		pending = append(pending, v.ID)
	}
	if len(pending) == 0 {
		return
	}
	jobs := make(chan job)
	results := make(chan result, len(pending))
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				brief, err := c.Brief(ctx, b.Engagement.Links.Brief, b.Engagement.ID, j.id)
				results <- result{id: j.id, brief: brief, err: err}
			}
		}()
	}
	go func() {
		defer close(jobs)
		for _, id := range pending {
			select {
			case <-ctx.Done():
				return
			case jobs <- job{id: id}:
			}
		}
	}()
	go func() {
		wg.Wait()
		close(results)
	}()
	failed := map[string]string{}
	for r := range results {
		if r.err != nil {
			failed[r.id] = r.err.Error()
			continue
		}
		b.Briefs[r.id] = r.brief
	}
	if len(failed) > 0 {
		ids := make([]string, 0, len(failed))
		for id := range failed {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		for _, id := range ids {
			b.MissingVersions = append(b.MissingVersions, id)
		}
		b.Notes = append(b.Notes, fmt.Sprintf("%d brief version(s) could not be retrieved: %v", len(failed), ids))
	}
}

// sectionError decides whether a section failure is fatal. Only an
// authentication failure aborts the export: everything else is recorded so the
// user still receives the sections that are available.
func sectionError(section string, err error) (note string, fatal bool) {
	if err == nil {
		return "", false
	}
	if api.IsUnauthorized(err) || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return "", true
	}
	code := api.ErrorCode(err)
	switch {
	case code == "scope_not_published":
		return "Scope is not published for this engagement (scope_not_published).", false
	case code == "brief_not_published":
		return "The brief is not published for this engagement (brief_not_published).", false
	case api.IsForbidden(err):
		return fmt.Sprintf("Access to the %s section was denied by the API: %v", section, err), false
	case api.IsNotFound(err):
		return fmt.Sprintf("The %s section was not found for this engagement: %v", section, err), false
	}
	return fmt.Sprintf("The %s section could not be retrieved: %v", section, err), false
}
