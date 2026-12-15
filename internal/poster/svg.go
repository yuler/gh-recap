package poster

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"

	"github.com/mattn/go-runewidth"
	"github.com/yuler/gh-recap/internal/redact"
)

const fontStack = "'JetBrains Mono', 'SF Mono', Menlo, Consolas, monospace"

// cellW is the advance of one monospace cell as a fraction of the font size.
const cellW = 0.6

// minus is the U+2212 sign the board uses for deletions.
const minus = "−"

// span is a run of text with its own colour and style inside a <text> element.
type span struct {
	text   string
	fill   string
	italic bool
	weight int // font-weight; 0 inherits
}

// svg accumulates SVG markup.
type svg struct {
	defs   bytes.Buffer
	body   bytes.Buffer
	images bool // color-emoji bitmaps need the xlink namespace
}

func (s *svg) printf(format string, args ...any) { fmt.Fprintf(&s.body, format, args...) }

// text writes one line of text. anchor is "start", "middle", or "end"; attrs is
// appended verbatim (e.g. letter-spacing or font-weight).
func (s *svg) text(x, y, size float64, anchor, attrs string, spans ...span) {
	if hasMask(spans) || (hasEmoji(spans) && emojiAvailable(spans)) {
		s.textSegmented(x, y, size, anchor, attrs, spans...)
		return
	}
	fmt.Fprintf(&s.body, `<text x="%s" y="%s" font-size="%s" xml:space="preserve"`, f(x), f(y), f(size))
	if anchor != "" && anchor != "start" {
		fmt.Fprintf(&s.body, ` text-anchor="%s"`, anchor)
	}
	if attrs != "" {
		s.body.WriteString(" " + attrs)
	}
	s.body.WriteString(">")
	for _, sp := range spans {
		if sp.text == "" {
			continue
		}
		fmt.Fprintf(&s.body, `<tspan fill="%s"`, sp.fill)
		if sp.italic {
			s.body.WriteString(` font-style="italic"`)
		}
		if sp.weight > 0 {
			fmt.Fprintf(&s.body, ` font-weight="%d"`, sp.weight)
		}
		s.body.WriteString(">")
		for _, run := range emojiRuns(sp.text) {
			if run.emoji {
				fmt.Fprintf(&s.body, `<tspan font-family="%s">%s</tspan>`, emojiFonts, esc(run.text))
			} else {
				s.body.WriteString(esc(run.text))
			}
		}
		s.body.WriteString("</tspan>")
	}
	s.body.WriteString("</text>\n")
}

// textSegmented places emoji bitmaps and mosaic mask tiles inline while keeping
// plain text runs aligned to the monospace cell grid.
func (s *svg) textSegmented(x, y, size float64, anchor, attrs string, spans ...span) {
	width := 0.0
	for _, sp := range spans {
		width += textW(sp.text, size)
	}
	switch anchor {
	case "middle":
		x -= width / 2
	case "end":
		x -= width
	}
	for _, sp := range spans {
		if sp.text == "" {
			continue
		}
		for _, run := range segmentRuns(sp.text) {
			switch run.kind {
			case runMask:
				s.drawMaskRun(x, y, size, sp.fill, run.text)
				x += textW(run.text, size)
			case runEmoji:
				for _, r := range run.text {
					if r == 0xFE0F || r == 0x200D || (r >= 0x1F3FB && r <= 0x1F3FF) {
						continue
					}
					if g := emojiFor(r); g != nil {
						s.drawEmoji(x, y, size, g)
					} else {
						s.writePiece(x, y, size, attrs, sp, string(r))
					}
					x += textW(string(r), size)
				}
			default:
				s.writePiece(x, y, size, attrs, sp, run.text)
				x += textW(run.text, size)
			}
		}
	}
}

// drawMaskRun renders a contiguous run of redaction block characters (▓▒░) as
// a 2-row staggered semi-transparent pixel mosaic matching the span's colour.
func (s *svg) drawMaskRun(x, baselineY, size float64, fill, run string) {
	runes := []rune(run)
	if len(runes) == 0 {
		return
	}
	cw := size * cellW
	totalW := float64(len(runes)) * cw
	topY := baselineY - 0.72*size
	bandH := 0.78 * size
	// Faint unifying backdrop so the redacted word holds a cohesive silhouette.
	s.rect(x, topY, totalW, bandH, 1.5, fill, `fill-opacity="0.07"`)

	gap := 0.75
	rh := (bandH - gap) / 2
	tw := cw - gap
	if tw < 1.5 {
		tw = cw
	}
	y0 := topY
	y1 := topY + rh + gap

	for i, r := range runes {
		cx := x + float64(i)*cw + gap/2
		topOp, botOp := maskTileOpacity(r, i)
		s.rect(cx, y0, tw, rh, 0.7, fill, fmt.Sprintf(`fill-opacity="%s"`, f(topOp)))
		s.rect(cx, y1, tw, rh, 0.7, fill, fmt.Sprintf(`fill-opacity="%s"`, f(botOp)))
	}
}

