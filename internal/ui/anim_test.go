package ui

import (
	"bytes"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yuler/gh-recap/internal/github"
)

// syncBuf lets the animation goroutine and the test share a buffer.
type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuf) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

func testAnim(out *syncBuf, w, h int) *Anim {
	a := NewAnim()
	a.out = out
	a.delay = 0
	a.tick = 2 * time.Millisecond
	a.color = false
	a.size = func() (int, int) { return w, h }
	return a
}

func TestAnimSilentWhenDisabled(t *testing.T) {
	t.Setenv("GH_SPINNER_DISABLED", "1")
	t.Setenv("GH_FORCE_TTY", "1")
	var out, msgs syncBuf
	a := testAnim(&out, 100, 40)
	a.Start()
	a.Println(&msgs, "gh-recap: warning: x")
	a.Stop()
	if out.String() != "" {
		t.Fatalf("expected no animation output, got %q", out.String())
	}
	if msgs.String() != "gh-recap: warning: x\n" {
		t.Fatalf("message should be written directly, got %q", msgs.String())
	}
}

func TestAnimStopBeforeStart(t *testing.T) {
	NewAnim().Stop() // must not panic or hang
}

func TestAnimDrawsLogAndFlushesMessagesOnStop(t *testing.T) {
	t.Setenv("GH_SPINNER_DISABLED", "")
	t.Setenv("GH_FORCE_TTY", "1")
	var out, stdout syncBuf
	a := testAnim(&out, 100, 40)
	a.Start()
	a.FetchProgress(github.Progress{Stage: github.StageContributions, Done: true, Detail: "42 commits"})
	a.FetchProgress(github.Progress{Stage: github.StageRepos, Total: 2})
	a.FetchProgress(github.Progress{Stage: github.StageRepos, Done: true, Repo: "acme/secret", Private: true, Completed: 1, Total: 2, Detail: "1 PR"})
	a.Println(&stdout, "✓ Poster saved to a.png")
	a.Println(&stdout, "✓ Poster saved to b.png")
	time.Sleep(30 * time.Millisecond)
	if stdout.String() != "" {
		t.Fatalf("messages must wait for Stop while animating, got %q", stdout.String())
	}
	a.Stop()

	drawn := out.String()
	for _, want := range []string{"/\\_/\\", "contributions  ✓ 42 commits", "repos 1/2", "🔒 private repo", "✓ Poster saved to a.png"} {
		if !strings.Contains(drawn, want) {
			t.Errorf("frame missing %q", want)
		}
	}
	if strings.Contains(drawn, "acme/secret") {
		t.Error("private repo name leaked into the animation")
	}
	if !strings.HasSuffix(drawn, "\033[J"+cursorShow) {
		t.Errorf("expected the frame to be erased on Stop, tail %q", drawn[max(0, len(drawn)-20):])
	}
	if got := stdout.String(); got != "✓ Poster saved to a.png\n✓ Poster saved to b.png\n" {
		t.Fatalf("messages flushed out of order or missing: %q", got)
	}
}

func TestAnimFallsBackToOneLineWhenNarrow(t *testing.T) {
	t.Setenv("GH_SPINNER_DISABLED", "")
	t.Setenv("GH_FORCE_TTY", "1")
	var out syncBuf
	a := testAnim(&out, 40, 40)
	a.Start()
	time.Sleep(20 * time.Millisecond)
	a.Stop()
	drawn := out.String()
	if strings.Contains(drawn, "/\\_/\\") {
		t.Fatal("narrow terminal should not draw the cat")
	}
	if !strings.Contains(drawn, "fetching user") {
		t.Fatalf("expected one-line status, got %q", drawn)
	}
}

func TestPosterSceneKeepsArtHeight(t *testing.T) {
	now := time.Now()
	fs := newFetchScene(now)
	ps := newPosterScene(now)
	ps.next(1, 2, "receipt · light", now)
	f := frameCtx{frame: 3, now: now.Add(time.Second)}
	if len(fs.art(f)) > artHeight || len(ps.art(f)) != artHeight {
		t.Fatalf("scenes must fit artHeight=%d: fetch %d, poster %d", artHeight, len(fs.art(f)), len(ps.art(f)))
	}
}
