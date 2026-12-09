package poster

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yuler/gh-recap/internal/model"
)

var (
	allStyles = []Style{StyleCode, StyleReceipt, StyleTerminal}
	allThemes = []Theme{ThemeLight, ThemeDark}
)

func loadFixture(t *testing.T, name string) *model.Recap {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	r, err := ParseRecapJSON(data)
	if err != nil {
		t.Fatalf("ParseRecapJSON(%s): %v", name, err)
	}
	return r
}

func TestRenderAllStylesAndThemes(t *testing.T) {
	for _, fixture := range []string{"normal", "busy", "empty"} {
		r := loadFixture(t, fixture)
		for _, st := range allStyles {
			for _, th := range allThemes {
				svg := Render(r, Options{Style: st, Theme: th, Command: "gh recap --poster"})
				if err := validateXML(svg); err != nil {
					t.Errorf("%s/%s/%s: invalid XML: %v", fixture, st, th, err)
				}
				if !bytes.Contains(svg, []byte("@yuler")) {
					t.Errorf("%s/%s/%s: missing user handle", fixture, st, th)
				}
				if fixture == "empty" && !bytes.Contains(svg, []byte("No GitHub activity found in this time range.")) {
					t.Errorf("%s/%s/%s: missing empty-state text", fixture, st, th)
				}
				if st != StyleReceipt && !bytes.Contains(svg, []byte(string(st)+" · "+string(th))) {
					t.Errorf("%s/%s/%s: missing footer style label", fixture, st, th)
				}
			}
		}
	}
}

func TestShortTruncation(t *testing.T) {
	r := loadFixture(t, "busy")
	full := buildView(r, Options{})
	if len(full.repos) != len(r.Repos) || full.moreRepos != 0 || full.repos[0].more != 0 {
		t.Fatalf("default view should list everything: %d repos, more=%d", len(full.repos), full.moreRepos)
	}
	v := buildView(r, Options{Short: true})
	if len(v.repos) != 6 || v.moreRepos != len(r.Repos)-6 {
		t.Fatalf("short view: %d repos, +%d more; want 6, +%d", len(v.repos), v.moreRepos, len(r.Repos)-6)
	}
	// airvoice: 11 PRs + 1 aggregated releases row + 1 issue = 13 items
	if got := len(v.repos[0].items); got != 4 || v.repos[0].more != 9 {
		t.Fatalf("airvoice: %d items, +%d more; want 4, +9", got, v.repos[0].more)
	}
	wants := map[Style][]string{
		StyleCode:     {"// +9 more items", "// +7 more repositories"},
		StyleReceipt:  {"… +9 more items", "+7 more repositories"},
		StyleTerminal: {"… +9 more items", "+7 more repositories", "└─"},
	}
	for st, want := range wants {
		svg := string(Render(r, Options{Style: st, Theme: ThemeLight, Short: true}))
		for _, w := range want {
			if !strings.Contains(svg, w) {
				t.Errorf("%s short: missing %q", st, w)
			}
		}
	}
}

func TestTitleOverride(t *testing.T) {
	r := loadFixture(t, "normal")
	defaults := map[Style]string{StyleCode: "recap.ts", StyleReceipt: "GITHUB RECAP", StyleTerminal: "GitHub Recap"}
	squash := func(s string) string { return strings.ReplaceAll(s, " ", "") }
	for st, def := range defaults {
		if text := textContent(t, Render(r, Options{Style: st, Theme: ThemeLight})); !strings.Contains(text, squash(def)) {
			t.Errorf("%s: missing default heading %q", st, def)
		}
		text := textContent(t, Render(r, Options{Style: st, Theme: ThemeLight, Title: "Weekly Ship Log"}))
		if !strings.Contains(text, "WeeklyShipLog") || strings.Contains(text, squash(def)) {
			t.Errorf("%s: title override not applied", st)
		}
	}
}

