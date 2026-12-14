---
name: bugcrowd-scope
description: Turn any Bugcrowd program into one Markdown scope file — in-scope and out-of-scope targets with clickable URIs, per-group P1..P5 reward tables, VRT exclusions, the full testing instructions, statistics and status. Use this whenever the user names a Bugcrowd program or pastes a https://bugcrowd.com/engagements/... URL and wants its scope, targets, rewards, rules, or a reference to hunt against — even when they only say "what is in scope for X", "grab the scope of this program", "export this engagement", "get me the brief", or drop a program name with no further instruction. Also use it at the start of any Bugcrowd hunting session, before planning or submitting, because every later step (triage, severity, out-of-scope rebuttals) depends on the exact scope text. Not for HackerOne, Intigriti, YesWeHack or Immunefi programs.
license: MIT
---

# Bugcrowd scope to Markdown

Produce one accurate, self-contained scope document for a Bugcrowd engagement. The document is what a researcher actually reads while hunting: what is in scope, what pays what, what is excluded, and the customer's own rules verbatim.

Two paths exist. Prefer the tool when it is installed; fall back to the public endpoints when it is not. Both read only public data or the user's own token.

## Path A — the tool (preferred)

```bash
scope-to-md "Vinted Bug Bounty"                                  # by name
scope-to-md "https://bugcrowd.com/engagements/vinted-uab-mbb"    # by URL
scope-to-md "## Vinted Bug Bounty"                               # pasted Markdown
```

It writes `./<program-slug>/program.md` **into the directory you run it in** and prints a summary with counts. Useful flags: `-o DIR` elsewhere, `--raw-json` to also archive the raw API payloads (including every historical brief version), `--force` to replace an existing directory, `--region eu` for the EU platform.

If it is not installed, build it from this repository:

```bash
./install.sh              # builds with Go, falls back to dist/
```

If the tool refuses with an auth error, the token is missing or belongs to the other platform — do not guess, tell the user which environment variable is empty.

## Path B — no tool, no token

The public engagement page loads its data from JSON endpoints that answer without any credentials. This is how the target URIs are obtained at all: the official Hacker API scope endpoint publishes a target *name* but never its URI.

```bash
CODE=vinted-uab-mbb
BASE=https://bugcrowd.com/engagements/$CODE

# 1. which brief version is current?
curl -sL "$BASE/changelog.json" | jq -r '.changelogs[] | select(.changelogState=="Latest") | .id'
# 2. the brief + scope + engagement (the big one, ~28 KB)
curl -sL "$BASE/changelog/<version-id>.json" > brief.json
# 3. program statistics
curl -sL "$BASE/statistics"
# 4. announcements (only if the user wants them)
curl -sL "$BASE/announcements.json?preview=true"
```

Then read the shapes in [references/endpoints.md](references/endpoints.md) before extracting anything, so you do not invent field names.

## What the finished document must contain

1. **Program** — name, code, status with the timestamp it changed, testing period, and the public statistics (vulnerabilities rewarded, average payout, validation window).
2. **Scope**, grouped exactly as the program page groups targets. One reward table per target group (P1..P5, min and max), then the targets of that group with their real URI, type, and tags. Never repeat the reward range on every target — that is the difference between a readable table and a wall of numbers.
3. **VRT exclusions** — each rule, its VRT category ids, and whether it applies to all targets.
4. **Brief** — the description, ratings/rewards, targets overview and additional information, reproduced **once**. These instructions are identical for every target, so a second copy is noise.
5. **Attachments** — metadata only, because no documented download route exists.

Do not write the engagement UUID into a reader-facing document. Do not render announcement sections unless asked.

## Traps that produce a wrong scope

- **A target URI is not in the Hacker API.** `in_scope[].value` is documented as "Target name or URI" and is lossy: it is a hostname for `www.example.com` but a display name for `News Vinted`. The URI only exists on the public page JSON (`scope[].targets[].uri`). If you build the document from the API alone, those links are missing and the user will notice.
- **VRT Adjustments are not an API section.** A table like "No Rate Limiting on Form — Login: P5" lives inside the brief text (`targetsOverview`) as HTML. If a program has one and your output does not, you dropped part of the brief. Check with: `grep -c "VRT Adjustments" program.md`.
- **Paused programs return `REDACTED`** for target names, descriptions, group names and reasons. Say so instead of writing "REDACTED" as if it were data.
- **Headings from customers arrive without a space** (`##Scope and Rewards`), which Markdown renders as literal text. Normalise to `## Scope and Rewards` and keep the level below your own sections.
- **A name can match several programs.** Never pick one. List the candidates with code and id, and ask which.
- **The API list endpoint returns only `in_progress`/`in_progress_paused`** engagements, so a completed or private program looks like "no access" rather than "does not exist". Word the failure that way.

## Verify before you hand it over

```bash
F=./<slug>/program.md
grep -c '^## ' "$F"                        # the numbered sections, once each
grep -c '^#{1,6}[^ #]' "$F"                # must be 0: no unrendered headings
grep -oE '\[[^]]+\]\(https?://[^)]+\)' "$F" | wc -l   # target links exist
grep -c "$(printf 'Issues already')" "$F"   # 1, not one per brief version
```

Cross-check the target count in the document against the count printed by the tool, and spot-check one out-of-scope entry and one reward figure against the public page. Report which sections were unavailable and why, rather than leaving a silent gap.
