package cli

import (
	"fmt"
	"io"
)

// logger writes progress lines to stderr so stdout stays a clean summary.
type logger struct {
	w     io.Writer
	quiet bool
}

func newLogger(w io.Writer, quiet bool) *logger {
	return &logger{w: w, quiet: quiet}
}

// progress prints a "[+] ..." step line.
func (l *logger) progress(format string, args ...any) {
	if l == nil || l.quiet {
		return
	}
	fmt.Fprintf(l.w, "[+] "+format+"\n", args...)
}

// printf prints a line unless quiet is set.
func (l *logger) printf(format string, args ...any) {
	if l == nil || l.quiet {
		return
	}
	fmt.Fprintf(l.w, format+"\n", args...)
}

// errorf always prints, even when quiet.
func (l *logger) errorf(format string, args ...any) {
	if l == nil {
		return
	}
	fmt.Fprintf(l.w, "scope-to-md: "+format+"\n", args...)
}