func TestWiderPostersShowMoreOfTheTitle(t *testing.T) {
	title := strings.Repeat("a", 60)
	raw := fmt.Sprintf(`{"user":"yuler","repos":[{"repo":"acme/widgets","pull_requests":[{"number":12,"title":%q,"state":"MERGED","additions":1200,"deletions":34}],"direct_commits":[{"sha":"abcdef1234567890","message":%q,"additions":8,"deletions":1}]}]}`, title, title)
	r, err := ParseRecapJSON([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	wantWidth := map[Style]string{StyleCode: `width="1200"`, StyleTerminal: `width="1200"`, StyleReceipt: `width="720"`}
	for st, width := range wantWidth {
		svg := Render(r, Options{Style: st, Theme: ThemeLight, Command: "gh recap --poster"})
		if !bytes.Contains(svg, []byte(width)) {
			t.Errorf("%s: missing %s", st, width)
		}
		if !bytes.Contains(svg, []byte(title)) {
			t.Errorf("%s: title truncated below 60 characters", st)
		}
	}
	receipt := Render(r, Options{Style: StyleReceipt, Theme: ThemeLight})
	if !bytes.Contains(receipt, []byte("+1,200 −34")) {
		t.Fatal("receipt diff + and − should share one line")
	}
}

func TestDeterministicOutput(t *testing.T) {
	r := loadFixture(t, "busy")
	for _, st := range allStyles {
		a := Render(r, Options{Style: st, Theme: ThemeDark})
		b := Render(loadFixture(t, "busy"), Options{Style: st, Theme: ThemeDark})
		if !bytes.Equal(a, b) {
			t.Errorf("%s: output differs between identical renders", st)
		}
	}
}

func TestParseRecapJSONRejectsNonJSON(t *testing.T) {
	for _, in := range []string{"# My recap\n\n- shipped things", "", "[1,2]", "{not json"} {
		if _, err := ParseRecapJSON([]byte(in)); err == nil || !strings.Contains(err.Error(), "gh recap --json") {
			t.Errorf("ParseRecapJSON(%q) err = %v, want gh-recap JSON error", in, err)
		}
	}
}

func TestParseRecapJSONComputesMissingSummary(t *testing.T) {
	in := `{"user":"yuler","repos":[{"repo":"a/b","pull_requests":[{"number":1,"title":"x","state":"MERGED","additions":3,"deletions":1}]}]}`
	r, err := ParseRecapJSON([]byte(in))
	if err != nil {
		t.Fatal(err)
	}
	if r.Summary.ActiveRepos != 1 || r.Summary.PRsMerged != 1 || r.Summary.Additions != 3 {
		t.Fatalf("summary not computed: %+v", r.Summary)
	}
}

func TestParseStyleAndTheme(t *testing.T) {
	if _, err := ParseStyle("github"); err == nil {
		t.Error("ParseStyle(github) should fail")
	}
	if _, err := ParseTheme("tokyo-night"); err == nil {
		t.Error("ParseTheme(tokyo-night) should fail")
	}
	if st, err := ParseStyle("Terminal"); err != nil || st != StyleTerminal {
		t.Errorf("ParseStyle(Terminal) = %q, %v", st, err)
	}
	if th, err := ParseTheme("dark"); err != nil || th != ThemeDark {
		t.Errorf("ParseTheme(dark) = %q, %v", th, err)
	}
	styles, err := ParseStyles([]string{"receipt,code", "terminal", "Code"})
	if err != nil || len(styles) != 3 || styles[0] != StyleReceipt || styles[1] != StyleCode || styles[2] != StyleTerminal {
		t.Fatalf("ParseStyles = %v, %v", styles, err)
	}
	if _, err := ParseStyles([]string{"github"}); err == nil {
		t.Fatal("ParseStyles(github) should fail")
	}
	themes, err := ParseThemes([]string{"dark,light", "dark"})
	if err != nil || len(themes) != 2 || themes[0] != ThemeDark || themes[1] != ThemeLight {
		t.Fatalf("ParseThemes = %v, %v", themes, err)
	}
	if got, err := ParseStyles(nil); err != nil || len(got) != 1 || got[0] != StyleReceipt {
		t.Fatalf("ParseStyles(nil) = %v, %v", got, err)
	}
	allStylesGot, err := ParseStyles([]string{"all"})
	if err != nil || len(allStylesGot) != 3 || allStylesGot[0] != StyleCode || allStylesGot[1] != StyleReceipt || allStylesGot[2] != StyleTerminal {
		t.Fatalf("ParseStyles(all) = %v, %v", allStylesGot, err)
	}
	allThemesGot, err := ParseThemes([]string{"ALL"})
	if err != nil || len(allThemesGot) != 2 || allThemesGot[0] != ThemeLight || allThemesGot[1] != ThemeDark {
		t.Fatalf("ParseThemes(ALL) = %v, %v", allThemesGot, err)
	}
	if got, err := ParseStyles([]string{"code", "all"}); err != nil || len(got) != 3 {
		t.Fatalf("ParseStyles(code,all) = %v, %v", got, err)
	}
}

func TestOutputPathFor(t *testing.T) {
	dir := t.TempDir()
	name := "gh-recap-2026-12-07.png"
	got, err := OutputPathFor(dir, name, StyleReceipt, ThemeDark, true)
	want := filepath.Join(dir, "gh-recap-2026-12-07-receipt-dark.png")
	if err != nil || got != want {
		t.Fatalf("dir: %q, %v", got, err)
	}
	file := filepath.Join(dir, "recap.png")
	got, err = OutputPathFor(file, name, StyleCode, ThemeLight, true)
	want = filepath.Join(dir, "recap-code-light.png")
	if err != nil || got != want {
		t.Fatalf("file: %q, %v", got, err)
	}
	got, err = OutputPathFor(file, name, StyleCode, ThemeLight, false)
	if err != nil || got != file {
		t.Fatalf("single file: %q, %v", got, err)
	}
	got, err = OutputPathFor("", name, StyleTerminal, ThemeDark, true)
	if err != nil || got != "gh-recap-2026-12-07-terminal-dark.png" {
		t.Fatalf("default: %q, %v", got, err)
	}
	// Several styles or themes keep the receipt and light defaults in the name.
	got, err = OutputPathFor("", name, StyleReceipt, ThemeLight, true)
	if err != nil || got != "gh-recap-2026-12-07-receipt-light.png" {
		t.Fatalf("default variant: %q, %v", got, err)
	}
	got, err = OutputPathFor("", name, StyleReceipt, ThemeLight, false)
	if err != nil || got != name {
		t.Fatalf("single default: %q, %v", got, err)
	}
}

func TestNeedsVariantName(t *testing.T) {
	if NeedsVariantName(1, 1) {
		t.Fatal("one style and one theme should keep the plain filename")
	}
	if !NeedsVariantName(3, 1) || !NeedsVariantName(1, 2) {
		t.Fatal("extra styles or themes should add receipt/light to every filename")
	}
}

func TestReceiptEmojiDeclaresXlink(t *testing.T) {
	prev := emojiFor
	emojiFor = func(r rune) *emojiBitmap {
		if r != '📝' {
			return nil
		}
		return &emojiBitmap{png: []byte("\x89PNG\r\n\x1a\n"), w: 10, h: 10, bearingY: 8, ppem: 10}
	}
	t.Cleanup(func() { emojiFor = prev })

	raw := []byte(`{"user":"yuler","repos":[{"repo":"a/b","pull_requests":[{"number":1,"title":"📝 docs","state":"MERGED"}]}]}`)
	r, err := ParseRecapJSON(raw)
	if err != nil {
		t.Fatal(err)
	}
	svg := Render(r, Options{Style: StyleReceipt, Theme: ThemeLight})
	if !bytes.Contains(svg, []byte(`xmlns:xlink="http://www.w3.org/1999/xlink"`)) {
		t.Fatal("receipt svg with emoji is missing the xlink namespace")
	}
	if !bytes.Contains(svg, []byte("<image ")) {
		t.Fatal("receipt svg dropped the emoji image")
	}
	if err := validateXML(svg); err != nil {
		t.Fatal(err)
	}
}

func TestCommand(t *testing.T) {
	tests := []struct {
		flags CommandFlags
		want  string
	}{
		{CommandFlags{User: "@me"}, "gh recap --poster"},
		{CommandFlags{Yesterday: true, User: "@me"}, "gh recap --yesterday --poster"},
		{CommandFlags{Days: 7, User: "octocat", Org: "acme"}, "gh recap --days 7 --user octocat --org acme --poster"},
		{CommandFlags{Yesterday: true, User: "@me", Public: true}, "gh recap --yesterday --public --poster"},
	}
	for _, tc := range tests {
		if got := Command(tc.flags); got != tc.want {
			t.Errorf("Command(%+v) = %q, want %q", tc.flags, got, tc.want)
		}
	}
	if got := InputCommand("/tmp/x/recap.json"); got != "gh recap --poster-input recap.json" {
		t.Errorf("InputCommand = %q", got)
	}
	if got := InputCommand("-"); got != "gh recap --poster-input -" {
		t.Errorf("InputCommand(-) = %q", got)
	}
}

func TestResolveFormat(t *testing.T) {
	dir := t.TempDir()
	svgDir := filepath.Join(dir, "shots.svg")
	if err := os.Mkdir(svgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		flagFmt, outPath string
		want             Format
		wantErr          bool
	}{
		{"", "out.png", FormatPNG, false},
		{"", "out.svg", FormatSVG, false},
		{"png", "out.svg", FormatPNG, false},
		{"", "", FormatPNG, false},
		{"", "-", FormatPNG, false},
		{"", svgDir, FormatPNG, false},
		{"svg", svgDir, FormatSVG, false},
		{"webp", "", "", true},
	}
	for _, tc := range tests {
		got, err := ResolveFormat(tc.flagFmt, tc.outPath)
		if (err != nil) != tc.wantErr || got != tc.want {
			t.Errorf("ResolveFormat(%q,%q) = %q, %v", tc.flagFmt, tc.outPath, got, err)
		}
	}
}

func TestOutputPath(t *testing.T) {
	dir := t.TempDir()
	name := "gh-recap-2026-12-07.png"
	nested := filepath.Join(dir, "tmp")
	got, err := OutputPath(dir, name)
	if err != nil || got != filepath.Join(dir, name) {
		t.Fatalf("existing dir: %q, %v", got, err)
	}
	got, err = OutputPath(nested, name)
	if err != nil || got != filepath.Join(nested, name) {
		t.Fatalf("missing dir: %q, %v", got, err)
	}
	got, err = OutputPath(nested+"/", name)
	if err != nil || got != filepath.Join(nested, name) {
		t.Fatalf("trailing slash: %q, %v", got, err)
	}
	file := filepath.Join(dir, "recap.png")
	got, err = OutputPath(file, name)
	if err != nil || got != file {
		t.Fatalf("file path: %q, %v", got, err)
	}
	got, err = OutputPath("", name)
	if err != nil || got != name {
		t.Fatalf("empty: %q, %v", got, err)
	}
	got, err = OutputPath("-", name)
	if err != nil || got != "-" {
		t.Fatalf("stdout: %q, %v", got, err)
	}
}

// textContent concatenates all text in an SVG with spaces removed (the receipt
// heading is drawn one glyph per element).
func textContent(t *testing.T, data []byte) string {
	t.Helper()
	var b strings.Builder
	dec := xml.NewDecoder(bytes.NewReader(data))
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			return strings.ReplaceAll(b.String(), " ", "")
		}
		if err != nil {
			t.Fatal(err)
		}
		if cd, ok := tok.(xml.CharData); ok {
			b.Write(bytes.TrimSpace(cd))
		}
	}
}

func validateXML(data []byte) error {
	dec := xml.NewDecoder(bytes.NewReader(data))
	for {
		if _, err := dec.Token(); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
	}
}
