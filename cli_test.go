package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVersionSubcommand(t *testing.T) {
	Version = "v2.0.0"
	t.Cleanup(func() { Version = "dev" })

	stdout := captureStdout(t, func() {
		if err := run([]string{"version"}); err != nil {
			t.Fatalf("run(version): %v", err)
		}
	})
	if got, want := stdout, "gh-recap v2.0.0\n"; got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
}

func TestConfigSubcommands(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.yaml")

	stdout := captureStdout(t, func() {
		if err := run([]string{"config", "path", "--config", cfgPath}); err != nil {
			t.Fatalf("run(config path): %v", err)
		}
	})
	if got, want := strings.TrimSpace(stdout), cfgPath; got != want {
		t.Fatalf("config path = %q, want %q", got, want)
	}

	if err := run([]string{"config", "init", "--config", cfgPath}); err != nil {
		t.Fatalf("run(config init): %v", err)
	}
	if _, err := os.Stat(cfgPath); err != nil {
		t.Fatalf("expected config file at %s: %v", cfgPath, err)
	}

	if err := run([]string{"config", "init", "--config", cfgPath}); err == nil {
		t.Fatalf("expected error when config already exists without --overwrite")
	}

	if err := run([]string{"config", "init", "--config", cfgPath, "--overwrite"}); err != nil {
		t.Fatalf("run(config init --overwrite): %v", err)
	}
}

func TestCompletionSubcommandAndFlagCompletions(t *testing.T) {
	stdout := captureStdout(t, func() {
		if err := run([]string{"completion", "zsh"}); err != nil {
			t.Fatalf("run(completion zsh): %v", err)
		}
	})
	if !strings.Contains(stdout, "#compdef gh-recap") {
		t.Fatalf("unexpected zsh completion output: %q", stdout[:min(len(stdout), 120)])
	}

	// Verify dynamic flag completions registered on poster subcommand.
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"__complete", "poster", "--style", ""}, "receipt"},
		{[]string{"__complete", "poster", "--theme", ""}, "dark"},
		{[]string{"__complete", "poster", "--format", ""}, "svg"},
	}
	for _, tc := range cases {
		out := captureStdout(t, func() {
			if err := run(tc.args); err != nil {
				t.Fatalf("run(%v): %v", tc.args, err)
			}
		})
		if !strings.Contains(out, tc.want) {
			t.Errorf("run(%v) = %q, want substring %q", tc.args, out, tc.want)
		}
	}
}

func TestSkillStatusSubcommand(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	stdout := captureStdout(t, func() {
		if err := run([]string{"skill", "status"}); err != nil {
			t.Fatalf("run(skill status): %v", err)
		}
	})
	for _, want := range []string{
		"TARGET LOCATION",
		"~/.agents/skills/gh-recap",
		"~/.gemini/config/skills/gh-recap",
		"~/.claude/skills/gh-recap",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("skill status output missing %q:\n%s", want, stdout)
		}
	}
}

func TestLegacyFlagsRemoved(t *testing.T) {
	for _, args := range [][]string{
		{"--poster"},
		{"--poster-style", "code"},
		{"--config-init"},
	} {
		if err := run(args); err == nil {
			t.Errorf("expected error for removed legacy flag %v", args)
		}
	}
}
