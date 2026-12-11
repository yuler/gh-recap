package deps

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRequireAuthMissing(t *testing.T) {
	t.Setenv("GH_TOKEN", "")
	t.Setenv("GITHUB_TOKEN", "")
	t.Setenv("PATH", t.TempDir())
	err := RequireAuth()
	if err == nil || !strings.Contains(err.Error(), "not in PATH") {
		t.Fatalf("err = %v", err)
	}
}

func TestRequireAuthUnauthenticated(t *testing.T) {
	t.Setenv("GH_TOKEN", "")
	t.Setenv("GITHUB_TOKEN", "")
	dir := t.TempDir()
	script := filepath.Join(dir, "gh")
	body := "#!/bin/sh\necho 'You are not logged into any GitHub hosts.' >&2\nexit 1\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	err := RequireAuth()
	if err == nil || !strings.Contains(err.Error(), "not authenticated") {
		t.Fatalf("err = %v", err)
	}
}

func TestRequireAuthReady(t *testing.T) {
	t.Setenv("GH_TOKEN", "")
	t.Setenv("GITHUB_TOKEN", "")
	dir := t.TempDir()
	script := filepath.Join(dir, "gh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	if err := RequireAuth(); err != nil {
		t.Fatal(err)
	}
}

func TestRequireAuthEnvTokenSkipsGH(t *testing.T) {
	for _, envKey := range []string{"GH_TOKEN", "GITHUB_TOKEN"} {
		t.Run(envKey, func(t *testing.T) {
			t.Setenv("GH_TOKEN", "")
			t.Setenv("GITHUB_TOKEN", "")
			t.Setenv("PATH", t.TempDir())
			t.Setenv(envKey, "ghp_test_token")
			if err := RequireAuth(); err != nil {
				t.Fatalf("RequireAuth with %s: %v", envKey, err)
			}
		})
	}
}
