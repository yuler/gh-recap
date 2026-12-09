package poster

import (
	"fmt"
	"hash/fnv"
	"math"
	"strconv"
	"strings"
)

// Receipt style (screens.js receiptPoster): a thermal receipt on torn paper.
const (
	rctW      = 720.0
	rctPadX   = 28.0
	rctPadY   = 36.0
	rctPaperW = rctW - 2*rctPadX
	rctLeft   = rctPadX + 26
	rctRight  = rctW - rctPadX - 26
	rctMid    = rctW / 2
	rctSize   = 12.5
	rctLineH  = rctSize * 1.5
	rctSmall  = 11.0
	rctSmallH = rctSmall * 1.5
	rctZig    = 8.0
)

var receiptKind = map[string]string{"pr": "PR", "commit": "COMMIT", "review": "REVIEW", "issue": "ISSUE"}

func renderReceipt(v view, p palette, o Options) []byte {
	s := &svg{}
	ink := func(t string) span { return span{text: t, fill: p.rInk} }
	dim := func(t string) span { return span{text: t, fill: p.rDim} }
	y := rctPadY + 30

	// header
	title := "GITHUB RECAP"
	if o.Title != "" {
		title = o.Title
	}
	spaced(s, title, y, 33, 22, 0.18, p.rInk, 700)
	y += 33 + 2
	s.text(rctMid, baseline(y, rctLineH, rctSize), rctSize, "middle", "", dim(fit("@"+v.user, rctCells(rctSize, 0, 0))))
	y += rctLineH + 2
	s.text(rctMid, baseline(y, rctLineH, rctSize), rctSize, "middle", "", dim(fit(v.window, rctCells(rctSize, 0, 0))))
	y += rctLineH + 14
	s.text(rctLeft, baseline(y, rctSmallH, rctSmall), rctSmall, "", "", dim("ORDER #"+v.order))
	s.text(rctRight, baseline(y, rctSmallH, rctSmall), rctSmall, "end", "", dim("ITEM / DIFF"))
	y += rctSmallH
	y = dashRule(s, p, y)

	// body
	if len(v.repos) == 0 {
		y += 26
		spaced(s, "*** NO ACTIVITY ***", y, rctLineH, rctSize, 0.12, p.rInk, 700)
		y += rctLineH + 4
		s.text(rctMid, baseline(y, rctSmallH, rctSmall), rctSmall, "middle", "", dim("No GitHub activity found in this time range."))
		y += rctSmallH + 26
	}
	for x, r := range v.repos {
		if x > 0 {
			s.line(rctLeft, y+0.5, rctRight, y+0.5, p.rDim, 1, `stroke-dasharray="1 1"`)
			y += 1 + 10
		} else {
			y += 6
		}
		nameCells := rctCells(13.5, 0, 0)
		if r.private {
			nameCells = rctCells(13.5, 0, 62)
			bx, by := rctRight-54, y+(20.25-17)/2
			s.rect(bx+0.5, by+0.5, 53, 16, 0, "none", fmt.Sprintf(`stroke="%s" stroke-width="1"`, p.rInk))
			s.text(bx+6, baseline(by+1, 15, 10), 10, "", "", ink("PRIVATE"))
		}
		s.text(rctLeft, baseline(y, 20.25, 13.5), 13.5, "", `font-weight="700"`, ink(fit(r.name, nameCells)))
		y += 20.25
		s.text(rctLeft, baseline(y, rctSmallH, rctSmall), rctSmall, "", "", dim(fit(r.summary, rctCells(rctSmall, 0, 0))))
		y += rctSmallH + 4
		for _, it := range r.items {
			y = receiptItem(s, p, it, y)
		}
		if r.more > 0 {
			y += 2
			s.text(rctLeft, baseline(y, rctSmallH, rctSmall), rctSmall, "", "", dim("… +"+strconv.Itoa(r.more)+" more items"))
			y += rctSmallH
		}
		if len(r.releases) > 0 {
			y = receiptReleases(s, p, r.releases, y)
		}
		y += 8
	}
	if v.moreRepos > 0 {
		y += 6
		s.text(rctMid, baseline(y, rctSmallH, rctSmall), rctSmall, "middle", "", dim("+"+strconv.Itoa(v.moreRepos)+" more repositories"))
		y += rctSmallH
	}
	y = dashRule(s, p, y)

	// totals
	sum := v.sum
	commits := sum.PRCommits + sum.DirectCommits
	for _, row := range [][2]string{
		{"REPOS", strconv.Itoa(sum.ActiveRepos)},
		{"PULL REQUESTS", fmt.Sprintf("%d (%d merged)", sum.PRsAuthored, sum.PRsMerged)},
		{"REVIEWS", strconv.Itoa(sum.PRsReviewed)},
		{"COMMITS", fmt.Sprintf("%d (%d PR · %d direct)", commits, sum.PRCommits, sum.DirectCommits)},
		{"ISSUES", strconv.Itoa(sum.Issues)},
		{"RELEASES", strconv.Itoa(sum.Releases)},
	} {
		s.text(rctLeft, baseline(y, rctLineH, rctSize), rctSize, "", "", ink(row[0]))
		s.text(rctRight, baseline(y, rctLineH, rctSize), rctSize, "end", "", ink(row[1]))
		y += rctLineH
	}
	y = doubleRule(s, p, y+12) + 12
	s.text(rctLeft, baseline(y, 22.5, 15), 15, "", `font-weight="700"`, ink("TOTAL DIFF"))
	s.text(rctRight, baseline(y, 22.5, 15), 15, "end", `font-weight="700"`, ink("+"+k(sum.Additions)+" / "+minus+k(sum.Deletions)))
	y = doubleRule(s, p, y+22.5+12) + 16

	// barcode + footer
	barcode(s, p.rInk, v.user+"|"+v.order, y)
	y += 46 + 10
	s.text(rctMid, baseline(y, rctSmallH, rctSmall), rctSmall, "middle", "", dim(fit("github.com/"+v.user, rctCells(rctSmall, 0, 0))))
	y += rctSmallH + 2
	spaced(s, "THANK YOU FOR SHIPPING", y+4, rctLineH, rctSize, 0.14, p.rInk, 700)
	y += 4 + rctLineH + 4 + 2
	s.text(rctMid, baseline(y, rctSmallH, rctSmall), rctSmall, "middle", "", dim(footerText))
	y += rctSmallH + 34

	return paperDoc(s, p, y)
}

