package export

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Paths describes where an export was written.
type Paths struct {
	Dir         string
	ProgramFile string
	RawJSONFile string
	Attachments string
}

// Options controls how an export is written to disk.
type Options struct {
	// OutputDir is the parent directory; the program subdirectory goes inside it.
	OutputDir string
	// Slug is the path-safe program directory name.
	Slug string
	// Force replaces an existing program directory.
	Force bool
	// RawJSON additionally writes the single JSON document.
	RawJSON bool
}

// Write creates <OutputDir>/<Slug>/program.md (and optionally raw.json).
//
// The slug is validated as a single path element so a crafted program name can
// never escape the output directory.
func Write(markdown string, raw []byte, opt Options) (Paths, error) {
	if err := validateSlug(opt.Slug); err != nil {
		return Paths{}, err
	}
	base, err := filepath.Abs(opt.OutputDir)
	if err != nil {
		return Paths{}, fmt.Errorf("resolving output directory: %w", err)
	}
	dir := filepath.Join(base, opt.Slug)
	// Defence in depth: the joined path must stay directly under the base.
	if filepath.Dir(dir) != filepath.Clean(base) {
		return Paths{}, fmt.Errorf("refusing to write outside the output directory: %q", dir)
	}
	if info, statErr := os.Stat(dir); statErr == nil && info.IsDir() {
		if !opt.Force {
			return Paths{}, fmt.Errorf("%s already exists; pass --force to replace it", dir)
		}
		if err := os.RemoveAll(dir); err != nil {
			return Paths{}, fmt.Errorf("clearing %s: %w", dir, err)
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return Paths{}, fmt.Errorf("creating %s: %w", dir, err)
	}
	paths := Paths{Dir: dir, ProgramFile: filepath.Join(dir, "program.md")}
	if err := os.WriteFile(paths.ProgramFile, []byte(markdown), 0o644); err != nil {
		return paths, fmt.Errorf("writing %s: %w", paths.ProgramFile, err)
	}
	if opt.RawJSON {
		paths.RawJSONFile = filepath.Join(dir, "program.json")
		if err := os.WriteFile(paths.RawJSONFile, append(raw, '\n'), 0o644); err != nil {
			return paths, fmt.Errorf("writing %s: %w", paths.RawJSONFile, err)
		}
	}
	return paths, nil
}

// validateSlug accepts one safe path element only.
func validateSlug(slug string) error {
	if slug == "" {
		return fmt.Errorf("empty program slug")
	}
	if slug == "." || slug == ".." {
		return fmt.Errorf("invalid program slug %q", slug)
	}
	if strings.ContainsAny(slug, "/\\") || strings.ContainsRune(slug, os.PathSeparator) {
		return fmt.Errorf("invalid program slug %q: path separators are not allowed", slug)
	}
	if filepath.Base(slug) != slug || filepath.IsAbs(slug) {
		return fmt.Errorf("invalid program slug %q", slug)
	}
	for _, r := range slug {
		ok := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.'
		if !ok {
			return fmt.Errorf("invalid program slug %q: only lowercase letters, digits, dashes, underscores and dots are allowed", slug)
		}
	}
	return nil
}
