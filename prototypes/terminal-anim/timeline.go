// PROTOTYPE — fake event timeline standing in for Collector progress + poster export.
package main

import (
	"fmt"
	"time"
)

// State is everything a variant may draw for one frame.
type State struct {
	Phase    string // "fetch" | "poster"
	Stage    string // current stage label
	Log      []string
	Catches  int // events completed in this phase (drives "caught a fish")
	SinceEvt time.Duration
	Elapsed  time.Duration
	Done     bool
	Frame    int

	ReposDone, ReposTotal int

	PosterIdx, PosterTotal int     // 1-based current poster
	PosterName             string  // "receipt · light"
	PrintProgress          float64 // 0..1 within current poster

	Above []string // permanent lines printed above the animation
}

type event struct {
	at    time.Duration
	apply func(*State)
}

type timeline struct {
	events []event
	end    time.Duration
}

func (tl timeline) loop() time.Duration { return tl.end + 2500*time.Millisecond }

func (tl timeline) at(t time.Duration) State {
	st := State{Phase: "fetch", Stage: "resolving user"}
	var last, phaseStart time.Duration
	for _, e := range tl.events {
		if e.at > t {
			break
		}
		prev := st.Phase
		e.apply(&st)
		last = e.at
		if st.Phase != prev {
			phaseStart = e.at
		}
	}
	st.SinceEvt = t - last
	st.Elapsed = t - phaseStart
	if st.Phase == "poster" && !st.Done {
		st.PrintProgress = min(1, float64(st.SinceEvt)/float64(posterDur))
	}
	return st
}

const posterDur = 1700 * time.Millisecond

func ms(n int) time.Duration { return time.Duration(n) * time.Millisecond }

func buildTimeline() timeline {
	var ev []event
	add := func(at int, f func(*State)) { ev = append(ev, event{ms(at), f}) }
	logf := func(st *State, format string, a ...any) {
		st.Log = append(st.Log, fmt.Sprintf(format, a...))
		st.Catches++
	}

	add(700, func(s *State) { logf(s, "user           yule"); s.Stage = "contributions" })
	add(2000, func(s *State) {
		logf(s, "contributions  ✓ 42 commits · 5 PRs · 3 reviews")
		s.Stage = "merged PRs"
	})
	add(2700, func(s *State) {
		logf(s, "merged PRs     ✓ 3")
		s.Stage, s.ReposTotal = "repos", 5
	})
	repos := []string{
		"yuler/gh-recap      ✓ 12 commits",
		"🔒 private repo     ✓ 4 commits",
		"yuler/dotfiles      ✓ 2 commits",
		"cli/cli             ✓ 1 review",
		"🔒 private repo     ✓ 1 release",
	}
	at := 2700
	for _, r := range repos {
		r := r
		at += 550
		add(at, func(s *State) { logf(s, "%s", r); s.ReposDone++ })
	}

	// fetch → poster hand-off (no clear, warnings land above)
	at += 300
	add(at, func(s *State) {
		s.Above = append(s.Above, "\033[33mgh-recap: warning: merged PR search capped at 100 results\033[0m")
		s.Phase, s.Stage, s.Log, s.Catches = "poster", "printing", nil, 0
		s.PosterIdx, s.PosterTotal, s.PosterName = 1, 3, "receipt · light"
	})
	names := []string{"receipt · light", "code · light", "terminal · light"}
	files := []string{"gh-recap-2026-12-09-receipt.png", "gh-recap-2026-12-09-code.png", "gh-recap-2026-12-09-terminal.png"}
	for i := range names {
		i := i
		at += int(posterDur / time.Millisecond)
		add(at, func(s *State) {
			s.Above = append(s.Above, fmt.Sprintf("\033[32m✓\033[0m Poster saved to \033[1m%s\033[0m (%s · png)", files[i], names[i]))
			s.Catches++
			if i+1 < len(names) {
				s.PosterIdx, s.PosterName = i+2, names[i+1]
			} else {
				s.Done = true
			}
		})
	}
	return timeline{events: ev, end: ms(at)}
}
