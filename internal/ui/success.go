package ui

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/cli/go-gh/v2/pkg/term"
)

const (
	ansiGreen   = "\033[32m"
	ansiYellow  = "\033[33m"
	ansiBlue    = "\033[34m"
	ansiMagenta = "\033[35m"
	ansiBold    = "\033[1m"
)

// OK writes a one-line success tip. Colors are applied when w is a color terminal.
func OK(w io.Writer, msg string) {
	if w == nil {
		w = os.Stdout
	}
	if w == os.Stdout && term.FromEnv().IsColorEnabled() {
		fmt.Fprintf(w, "%s✓%s %s\n", ansiGreen, ansiReset, msg)
		return
	}
	fmt.Fprintf(w, "✓ %s\n", msg)
}

// PosterSaved writes a one-line success notice for a written poster.
// Colors are applied when w is stdout and the terminal has color enabled.
func PosterSaved(w io.Writer, path, style, theme, format string) {
	if w == nil {
		w = os.Stdout
	}
	color := w == os.Stdout && term.FromEnv().IsColorEnabled()
	fmt.Fprint(w, FormatPosterSaved(path, style, theme, format, color))
}

// PosterSavedLine is the success notice without its newline, colored when
// stdout is a color terminal.
func PosterSavedLine(path, style, theme, format string) string {
	color := term.FromEnv().IsColorEnabled()
	return strings.TrimSuffix(FormatPosterSaved(path, style, theme, format, color), "\n")
}

// FormatPosterSaved builds the success line. style and theme stay in the tip even
// when the filename omits them, so a single default poster still says what it is.
func FormatPosterSaved(path, style, theme, format string, color bool) string {
	if !color {
		return fmt.Sprintf("✓ Poster saved to %s (%s · %s · %s)\n", path, style, theme, format)
	}
	return fmt.Sprintf("%s✓%s Poster saved to %s%s%s (%s%s%s · %s%s%s · %s)\n",
		ansiGreen, ansiReset,
		ansiBold, path, ansiReset,
		styleColor(style), style, ansiReset,
		themeColor(theme), theme, ansiReset,
		format,
	)
}

func styleColor(style string) string {
	switch style {
	case "code":
		return ansiCyan
	case "terminal":
		return ansiMagenta
	default:
		return ansiYellow
	}
}

func themeColor(theme string) string {
	if theme == "dark" {
		return ansiBlue
	}
	return ansiYellow
}
