package deps

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRequireGHMissing(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	err := RequireGH()
	if err == nil || !strings.Contains(err.Error(), "not in PATH") {
		t.Fatalf("err = %v", err)
	}
}

func TestRequireGHUnauthenticated(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "gh")
	body := "#!/bin/sh\necho 'You are not logged into any GitHub hosts.' >&2\nexit 1\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	err := RequireGH()
	if err == nil || !strings.Contains(err.Error(), "not authenticated") {
		t.Fatalf("err = %v", err)
	}
}

func TestRequireGHReady(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "gh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	if err := RequireGH(); err != nil {
		t.Fatal(err)
	}
}
