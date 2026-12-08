package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultPathUsesEnv(t *testing.T) {
	t.Setenv(EnvConfigPath, "/tmp/custom-gh-recap.yaml")
	p, err := DefaultPath()
	if err != nil {
		t.Fatal(err)
	}
	if p != "/tmp/custom-gh-recap.yaml" {
		t.Fatalf("got %q", p)
	}
}

func TestInitWritesCurrentDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "gh-recap", "config.yaml")

	got, replaced, err := Init(path, false)
	if err != nil {
		t.Fatal(err)
	}
	if got != path || replaced {
		t.Fatalf("Init = %q replaced=%v", got, replaced)
	}
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	body := string(text)
	for _, want := range []string{
		"public: false",
		"user: \"@me\"",
		"include_files: false",
		"style: receipt",
		"theme: light",
		"outdir: \"\"",
		"format: png",
		"short: false",
		"# Only public repositories",
		"# Comma-separated styles: code, receipt, terminal.",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("template missing %q", want)
		}
	}
	for _, stale := range []string{"poster-out", "tokyo-night", "max_repos", "width:"} {
		if strings.Contains(body, stale) {
			t.Errorf("template still mentions %q", stale)
		}
	}

	if _, _, err := Init(path, false); err == nil || !strings.Contains(err.Error(), "--overwrite") {
		t.Fatalf("existing file err = %v", err)
	}
	if _, replaced, err := Init(path, true); err != nil || !replaced {
		t.Fatalf("overwrite = replaced %v, err %v", replaced, err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Public || cfg.User != "@me" || cfg.Poster.Style != "receipt" || cfg.Poster.Theme != "light" || cfg.Poster.Format != "png" {
		t.Fatalf("loaded defaults: %+v", cfg)
	}
}

func TestLoadMissingDefaultIsEmpty(t *testing.T) {
	t.Setenv(EnvConfigPath, filepath.Join(t.TempDir(), "missing.yaml"))
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if cfg != (File{}) {
		t.Fatalf("missing default should be empty, got %+v", cfg)
	}
}

func TestLoadExplicitMissingErrors(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "nope.yaml")); err == nil {
		t.Fatal("explicit missing config should fail")
	}
}
