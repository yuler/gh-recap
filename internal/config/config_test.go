package config

import (
	"os"
	"path/filepath"
	"strconv"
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
		"mask_private: false",
		"user: \"@me\"",
		"include_files: false",
		"style: receipt",
		"theme: light",
		"outdir: \"\"",
		"format: png",
		"short: false",
		"timezone: " + strconv.Quote(SystemTimezone()),
		"# Only public repositories",
		"# Comma-separated styles: code, receipt, terminal, or all.",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("template missing %q", want)
		}
	}
	for _, stale := range []string{"tokyo-night", "max_repos", "width:", "--outdir"} {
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
	if cfg.Timezone != SystemTimezone() {
		t.Fatalf("timezone = %q, want system %q", cfg.Timezone, SystemTimezone())
	}
}

func TestLoadLocation(t *testing.T) {
	loc, name, err := LoadLocation("")
	if err != nil {
		t.Fatal(err)
	}
	if name != SystemTimezone() || loc.String() != name {
		t.Fatalf("empty timezone = %s (%s), want %s", name, loc, SystemTimezone())
	}
	if _, _, err := LoadLocation("Not/AZone"); err == nil {
		t.Fatal("unknown timezone should fail")
	}
	loc, name, err = LoadLocation("UTC")
	if err != nil || name != "UTC" || loc.String() != "UTC" {
		t.Fatalf("UTC = %s %v", name, err)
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
