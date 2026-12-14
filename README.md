# scope-to-md

Turn any Bugcrowd program into one readable Markdown scope file: in-scope and
out-of-scope targets with their real URIs, per-group reward tables, VRT
exclusions, the testing instructions verbatim, and the program statistics.

```bash
scope-to-md "Vinted Bug Bounty"
scope-to-md "https://bugcrowd.com/engagements/vinted-uab-mbb"
scope-to-md "## Vinted Bug Bounty"     # pasted straight off the page
```

```
[+] Resolving program...
[+] Fetching the engagement list...
[+] Found 505 engagements (505 records, 6 pages)
[+] Matched Vinted Bug Bounty (vinted-uab-mbb) by exact code
[+] Fetching scope, brief, and announcements...
[+] Reading the public engagement page...
[+] Public page: 16 target URIs, 1 statistics
[+] Export completed

Vinted Bug Bounty
  In-scope targets : 16
  Out-of-scope     : 0
  VRT exclusions   : 0
  Attachments      : 0
  Output           : /home/you/vinted-bug-bounty/program.md
```

## Install

```bash
./install.sh                  # build and install
./install.sh --prefix ~/.local
./install.sh --from-binary    # no Go toolchain needed
./update.sh                   # rebuild and swap, keeping a .bak
```

The installer builds from source when Go is available, otherwise installs
`dist/scope-to-md`, then warns if the target is not on `PATH` or no token is
exported in the current shell.

## Two data sources, on purpose

| Source | Provides |
|---|---|
| Hacker API (token) | the brief as Markdown, every historical version, VRT exclusions, scope entries with groups and rewards |
| Public engagement page (no auth) | each target's **URI**, the program statistics, the status timestamp |

The Hacker API scope endpoint documents `value` as "Target name or URI" and is
lossy: it returns `www.example.com` for one target and `News Vinted` for another.
Only the page publishes the URI, so both are read. The page data is optional: if
it cannot be fetched the export still succeeds, targets keep their names, and the
failure is recorded under export notes. Use `--public-page=false` for an
API-only export.

## Output

One file, `./<program-slug>/program.md` in the directory you ran it in:

1. Program information: status with its timestamp, testing period, statistics
2. Scope: targets grouped by target group, one P1..P5 reward table per group,
   then that group's targets with links; out-of-scope entries below
3. VRT exclusions
4. The published brief, once — the instructions apply to every target
5. Attachment metadata, because no documented download route exists

Headings inside the customer's text are normalised and pushed below the
document's own sections, so they render instead of showing literal hashes. The
engagement UUID is never written into the document.

With `--raw-json` a second file, `program.json`, archives the raw payloads,
including every historical brief version when `--brief-versions` is left on.

## Options

| Flag | Meaning |
|---|---|
| `-o, --output DIR` | directory for the export (default: the current working directory) |
| `--raw-json` | also write `program.json` with the raw payloads |
| `--force` | replace an existing program directory |
| `--quiet` | only errors and the final summary |
| `--region NAME` | API platform, `us` (default) or `eu` |
| `--api-base URL` | override the API base URL (advanced) |
| `--brief-versions` | archive every brief version in `program.json` (default true) |
| `--public-page` | read the public page for target URIs and statistics (default true) |

## Authentication

```bash
export HACKER_API_TOKEN_US="Token <id>:<secret>"
```

The value is used exactly as issued, including the leading `Token`. It is never
printed, stored, or requested interactively. Tokens are scoped to one platform: a
US token fails against the EU base with `401 invalid_token`. `BUGCROWD_API_TOKEN`
is accepted as a fallback. `BUGCROWD_API_BASE_URL` is honoured when neither
`--api-base` nor `--region` is given.

## Behaviour

- **Pagination.** Every list is walked with `limit=100` and increasing `offset`
  while `has_more` is true, deduplicated by id, and the collected count is
  checked against `total_count`. A page that fails is retried, never skipped.
- **Rate limits.** Requests are paced to the documented 60 reads/minute; `429`
  respects `Retry-After`; `401`/`403` are never retried; `5xx` and transport
  errors back off exponentially up to five attempts.
- **Timeouts and cancellation.** Every request has a deadline; Ctrl+C exits 130.
- **Read-only.** Only the documented read operations are used.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | export completed |
| 1 | unexpected error |
| 2 | bad usage |
| 3 | authentication failed |
| 4 | program could not be resolved |
| 130 | cancelled |

## The skill

`skills/bugcrowd-scope/` is an agent skill that teaches the same workflow,
including the credential-free path through the public JSON endpoints. Install it
where your agent looks for skills:

```bash
mkdir -p ~/.dsh/skills && cp -r skills/bugcrowd-scope ~/.dsh/skills/
```

## Layout

```
cmd/scope-to-md/    main
internal/api/       HTTP client, auth, limiter, retry, pagination, typed responses
internal/program/   input parsing, matching, slug, collection
internal/web/       public engagement page reader (URIs, statistics, status)
internal/export/    Markdown and JSON rendering, path-safe writing
internal/cli/       flags, progress, exit codes
skills/             the bugcrowd-scope agent skill
```

## Licence

MIT. See [LICENSE](LICENSE).
