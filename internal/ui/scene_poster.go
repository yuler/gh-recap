package ui

import (
	"fmt"
	"math"
	"time"
)

const paperRowsMax = 4

var paperText = []string{"▬▬ ▬▬▬", "▬▬▬▬ ▬", "▬ ▬▬▬▬", "▬▬▬ ▬▬", "▬▬ ▬ ▬"}

// posterScene: the same cat next to a printer that feeds a receipt upward
// while each poster renders.
type posterScene struct {
	started   time.Time
	idx       int
	total     int
	name      string
	since     time.Time // current poster began
	lastEvent time.Time
	catches   int
}

func newPosterScene(now time.Time) *posterScene { return &posterScene{started: now} }

func (s *posterScene) next(idx, total int, name string, now time.Time) {
	if s.idx > 0 && idx != s.idx {
		s.catches++ // previous poster finished
		s.lastEvent = now
	}
	s.idx, s.total, s.name, s.since = idx, total, name, now
}

func (s *posterScene) minWidth() int { return 60 }

func (s *posterScene) label() string {
	if s.total > 1 {
		return fmt.Sprintf("printing %d/%d  %s", s.idx, s.total, s.name)
	}
	return "printing " + s.name
}

func (s *posterScene) line(f frameCtx) string { return statusLine(f, s.label(), s.since) }

func (s *posterScene) art(f frameCtx) []string {
	// Export reports no progress, so the paper eases out toward full length.
	t := f.now.Sub(s.since).Seconds()
	n := int(math.Round(paperRowsMax * (1 - math.Exp(-t/0.9))))
	paper := func(row int) string {
		k := row - (paperRowsMax - n) // newest row sits just above the slot
		if k < 0 {
			return ""
		}
		return cPaper + "│" + paperText[(k+s.idx)%len(paperText)] + "│" + ansiReset
	}
	led := cGreen + "*" + ansiReset
	if f.frame/3%2 == 0 {
		led = ansiDim + "*" + ansiReset
	}
	happy := s.catches > 0 && f.now.Sub(s.lastEvent) < happyFor
	left := []string{
		padRight("", 11) + paper(0),
		padRight("", 11) + paper(1),
		padRight("  /\\_/\\", 11) + paper(2),
		padRight(" ( "+catEyes(f.frame, happy)+" )", 11) + paper(3),
		"  /|_|\\== " + cGray + ".+------+." + ansiReset,
		cGray + "▀▀▀▀▀▀▀▀▀▀|" + ansiReset + " " + led + " ===  " + cGray + "|" + ansiReset,
		cGray + "          '--------'" + ansiReset,
	}
	right := make([]string, len(left))
	right[len(right)-1] = statusLine(f, s.label(), s.since)
	return sideBySide(left, right)
}