// receiptItem draws a two-line item (title + kind/state) with the diff "price".
func receiptItem(s *svg, p palette, it item, top float64) float64 {
	head := "#" + strconv.Itoa(it.no) + " " + it.title
	if it.kind == "commit" {
		head = it.sha + " " + it.title
	}
	meta := receiptKind[it.kind]
	if it.state != "" {
		meta += " · " + it.state
	}
	if it.by != "" {
		meta += " · @" + it.by
	}
	y := top + 4
	price := "1"
	if it.hasDiff {
		price = "+" + n(it.add) + " " + minus + n(it.del)
	}
	// Price sits on the title row; the kind line below can use the full width.
	reserve := textW(price, 12) + 16
	base := baseline(y, rctLineH, rctSize)
	s.text(rctLeft, base, rctSize, "", "", span{text: fit(head, rctCells(rctSize, 0, reserve)), fill: p.rInk})
	s.text(rctRight, base, 12, "end", `font-weight="600"`, span{text: price, fill: p.rInk})
	s.text(rctLeft, baseline(y+rctLineH, rctLineH, rctSize), 10.5, "", `letter-spacing="0.42"`, span{text: fit(meta, rctCells(10.5, 0.42, 0)), fill: p.rDim})
	return top + 4 + 2*rctLineH + 4
}

// receiptReleases draws a compact single-line release footer at the bottom of a repo.
func receiptReleases(s *svg, p palette, rels []string, top float64) float64 {
	y := top + 4
	base := baseline(y, rctLineH, rctSize)
	label := releaseLabel(len(rels))
	labelW := float64(len(label)) * (10.5*cellW + 0.42)
	tagX := rctLeft + labelW + 10
	count := "×" + strconv.Itoa(len(rels))
	reserve := textW(count, 12) + 14
	avail := rctRight - reserve - tagX
	maxCells := int(avail / (rctSize * cellW))
	shown, hidden := fitReleaseTags(rels, maxCells, 0)

	s.text(rctLeft, base, 10.5, "", `letter-spacing="0.42"`, span{text: label, fill: p.rDim})
	spans := []span{{text: strings.Join(shown, ", "), fill: p.rInk}}
	if hidden > 0 {
		spans = append(spans, span{text: ", +" + strconv.Itoa(hidden), fill: p.rDim})
	}
	s.text(tagX, base, rctSize, "", "", spans...)
	s.text(rctRight, base, 12, "end", `font-weight="600"`, span{text: count, fill: p.rInk})
	return top + 4 + rctLineH + 4
}

// rctCells is how many monospace cells fit in the paper, after reserve px on the right.
// extra is added to each cell (CSS letter-spacing).
func rctCells(size, extra, reserve float64) int {
	n := int((rctRight - rctLeft - reserve) / (size*cellW + extra))
	if n < 4 {
		return 4
	}
	return n
}

