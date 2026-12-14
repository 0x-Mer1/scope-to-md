package cli

import (
	"fmt"
	"io"
)

const usageText = `scope-to-md - export Bugcrowd Hacker API data for one program

USAGE
  scope-to-md [options] <program>

  <program> is any of:
    "Vinted Bug Bounty"                                  a program name
    vinted-uab-mbb                                       an engagement code
    https://bugcrowd.com/engagements/vinted-uab-mbb      the public engagement URL
    ## Vinted Bug Bounty                                 pasted Markdown (formatting is stripped)

  A name must match one program. If it matches several, scope-to-md prints the
  candidates and stops instead of guessing; re-run with one of them.

OPTIONS
  -o, --output DIR    directory that holds the export (default: the current
                      working directory)
      --raw-json      also write the single JSON document program.json
      --force         replace an existing program directory
                      (without it, an existing directory is left
                      untouched and the run stops)
      --quiet         only print errors and the final summary
      --region NAME   API platform: us (default) or eu
      --api-base URL  override the API base URL (advanced)
      --brief-versions
                      archive every published brief version in program.json;
                      needs --raw-json (default: true)
      --public-page   also read the public engagement page, which is the only
                      source of a target URI and of the program statistics
                      (default: true)
  -h, --help          show this help

OUTPUT
  <output>/<program>/program.md is written with these sections:
    1. Program information, status, testing period and statistics
    2. Scope: targets grouped by target group, each group with its own
       P1..P5 reward table, then its targets
    3. VRT exclusions
    4. Brief: the published instructions, once (they apply to every target)
    5. Attachments (metadata; the API documents no download route)
  program.json is added only with --raw-json; it also archives every brief
  version when --brief-versions is left on.
  Headings inside published brief text are normalised and kept below these
  numbered sections, so they render instead of showing literal hashes.

AUTHENTICATION
  Set the Hacker API token in the HACKER_API_TOKEN_US environment variable, for
  example:

    export HACKER_API_TOKEN_US="Token <id>:<secret>"

  The value is used exactly as issued, including the leading "Token". It is
  never printed, stored, or requested interactively. Tokens are scoped to one
  platform: a US token does not work against the EU base URL. BUGCROWD_API_TOKEN
  is accepted as a fallback when HACKER_API_TOKEN_US is unset.

EXAMPLES
  scope-to-md "Vinted Bug Bounty"
  scope-to-md https://bugcrowd.com/engagements/vinted-uab-mbb -o reports
  scope-to-md vinted-uab-mbb --raw-json --force
  scope-to-md "Vinted Bug Bounty" --region eu

NOTES
  Every request is rate limited to the documented 60 reads per minute, honours
  Retry-After on HTTP 429, and retries transient failures with exponential
  backoff. List endpoints are paginated automatically (limit=100) and the
  collected record count is verified against the API's total_count. Ctrl+C
  cancels cleanly.

EXIT CODES
  0 export completed      1 unexpected error       2 bad usage
  3 authentication failed 4 program not resolved   130 cancelled
`

func usage(w io.Writer) {
	fmt.Fprint(w, usageText)
}
