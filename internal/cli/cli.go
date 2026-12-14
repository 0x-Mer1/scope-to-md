// Package cli implements the scope-to-md command line.
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"scope-to-md/internal/api"
	"scope-to-md/internal/export"
	"scope-to-md/internal/program"
	"scope-to-md/internal/web"
)

// Exit codes are stable so the tool can be used from scripts.
const (
	ExitOK       = 0
	ExitError    = 1
	ExitUsage    = 2
	ExitAuth     = 3
	ExitResolve  = 4
	ExitCanceled = 130
)

// options are the parsed command-line flags.
type options struct {
	output     string
	rawJSON    bool
	force      bool
	quiet      bool
	region     string
	apiBase    string
	versions   bool
	publicPage bool
	help       bool
	reference  []string
}

// Run executes the CLI and returns its exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	opt, err := parse(args, stderr)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			usage(stdout)
			return ExitOK
		}
		fmt.Fprintf(stderr, "scope-to-md: %v\n\n", err)
		usage(stderr)
		return ExitUsage
	}
	if opt.help {
		usage(stdout)
		return ExitOK
	}
	if len(opt.reference) == 0 {
		fmt.Fprintln(stderr, "scope-to-md: a Bugcrowd program name, code, or URL is required")
		fmt.Fprintln(stderr)
		usage(stderr)
		return ExitUsage
	}

	log := newLogger(stderr, opt.quiet)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	ref := strings.Join(opt.reference, " ")
	in, err := program.ParseInput(ref)
	if err != nil {
		log.errorf("%v", err)
		return ExitUsage
	}

	base, err := resolveBase(opt)
	if err != nil {
		log.errorf("%v", err)
		return ExitUsage
	}

	token := tokenFromEnv()
	client, err := api.NewClient(api.Config{BaseURL: base, Token: token})
	if err != nil {
		log.errorf("%v", err)
		return ExitAuth
	}

	log.progress("Resolving program...")
	match, err := resolve(ctx, client, in, log)
	if err != nil {
		return reportResolveError(err, log, stdout)
	}
	log.printf("[+] Matched %s (%s) by %s %s", match.Engagement.DisplayName(),
		match.Engagement.Attributes.Code, match.Kind, match.Field)

	bundle, err := collect(ctx, client, match.Engagement, opt, log)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			log.errorf("Cancelled.")
			return ExitCanceled
		}
		if api.IsUnauthorized(err) {
			log.errorf("Authentication failed: %v", err)
			log.errorf("Check that %s holds a current token and that it belongs to the %s platform.", api.EnvToken, strings.ToUpper(baseRegionName(base)))
			return ExitAuth
		}
		log.errorf("Export failed: %v", err)
		return ExitError
	}

	bundle.FetchedAt = time.Now().UTC().Format(time.RFC3339)

	var page *export.WebInfo
	if opt.publicPage {
		log.progress("Reading the public engagement page...")
		page = readPublicPage(ctx, match.Engagement.Attributes.Code, log, bundle)
	}

	markdown := export.Markdown(bundle, base, page)
	var raw []byte
	if opt.rawJSON {
		if raw, err = export.RawJSON(bundle, base); err != nil {
			log.errorf("Rendering JSON: %v", err)
			return ExitError
		}
	}
	paths, err := export.Write(markdown, raw, export.Options{
		OutputDir: opt.output,
		Slug:      program.Slug(match.Engagement),
		Force:     opt.force,
		RawJSON:   opt.rawJSON,
	})
	if err != nil {
		log.errorf("%v", err)
		return ExitError
	}

	log.printf("[+] Export completed")
	printSummary(stdout, bundle, paths, opt)
	return ExitOK
}

// resolve lists engagements once and matches the input against them.
func resolve(ctx context.Context, c *api.Client, in program.Input, log *logger) (program.Match, error) {
	log.progress("Fetching the engagement list...")
	engagements, pag, err := c.Engagements(ctx)
	if err != nil {
		return program.Match{}, err
	}
	if pag.TotalCount > 0 {
		log.printf("[+] Found %d engagements (%d records, %d pages)", len(engagements), pag.TotalCount, pagesFor(pag.TotalCount))
	}
	return program.Resolve(in, engagements)
}

