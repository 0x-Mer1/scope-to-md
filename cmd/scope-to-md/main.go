// Command scope-to-md exports every piece of Bugcrowd Hacker API data for one
// program into a single Markdown document.
package main

import (
	"os"

	"scope-to-md/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
