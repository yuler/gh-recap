// PROTOTYPE — shared drawing helpers.
package main

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/mattn/go-runewidth"
)

const (
	reset  = "\033[0m"
	cDim   = "\033[2m"
	cBold  = "\033[1m"
	cCyan  = "\033[36m"
	cGreen = "\033[38;5;71m"
	cG1    = "\033[38;5;22m"
	cG2    = "\033[38;5;28m"
	cG3    = "\033[38;5;34m"
	cG4    = "\033[38;5;40m"
	cBlue  = "\033[38;5;39m"
	cWave  = "\033[38;5;31m"
	cGray  = "\033[38;5;245m"
	cPaper = "\033[38;5;255m"
	cYel   = "\033[38;5;220m"
)

var spinFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

var ansiRE = regexp.MustCompile(`\x1b\[[0-9;?]*[a-zA-Z]`)

func dim(s string) string { return cDim + s + reset }

func visWidth(s string) int { return runewidth.StringWidth(ansiRE.ReplaceAllString(s, "")) }

func pad(s string, w int) string {
	if d := w - visWidth(s); d > 0 {
		return s + strings.Repeat(" ", d)
	}
	return s
}

func spin(st State) string { return cCyan + spinFrames[st.Frame%len(spinFrames)] + reset }

func secs(d time.Duration) string { return fmt.Sprintf("%.1fs", d.Seconds()) }

// stageLine is the pending, in-progress entry shown under the finished log lines.
func stageLine(st State) string {
	label := st.Stage
	if st.Phase == "fetch" && st.Stage == "repos" {
		label = fmt.Sprintf("repos %d/%d", st.ReposDone, st.ReposTotal)
	}
	if st.Phase == "poster" {
		label = fmt.Sprintf("printing %d/%d  %s", st.PosterIdx, st.PosterTotal, st.PosterName)
	}
	dots := strings.Repeat(".", st.Frame/4%4)
	return spin(st) + " " + cCyan + label + reset + dim(dots)
}

// recentLog returns the last n log lines, newest brightest.
func recentLog(st State, n int) []string {
	src := st.Log
	if len(src) > n {
		src = src[len(src)-n:]
	}
	out := make([]string, 0, n)
	for i, l := range src {
		age := len(src) - 1 - i
		switch {
		case age == 0 && st.SinceEvt < 500*time.Millisecond:
			out = append(out, cBold+cGreen+"› "+l+reset)
		case age <= 1:
			out = append(out, cGreen+"› "+reset+l)
		default:
			out = append(out, dim("› "+l))
		}
	}
	return out
}

// progress maps the fake pipeline onto 0..1 for track/boat style variants.
func progress(st State) float64 {
	if st.Phase == "poster" {
		if st.PosterTotal == 0 {
			return 0
		}
		return (float64(st.PosterIdx-1) + st.PrintProgress) / float64(st.PosterTotal)
	}
	creep := min(0.08, st.SinceEvt.Seconds()/12)
	switch st.Stage {
	case "resolving user":
		return 0 + creep
	case "contributions":
		return 0.1 + creep*2
	case "merged PRs":
		return 0.35 + creep
	default:
		if st.ReposTotal == 0 {
			return 0.45
		}
		return 0.45 + 0.55*float64(st.ReposDone)/float64(st.ReposTotal) + creep/2
	}
}

// wave draws a scrolling sea of width w.
func wave(w, frame int, colour string) string {
	pat := "~^~-~^^~-~~^-"
	var b strings.Builder
	for i := 0; i < w; i++ {
		b.WriteByte(pat[(i+frame/2)%len(pat)])
	}
	return colour + b.String() + reset
}

func eyes(st State) string {
	if st.SinceEvt < 450*time.Millisecond && st.Catches > 0 {
		return "^.^"
	}
	if st.Frame%40 < 2 {
		return "-.-"
	}
	return "o.o"
}

func sideBySide(left []string, lw int, right []string) []string {
	n := max(len(left), len(right))
	out := make([]string, n)
	for i := 0; i < n; i++ {
		l, r := "", ""
		if i < len(left) {
			l = left[i]
		}
		if i < len(right) {
			r = right[i]
		}
		out[i] = pad(l, lw) + r
	}
	return out
}
