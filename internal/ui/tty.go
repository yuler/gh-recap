package ui

import (
	"os"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/mattn/go-isatty"
	"github.com/mattn/go-runewidth"
	"golang.org/x/term"
)

const (
	ansiReset = "\033[0m"
	ansiDim   = "\033[2m"
	ansiCyan  = "\033[36m"
)

// shouldAnimate reports whether stderr can host the live animation. It stays
// off when not attached to a terminal (or when GH_SPINNER_DISABLED is set), so
// piped / JSON usage stays clean. GH_FORCE_TTY forces it on.
func shouldAnimate() bool {
	if spinnerDisabled() {
		return false
	}
	if os.Getenv("GH_FORCE_TTY") != "" {
		return true
	}
	return isTerminal(os.Stderr)
}

func spinnerDisabled() bool {
	v, ok := os.LookupEnv("GH_SPINNER_DISABLED")
	if !ok {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "", "0", "false", "no":
		return false
	default:
		return true
	}
}

func isTerminal(f *os.File) bool {
	if f == nil {
		return false
	}
	fd := f.Fd()
	return isatty.IsTerminal(fd) || isatty.IsCygwinTerminal(fd)
}

// colorEnabled follows the NO_COLOR convention; glyphs stay, colors go.
func colorEnabled() bool {
	if _, ok := os.LookupEnv("NO_COLOR"); ok {
		return false
	}
	return os.Getenv("TERM") != "dumb"
}

// termSize returns stderr's size, falling back to 80x24.
func termSize() (int, int) {
	w, h, err := term.GetSize(int(os.Stderr.Fd()))
	if err != nil || w <= 0 || h <= 0 {
		return 80, 24
	}
	return w, h
}

var ansiRE = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`)

func stripANSI(s string) string { return ansiRE.ReplaceAllString(s, "") }

func visWidth(s string) int { return runewidth.StringWidth(stripANSI(s)) }

func padRight(s string, w int) string {
	if d := w - visWidth(s); d > 0 {
		return s + strings.Repeat(" ", d)
	}
	return s
}

// truncate cuts s to at most w visible cells, keeping escape sequences, so a
// frame line never wraps and breaks the cursor-up redraw math.
func truncate(s string, w int) string {
	if visWidth(s) <= w {
		return s
	}
	var b strings.Builder
	n := 0
	for i := 0; i < len(s); {
		if loc := ansiRE.FindStringIndex(s[i:]); loc != nil && loc[0] == 0 {
			b.WriteString(s[i : i+loc[1]])
			i += loc[1]
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		rw := runewidth.RuneWidth(r)
		if n+rw > w {
			break
		}
		b.WriteRune(r)
		n += rw
		i += size
	}
	b.WriteString(ansiReset)
	return b.String()
}