func collect(ctx context.Context, c *api.Client, e api.Engagement, opt options, log *logger) (*program.Bundle, error) {
	log.progress("Fetching scope, brief, and announcements...")
	return program.Collect(ctx, c, e, program.Options{
		// Historical bodies are archived, not rendered, so they are only
		// fetched when they will actually be written to program.json.
		FetchBriefVersions: opt.rawJSON && opt.versions,
	})
}

func reportResolveError(err error, log *logger, stdout io.Writer) int {
	var ambiguous *program.AmbiguousError
	if errors.As(err, &ambiguous) {
		fmt.Fprintf(stdout, "The reference %q matched more than one program.\n", ambiguous.Input)
		fmt.Fprintf(stdout, "Re-run with one of these names, codes, or URLs:\n\n")
		printCandidates(stdout, ambiguous.Candidates)
		fmt.Fprintf(stdout, "\nOr pass the engagement URL, for example https://bugcrowd.com/engagements/%s\n",
			firstCode(ambiguous.Candidates))
		return ExitResolve
	}
	var missing *program.NotFoundError
	if errors.As(err, &missing) {
		if missing.Access {
			fmt.Fprintf(stdout, "The authenticated account cannot access %q.\n", missing.Input)
			fmt.Fprintf(stdout, "The program may be private, invite-only, or not offered on this API platform.\n")
		} else {
			fmt.Fprintf(stdout, "No Bugcrowd program matched %q.\n", missing.Input)
			fmt.Fprintf(stdout, "Check the spelling, or pass the program's engagement URL.\n")
		}
		return ExitResolve
	}
	if api.IsUnauthorized(err) {
		log.errorf("Authentication failed: %v", err)
		return ExitAuth
	}
	log.errorf("%v", err)
	return ExitError
}

func printCandidates(w io.Writer, list []api.Engagement) {
	fmt.Fprintf(w, "  %-48s %-28s %s\n", "NAME", "CODE", "ID")
	for _, e := range list {
		fmt.Fprintf(w, "  %-48s %-28s %s\n", truncate(e.DisplayName(), 48), truncate(e.Attributes.Code, 28), e.ID)
	}
}

func printSummary(w io.Writer, b *program.Bundle, paths export.Paths, opt options) {
	c := export.CountsOf(b)
	fmt.Fprintf(w, "\n%s\n", b.Engagement.DisplayName())
	fmt.Fprintf(w, "  In-scope targets : %d\n", c.InScope)
	fmt.Fprintf(w, "  Out-of-scope     : %d\n", c.OutOfScope)
	fmt.Fprintf(w, "  VRT exclusions   : %d\n", c.VRTExclusions)
	if c.BriefVersions > 0 {
		fmt.Fprintf(w, "  Brief versions   : %d (archived in program.json)\n", c.BriefVersions)
	}
	if opt.rawJSON && c.BriefBodies > 0 {
		fmt.Fprintf(w, "  Brief bodies     : %d (in program.json)\n", c.BriefBodies)
	}
	fmt.Fprintf(w, "  Attachments      : %d\n", c.Resources)
	fmt.Fprintf(w, "  Output           : %s\n", paths.ProgramFile)
	if paths.RawJSONFile != "" {
		fmt.Fprintf(w, "  Raw JSON         : %s\n", paths.RawJSONFile)
	}
	if len(b.Notes) > 0 || len(b.MissingVersions) > 0 {
		fmt.Fprintf(w, "\nNot obtainable:\n")
		for _, n := range b.Notes {
			fmt.Fprintf(w, "  - %s\n", n)
		}
		for _, id := range b.MissingVersions {
			fmt.Fprintf(w, "  - brief version %s content\n", id)
		}
	}
	if c.Resources > 0 {
		fmt.Fprintf(w, "\nAttachments are metadata only: the Hacker API documents no file download route.\n")
	}
	fmt.Fprintf(w, "\nLast fetched: %s\n", b.FetchedAt)
}