func maskTileOpacity(r rune, idx int) (top, bottom float64) {
	switch r {
	case '▓':
		top, bottom = 0.58, 0.28
	case '▒':
		top, bottom = 0.38, 0.17
	default: // '░'
		top, bottom = 0.22, 0.09
	}
	if idx%2 == 1 {
		top, bottom = bottom, top
	}
	return top, bottom
}

func hasMask(spans []span) bool {
	for _, sp := range spans {
		for _, r := range sp.text {
			if redact.IsMaskRune(r) {
				return true
			}
		}
	}
	return false
}

type runKind int

const (
	runPlain runKind = iota
	runEmoji
	runMask
)

type segRun struct {
	text string
	kind runKind
}

func segmentRuns(s string) []segRun {
	var runs []segRun
	for _, r := range s {
		k := runPlain
		switch {
		case redact.IsMaskRune(r):
			k = runMask
		case isEmoji(r):
			k = runEmoji
		}
		joiner := r == 0xFE0F || r == 0x200D || (r >= 0x1F3FB && r <= 0x1F3FF)
		if joiner && len(runs) > 0 && runs[len(runs)-1].kind == runEmoji {
			k = runEmoji
		}
		if len(runs) > 0 && runs[len(runs)-1].kind == k {
			runs[len(runs)-1].text += string(r)
			continue
		}
		runs = append(runs, segRun{string(r), k})
	}
	return runs
}

func (s *svg) writePiece(x, y, size float64, attrs string, sp span, text string) {
	fmt.Fprintf(&s.body, `<text x="%s" y="%s" font-size="%s" xml:space="preserve" fill="%s"`, f(x), f(y), f(size), sp.fill)
	if sp.italic {
		s.body.WriteString(` font-style="italic"`)
	}
	if sp.weight > 0 {
		fmt.Fprintf(&s.body, ` font-weight="%d"`, sp.weight)
	}
	if attrs != "" {
		s.body.WriteString(" " + attrs)
	}
	fmt.Fprintf(&s.body, ">%s</text>\n", esc(text))
}

func (s *svg) drawEmoji(x, baseline, size float64, g *emojiBitmap) {
	s.images = true
	slot := 2 * size * cellW
	natW := float64(g.w) / float64(g.ppem) * size
	natH := float64(g.h) / float64(g.ppem) * size
	scale := 1.0
	if natW > slot && natW > 0 {
		scale = slot / natW
	}
	w, h := natW*scale, natH*scale
	left := x + float64(g.bearingX)/float64(g.ppem)*size*scale
	top := baseline - float64(g.bearingY)/float64(g.ppem)*size*scale
	href := g.uri()
	fmt.Fprintf(&s.body, `<image x="%s" y="%s" width="%s" height="%s" href="%s" xlink:href="%s"/>`+"\n", f(left), f(top), f(w), f(h), href, href)
}

func hasEmoji(spans []span) bool {
	for _, sp := range spans {
		for _, r := range sp.text {
			if isEmoji(r) {
				return true
			}
		}
	}
	return false
}

func emojiAvailable(spans []span) bool {
	for _, sp := range spans {
		for _, r := range sp.text {
			if isEmoji(r) && emojiFor(r) != nil {
				return true
			}
		}
	}
	return false
}

// emojiFonts is the fallback for SVG viewers when no color bitmap is embedded.
// cairo-based PNG renderers still paint these glyphs blank or black.
const emojiFonts = "'Apple Color Emoji', 'Segoe UI Emoji', 'Noto Color Emoji', sans-serif"

type textRun struct {
	text  string
	emoji bool
}

// emojiRuns splits s into emoji and non-emoji runs.
func emojiRuns(s string) []textRun {
	var runs []textRun
	for _, r := range s {
		e := isEmoji(r)
		joiner := r == 0xFE0F || r == 0x200D || (r >= 0x1F3FB && r <= 0x1F3FF)
		if joiner && len(runs) > 0 {
			e = runs[len(runs)-1].emoji
		}
		if len(runs) > 0 && runs[len(runs)-1].emoji == e {
			runs[len(runs)-1].text += string(r)
			continue
		}
		runs = append(runs, textRun{string(r), e})
	}
	return runs
}

func isEmoji(r rune) bool {
	if runewidth.RuneWidth(r) != 2 {
		return false
	}
	return (r >= 0x1F000 && r <= 0x1FAFF) || (r >= 0x2600 && r <= 0x27BF) || (r >= 0x2300 && r <= 0x23FF) || (r >= 0x2B00 && r <= 0x2BFF)
}

