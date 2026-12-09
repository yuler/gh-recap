package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/yuler/gh-recap/internal/github"
)

const (
	cBold  = "\033[1m"
	cGreen = "\033[38;5;71m"
	cG1    = "\033[38;5;22m"
	cG3    = "\033[38;5;34m"
	cBlue  = "\033[38;5;39m"
	cWave  = "\033[38;5;31m"
	cGray  = "\033[38;5;245m"
	cPaper = "\033[38;5;255m"
	cYel   = "\033[38;5;220m"

	artWidth  = 28 // left column holding the cat
	logLines  = 4
	happyFor  = 450 * time.Millisecond
	catchFor  = 650 * time.Millisecond
	freshFor  = 500 * time.Millisecond
	logColumn = 15
)

var spinFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// fetchScene: a cat fishing off a dock. Each finished stage "catches a fish"
// and lands as a line in the log on the right.
type fetchScene struct {
	started    time.Time
	stage      github.Stage
	log        []string
	lastEvent  time.Time
	catches    int
	reposDone  int
	reposTotal int
}

func newFetchScene(now time.Time) *fetchScene {
	return &fetchScene{started: now, stage: github.StageUser}
}

func (s *fetchScene) apply(p github.Progress, now time.Time) {
	if !p.Done {
		s.stage = p.Stage
		if p.Stage == github.StageRepos {
			s.reposTotal = p.Total
		}
		return
	}
	var entry string
	switch {
	case p.Stage == github.StageRepos:
		s.reposDone, s.reposTotal = p.Completed, p.Total
		name := p.Repo
		if p.Private {
			// Never show private repo names in a live, screen-shareable animation.
			name = "🔒 private repo"
		}
		entry = padRight(name, 20) + " " + cGreen + "✓" + ansiReset + " " + p.Detail
	case p.Stage == github.StageUser:
		entry = padRight(string(p.Stage), logColumn) + p.Detail
	default:
		entry = padRight(string(p.Stage), logColumn) + cGreen + "✓" + ansiReset + " " + p.Detail
	}
	s.log = append(s.log, entry)
	if len(s.log) > logLines {
		s.log = s.log[len(s.log)-logLines:]
	}
	s.lastEvent = now
	s.catches++
}

func (s *fetchScene) minWidth() int { return 60 }

func (s *fetchScene) label() string {
	if s.stage == github.StageRepos {
		return fmt.Sprintf("repos %d/%d", s.reposDone, s.reposTotal)
	}
	return string(s.stage)
}

func (s *fetchScene) line(f frameCtx) string {
	return statusLine(f, "fetching "+s.label(), s.started)
}

func (s *fetchScene) art(f frameCtx) []string {
	since := f.now.Sub(s.lastEvent)
	catching := s.catches > 0 && since < catchFor
	e := catEyes(f.frame, s.catches > 0 && since < happyFor)

	// fishing line hangs from the rod tip at column 17
	tail := "|"
	inWater := true
	if f.frame/5%2 == 0 {
		tail, inWater = cYel+"o"+ansiReset, false
	}
	left := []string{
		"             " + cGray + "_.-'|" + ansiReset,
		"  /\\_/\\  " + cGray + "_.-'" + ansiReset + "    |",
		" ( " + e + " )" + cGray + "'" + ansiReset + "        |",
		"  /|_|\\          " + tail,
	}
	if catching {
		left[3] = "  /|_|\\         " + cYel + "><>" + ansiReset
	}

	// dock (cols 0-7) + water (cols 8-24); bobber or splash under the line
	seg := waterRow(17, f.frame)
	water := cWave + seg + ansiReset
	switch {
	case catching:
		water = cWave + seg[:9] + cBlue + "*" + cWave + seg[10:] + ansiReset
	case inWater:
		water = cWave + seg[:9] + cYel + "o" + cWave + seg[10:] + ansiReset
	}
	left = append(left, cGray+"▀▀▀▀▀▀▀▀"+ansiReset+water)

	right := make([]string, logLines+1)
	for i, l := range s.log {
		age := len(s.log) - 1 - i
		row := logLines - len(s.log) + i
		switch {
		case age == 0 && since < freshFor:
			right[row] = cBold + cGreen + "› " + ansiReset + cBold + l + ansiReset
		case age <= 1:
			right[row] = cGreen + "› " + ansiReset + l
		default:
			right[row] = ansiDim + "› " + stripANSI(l) + ansiReset
		}
	}
	right[logLines] = statusLine(f, s.label(), s.started)
	return sideBySide(left, right)
}

// statusLine is "⠹ label..  1.2s".
func statusLine(f frameCtx, label string, since time.Time) string {
	spin := cCyanBright + spinFrames[f.frame%len(spinFrames)] + ansiReset
	dots := strings.Repeat(".", f.frame/4%4)
	elapsed := fmt.Sprintf("%.1fs", f.now.Sub(since).Seconds())
	return spin + " " + ansiCyan + label + ansiReset + ansiDim + padRight(dots, 3) + "  " + elapsed + ansiReset
}

const cCyanBright = "\033[96m"

func catEyes(frame int, happy bool) string {
	switch {
	case happy:
		return "^.^"
	case frame%40 < 2:
		return "-.-"
	default:
		return "o.o"
	}
}

func waterRow(n, frame int) string {
	const pat = "~^~-~^^~-~~^-"
	b := make([]byte, n)
	for i := range b {
		b[i] = pat[(i+frame/2)%len(pat)]
	}
	return string(b)
}

func sideBySide(left, right []string) []string {
	n := max(len(left), len(right))
	out := make([]string, n)
	for i := range out {
		var l, r string
		if i < len(left) {
			l = left[i]
		}
		if i < len(right) {
			r = right[i]
		}
		out[i] = strings.TrimRight(padRight(l, artWidth)+r, " ")
	}
	return out
}
