package main

import (
	"bytes"
	"io"
	"os"
	"testing"
)

func TestVersionFlag(t *testing.T) {
	Version = "v9.9.9"
	t.Cleanup(func() { Version = "dev" })

	stdout := captureStdout(t, func() {
		if err := run([]string{"--version"}); err != nil {
			t.Fatalf("run(--version): %v", err)
		}
	})
	if got, want := stdout, "gh-recap v9.9.9\n"; got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}

	stdout = captureStdout(t, func() {
		if err := run([]string{"-V"}); err != nil {
			t.Fatalf("run(-V): %v", err)
		}
	})
	if got, want := stdout, "gh-recap v9.9.9\n"; got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	os.Stdout = w
	defer func() { os.Stdout = old }()

	fn()

	_ = w.Close()
	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		t.Fatalf("read stdout: %v", err)
	}
	_ = r.Close()
	return buf.String()
}
