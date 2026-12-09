package github

import (
	"fmt"
	"strings"
	"sync"
)

// Stage names a step of Collect, in the order they run.
type Stage string

const (
	StageUser          Stage = "user"
	StageContributions Stage = "contributions"
	StageMergedPRs     Stage = "merged PRs"
	StageRepos         Stage = "repos"
)

// Progress reports one step of Collect. A stage first arrives with Done=false,
// then with Done=true and a short Detail. StageRepos also sends one Done event
// per repository (Repo set), carrying Completed/Total.
type Progress struct {
	Stage     Stage
	Done      bool
	Detail    string
	Repo      string
	Private   bool
	Completed int
	Total     int
}

// progressFunc serializes callbacks so the receiver never sees concurrent calls.
type progressFunc struct {
	mu sync.Mutex
	fn func(Progress)
}

func newProgress(fn func(Progress)) *progressFunc { return &progressFunc{fn: fn} }

func (p *progressFunc) emit(ev Progress) {
	if p == nil || p.fn == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.fn(ev)
}

type count struct {
	n    int
	noun string
}

// countLabel joins non-zero counts as "5 PRs · 3 reviews".
func countLabel(counts ...count) string {
	var out []string
	for _, c := range counts {
		if c.n == 0 {
			continue
		}
		noun := c.noun
		if c.n != 1 {
			noun += "s"
		}
		out = append(out, fmt.Sprintf("%d %s", c.n, noun))
	}
	if len(out) == 0 {
		return "nothing"
	}
	return strings.Join(out, " · ")
}