// spaced draws centred letter-spaced text. Each glyph is placed on its own so the
// spacing does not depend on renderer support for letter-spacing, and font
// ligatures (e.g. "***") stay off like they do in browsers with letter-spacing.
// CSS letter-spacing also trails the last glyph, which the width includes.
func spaced(s *svg, t string, top, lineH, size, em float64, fill string, weight int) {
	ls := size * em
	max := int((rctRight - rctLeft) / (size*cellW + ls))
	t = fit(t, max)
	x := rctMid - float64(cells(t))*(size*cellW+ls)/2
	y := baseline(top, lineH, size)
	for _, r := range t {
		if r != ' ' {
			s.text(x, y, size, "", "", span{text: string(r), fill: fill, weight: weight})
		}
		x += float64(cells(string(r))) * (size*cellW + ls)
	}
}

func dashRule(s *svg, p palette, y float64) float64 {
	y += 12
	s.line(rctLeft, crisp(y), rctRight, crisp(y), p.rDim, 1, `stroke-dasharray="3 3"`)
	return y + 1 + 12
}

// doubleRule draws `border-top: 3px double` and returns the y below it.
func doubleRule(s *svg, p palette, y float64) float64 {
	s.line(rctLeft, crisp(y), rctRight, crisp(y), p.rInk, 1, "")
	s.line(rctLeft, crisp(y)+2, rctRight, crisp(y)+2, p.rInk, 1, "")
	return y + 3
}

// crisp snaps a 1px horizontal line to the pixel grid.
func crisp(y float64) float64 { return math.Floor(y) + 0.5 }

// barcode draws 46 bars from a linear congruential sequence seeded by seed, so the
// same recap always gets the same barcode.
func barcode(s *svg, fill, seed string, top float64) {
	h := fnv.New32a()
	_, _ = h.Write([]byte(seed))
	x := int(h.Sum32() % 233280)
	type bar struct{ w, m int }
	bars := make([]bar, 46)
	total := 0
	for i := range bars {
		x = (x*9301 + 49297) % 233280
		bars[i] = bar{1 + x%4, 1 + (x>>3)%3}
		total += bars[i].w + bars[i].m
	}
	bx := rctMid - float64(total)/2
	for _, b := range bars {
		s.rect(bx, top, float64(b.w), 46, 0, fill, "")
		bx += float64(b.w + b.m)
	}
}

// paperDoc wraps the receipt body: background, paper shadow, and the paper with
// zigzag torn edges. paperBottom is the bottom y of the paper.
func paperDoc(body *svg, p palette, paperBottom float64) []byte {
	h := paperBottom + rctPadY
	out := &svg{images: body.images}
	path := paperPath(rctPadX, rctPadY, rctPaperW, paperBottom)
	out.blurFilter("paper-shadow", 12)
	out.defs.Write(body.defs.Bytes())
	out.rect(0, 0, rctW, h, 14, p.rBack, "")
	out.printf(`<path d="%s" fill="#000000" fill-opacity="0.18" transform="translate(0 10)" filter="url(#paper-shadow)"/>`+"\n", path)
	out.printf(`<path d="%s" fill="%s"/>`+"\n", path, p.rPaper)
	out.body.Write(body.body.Bytes())
	return out.bytes(rctW, h)
}

// paperPath outlines the paper with 16px-wide, 8px-deep teeth on the top and bottom
// edges, centred like the CSS mask (`top` / `bottom` = horizontally centred tiles).
func paperPath(x0, top, w, bottom float64) string {
	tile := 2 * rctZig
	start := mod(w/2-rctZig, tile) - tile // first valley, relative to x0
	edge := func(x float64) float64 {     // tooth depth below the top line at x
		d := mod(x-start, tile)
		if d > rctZig {
			d = tile - d
		}
		return rctZig - d
	}
	xs := []float64{0}
	for vx := start; vx < w; vx += rctZig {
		if vx > 0 {
			xs = append(xs, vx)
		}
	}
	xs = append(xs, w)
	var b strings.Builder
	for i, x := range xs {
		cmd := "L"
		if i == 0 {
			cmd = "M"
		}
		fmt.Fprintf(&b, "%s%s %s ", cmd, f(x0+x), f(top+edge(x)))
	}
	for i := len(xs) - 1; i >= 0; i-- {
		fmt.Fprintf(&b, "L%s %s ", f(x0+xs[i]), f(bottom-edge(xs[i])))
	}
	b.WriteString("Z")
	return b.String()
}

func mod(a, m float64) float64 {
	r := a - m*float64(int(a/m))
	if r < 0 {
		r += m
	}
	return r
}