func parse(args []string, stderr io.Writer) (options, error) {
	var opt options
	fs := flag.NewFlagSet("scope-to-md", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {}
	fs.StringVar(&opt.output, "o", ".", "")
	fs.StringVar(&opt.output, "output", ".", "")
	fs.BoolVar(&opt.rawJSON, "raw-json", false, "")
	fs.BoolVar(&opt.force, "force", false, "")
	fs.BoolVar(&opt.quiet, "quiet", false, "")
	fs.StringVar(&opt.region, "region", "us", "")
	fs.StringVar(&opt.apiBase, "api-base", "", "")
	fs.BoolVar(&opt.versions, "brief-versions", true, "")
	fs.BoolVar(&opt.publicPage, "public-page", true, "")
	fs.BoolVar(&opt.help, "help", false, "")
	fs.BoolVar(&opt.help, "h", false, "")

	// Split flags from the positionals so a pasted Markdown reference with
	// spaces survives without quoting.
	var flags []string
	var positional []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--":
			positional = append(positional, args[i+1:]...)
			i = len(args)
		case strings.HasPrefix(a, "-") && a != "-":
			flags = append(flags, a)
			// A flag that needs a value consumes the following argument.
			if !strings.Contains(a, "=") && takesValue(a) && i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
		default:
			positional = append(positional, a)
		}
	}
	if err := fs.Parse(flags); err != nil {
		return opt, err
	}
	opt.reference = positional
	return opt, nil
}

func takesValue(flagName string) bool {
	name := strings.TrimLeft(flagName, "-")
	switch name {
	case "o", "output", "region", "api-base":
		return true
	}
	return false
}

func resolveBase(opt options) (string, error) {
	if opt.apiBase != "" {
		return strings.TrimRight(opt.apiBase, "/"), nil
	}
	if env := os.Getenv(api.EnvBaseURL); env != "" {
		return strings.TrimRight(env, "/"), nil
	}
	switch strings.ToLower(strings.TrimSpace(opt.region)) {
	case "", "us", "usa":
		return api.BaseUS, nil
	case "eu", "europe":
		return api.BaseEU, nil
	}
	return "", fmt.Errorf("unknown region %q: use us or eu", opt.region)
}

func baseRegionName(base string) string {
	if strings.Contains(base, ".eu.") {
		return "eu"
	}
	return "us"
}

// tokenFromEnv reads the token from the environment. It is never printed.
func tokenFromEnv() string {
	if v := strings.TrimSpace(os.Getenv(api.EnvToken)); v != "" {
		return v
	}
	return strings.TrimSpace(os.Getenv(api.EnvTokenAlt))
}

func firstCode(list []api.Engagement) string {
	if len(list) == 0 {
		return "<code>"
	}
	return list[0].Attributes.Code
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	if n <= 1 {
		return s[:n]
	}
	return s[:n-1] + "\u2026"
}

func pagesFor(total int) int {
	if total <= 0 {
		return 0
	}
	return (total + api.PageSize - 1) / api.PageSize
}

// readPublicPage reads the JSON the public engagement page loads. It is an
// optional enrichment: the Hacker API has no target URIs or statistics, and a
// failure here only becomes a note, never a failed export.
func readPublicPage(ctx context.Context, code string, log *logger, b *program.Bundle) *export.WebInfo {
	info := web.New(web.Config{}).Fetch(ctx, code)
	for _, note := range info.Notes {
		log.printf("[-] %s", note)
		b.Notes = append(b.Notes, note)
	}
	page := &export.WebInfo{
		TargetURIs:       info.TargetURIs,
		StatusLabel:      info.StatusLabel,
		StatusAt:         info.StatusAt,
		AveragePayout:    "",
		ValidationWithin: "",
	}
	if info.Statistics != nil {
		n := info.Statistics.RewardedVulnerabilities
		page.Rewarded = &n
		page.AveragePayout = info.Statistics.AveragePayout
		page.ValidationWithin = info.Statistics.ValidationWithin
	}
	log.printf("[+] Public page: %d target URIs, %d statistics", len(info.TargetURIs), boolToInt(info.Statistics != nil))
	return page
}

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
