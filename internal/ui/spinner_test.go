package ui

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestSpinnerSilentWhenDisabled(t *testing.T) {
	t.Setenv("GH_SPINNER_DISABLED", "1")
	t.Setenv("GH_FORCE_TTY", "1")

	var buf bytes.Buffer
	s := &Spinner{
		out:    &buf,
		msg:    "Fetching activity",
		frames: []string{"⠋"},
		delay:  time.Millisecond,
	}
	s.Start()
	s.Stop()
	if buf.Len() != 0 {
		t.Fatalf("expected no output when spinner disabled, got %q", buf.String())
	}
}

func TestSpinnerStopBeforeStart(t *testing.T) {
	s := NewSpinner("Fetching activity")
	s.Stop() // must not panic or hang
}

func TestSpinnerSpinsAndPulsesWhenForced(t *testing.T) {
	t.Setenv("GH_SPINNER_DISABLED", "")
	t.Setenv("GH_FORCE_TTY", "1")

	var buf bytes.Buffer
	s := &Spinner{
		out:    &buf,
		msg:    "Fetching activity",
		frames: []string{"⠋", "⠙"},
		delay:  5 * time.Millisecond,
	}
	s.Start()
	time.Sleep(40 * time.Millisecond)
	s.Stop()

	out := buf.String()
	if !strings.Contains(out, "Fetching activity") {
		t.Fatalf("expected status message, got %q", out)
	}
	if strings.Contains(out, "...") || strings.Contains(out, "Fetching activity.") {
		t.Fatalf("expected no trailing dots, got %q", out)
	}
	if !strings.Contains(out, "⠋") && !strings.Contains(out, "⠙") {
		t.Fatalf("expected spinner frames, got %q", out)
	}
	if !strings.Contains(out, ansiCyan) || !strings.Contains(out, ansiDim) {
		t.Fatalf("expected cyan pulse (bright + dim), got %q", out)
	}
}