func (s *svg) rect(x, y, w, h, rx float64, fill, attrs string) {
	fmt.Fprintf(&s.body, `<rect x="%s" y="%s" width="%s" height="%s"`, f(x), f(y), f(w), f(h))
	if rx > 0 {
		fmt.Fprintf(&s.body, ` rx="%s"`, f(rx))
	}
	fmt.Fprintf(&s.body, ` fill="%s"`, fill)
	if attrs != "" {
		s.body.WriteString(" " + attrs)
	}
	s.body.WriteString("/>\n")
}

func (s *svg) line(x1, y1, x2, y2 float64, stroke string, width float64, attrs string) {
	fmt.Fprintf(&s.body, `<line x1="%s" y1="%s" x2="%s" y2="%s" stroke="%s" stroke-width="%s"`, f(x1), f(y1), f(x2), f(y2), stroke, f(width))
	if attrs != "" {
		s.body.WriteString(" " + attrs)
	}
	s.body.WriteString("/>\n")
}

// blurFilter defines a Gaussian blur filter usable by resvg and rsvg-convert.
func (s *svg) blurFilter(id string, std float64) {
	fmt.Fprintf(&s.defs, `<filter id="%s" x="-30%%" y="-30%%" width="160%%" height="160%%"><feGaussianBlur stdDeviation="%s"/></filter>`+"\n", id, f(std))
}

// bytes wraps the body in an <svg> root of the given size.
func (s *svg) bytes(w, h float64) []byte {
	var doc bytes.Buffer
	xmlns := ""
	if s.images {
		xmlns = ` xmlns:xlink="http://www.w3.org/1999/xlink"`
	}
	fmt.Fprintf(&doc, `<svg xmlns="http://www.w3.org/2000/svg"%s width="%s" height="%s" viewBox="0 0 %s %s">`+"\n", xmlns, f(w), f(h), f(w), f(h))
	if s.defs.Len() > 0 {
		doc.WriteString("<defs>\n")
		doc.Write(s.defs.Bytes())
		doc.WriteString("</defs>\n")
	}
	fmt.Fprintf(&doc, `<g font-family="%s">`+"\n", fontStack)
	doc.Write(s.body.Bytes())
	doc.WriteString("</g>\n</svg>\n")
	return doc.Bytes()
}

// baseline returns the text baseline for a line box starting at top with height
// lineH, centring the font's content area like CSS does (JetBrains Mono metrics:
// ascent 1.02em, descent 0.30em).
func baseline(top, lineH, size float64) float64 { return top + lineH/2 + 0.36*size }

// f formats a coordinate with at most two decimals.
func f(v float64) string {
	return strconv.FormatFloat(float64(int64(v*100+sign(v)*0.5))/100, 'f', -1, 64)
}

func sign(v float64) float64 {
	if v < 0 {
		return -1
	}
	return 1
}

func esc(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

// cells is the display width of s in monospace cells (emoji and CJK are 2).
func cells(s string) int { return runewidth.StringWidth(s) }

// textW is the rendered width of s at the given font size.
func textW(s string, size float64) float64 { return float64(cells(s)) * size * cellW }

// cellCount is how many monospace cells fit in px at the given font size.
func cellCount(px, size float64) int {
	n := int(px / (size * cellW))
	if n < 1 {
		return 1
	}
	return n
}

// fit truncates s with "…" so it occupies at most max cells.
func fit(s string, max int) string {
	if cells(s) <= max {
		return s
	}
	if max < 1 {
		return ""
	}
	return runewidth.Truncate(s, max, "…")
}

// fitSpans truncates a run of spans to max cells, ending with "…".
func fitSpans(spans []span, max int) []span {
	total := 0
	for _, sp := range spans {
		total += cells(sp.text)
	}
	if total <= max {
		return spans
	}
	var out []span
	left := max - 1
	for _, sp := range spans {
		w := cells(sp.text)
		if w <= left {
			out = append(out, sp)
			left -= w
			continue
		}
		sp.text = runewidth.Truncate(sp.text, left, "") + "…"
		return append(out, sp)
	}
	return out
}

// n formats an integer with thousands separators (toLocaleString en-US).
func n(v int) string {
	s := strconv.Itoa(v)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

// k compacts values >= 10000 as "28.4k".
func k(v int) string {
	if v >= 10000 {
		return strconv.FormatFloat(float64(v)/1000, 'f', 1, 64) + "k"
	}
	return n(v)
}

func plural(v int, one, many string) string {
	if v == 1 {
		return "1 " + one
	}
	return strconv.Itoa(v) + " " + many
}
