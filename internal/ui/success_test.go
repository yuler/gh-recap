package ui

import (
	"bytes"
	"strings"
	"testing"
)

func TestFormatPosterSaved(t *testing.T) {
	plain := FormatPosterSaved("gh-recap-2026-12-07.png", "receipt", "light", "png", false)
	if plain != "✓ Poster saved to gh-recap-2026-12-07.png (receipt · light · png)\n" {
		t.Fatalf("plain: %q", plain)
	}
	colored := FormatPosterSaved("gh-recap-2026-12-07-code-dark.png", "code", "dark", "png", true)
	for _, want := range []string{"\033[32m✓", "\033[1mgh-recap-2026-12-07-code-dark.png", "\033[36mcode", "\033[34mdark", "png"} {
		if !strings.Contains(colored, want) {
			t.Fatalf("colored missing %q:\n%s", want, colored)
		}
	}
}

func TestOKPlainWriter(t *testing.T) {
	var b bytes.Buffer
	OK(&b, "Wrote config to /tmp/config.yaml")
	if b.String() != "✓ Wrote config to /tmp/config.yaml\n" {
		t.Fatalf("tip: %q", b.String())
	}
}

func TestPosterSavedPlainWriter(t *testing.T) {
	var b bytes.Buffer
	PosterSaved(&b, "out.png", "terminal", "light", "svg")
	if strings.Contains(b.String(), "\033[") {
		t.Fatalf("non-stdout writer should stay plain: %q", b.String())
	}
	if !strings.Contains(b.String(), "✓ Poster saved to out.png (terminal · light · svg)") {
		t.Fatalf("tip: %q", b.String())
	}
}
