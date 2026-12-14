package export

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestWriteRefusesToOverwriteWithoutForce protects a re-run from silently
// replacing a previous export the user may still need.
func TestWriteRefusesToOverwriteWithoutForce(t *testing.T) {
	dir := t.TempDir()
	opt := Options{OutputDir: dir, Slug: "example-program"}
	if _, err := Write("# First\n", nil, opt); err != nil {
		t.Fatalf("first write: %v", err)
	}
	_, err := Write("# Second\n", nil, opt)
	if err == nil {
		t.Fatal("a second write without --force must fail")
	}
	if !strings.Contains(err.Error(), "--force") {
		t.Errorf("the error must tell the user about --force: %v", err)
	}
	body, readErr := os.ReadFile(filepath.Join(dir, opt.Slug, "program.md"))
	if readErr != nil {
		t.Fatalf("reading program.md: %v", readErr)
	}
	if string(body) != "# First\n" {
		t.Errorf("the original export was modified: %q", string(body))
	}
}

func TestWriteReplacesExistingDirectoryWithForce(t *testing.T) {
	dir := t.TempDir()
	opt := Options{OutputDir: dir, Slug: "example-program", Force: true}
	if _, err := Write("# First\n", nil, opt); err != nil {
		t.Fatalf("first write: %v", err)
	}
	stale := filepath.Join(dir, opt.Slug, "stale.txt")
	if err := os.WriteFile(stale, []byte("old"), 0o644); err != nil {
		t.Fatalf("seeding stale file: %v", err)
	}
	if _, err := Write("# Second\n", nil, opt); err != nil {
		t.Fatalf("forced write: %v", err)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Errorf("--force must clear the previous directory, stale.txt still exists")
	}
	body, err := os.ReadFile(filepath.Join(dir, opt.Slug, "program.md"))
	if err != nil {
		t.Fatalf("reading program.md: %v", err)
	}
	if string(body) != "# Second\n" {
		t.Errorf("program.md = %q, want the new content", string(body))
	}
}
