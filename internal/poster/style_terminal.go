package poster

import (
	"strconv"
	"strings"
)

// Terminal style (screens.js termPoster): the output of one `gh recap` run.
const (
	termSize    = 13.5
	termLineH   = termSize * 1.7
	termPadTop  = 18.0
	termPadBot  = 22.0
	termGap     = 12.0
	termRepoTop = 8.0
	termX       = winPad + 22
	termRight   = winPad + winW - 22

	// .t-item grid: 26px tree, 92px badge, 52px number, title, right; 8px gaps.
	termTreeX   = termX + 2
	termBadgeX  = termTreeX + 26 + 8
	termNoX     = termBadgeX + 92 + 8
	termTitleX  = termNoX + 52 + 8
	termBadgeSz = 11.0
	termBadgeH  = 18.0
)

var termMaxCell = cellCount(termRight-termX, termSize)

type termRow struct {
	h    float64
	draw func(s *svg, top float64)
}

func renderTerminal(v view, p palette, o Options) []byte {
	dim := func(t string) span { return span{text: t, fill: p.dim} }
	fg := func(t string) span { return span{text: t, fill: p.fg} }
	var rows []termRow
	line := func(sp ...span) {
		rows = append(rows, termRow{termLineH, func(s *svg, top float64) {
			s.text(termX, baseline(top, termLineH, termSize), termSize, "", "", fitSpans(sp, termMaxCell)...)
		}})
	}
	gap := func() { rows = append(rows, termRow{termGap, func(*svg, float64) {}}) }
	prompt := []span{{text: "➜", fill: p.green}, fg(" "), {text: "~", fill: p.blue}, fg(" ")}

	title := "GitHub Recap"
	if o.Title != "" {
		title = o.Title
	}
	s := v.sum
	line(append(prompt, fg(o.Command))...)
	line(span{text: title, fill: p.fg, weight: 700}, fg(" "), dim("·"), fg(" "), span{text: "@" + v.user, fill: p.purple}, fg(" "), dim("· "+v.termDate))
	line(dim(plural(s.ActiveRepos, "repo", "repos")+" · "+plural(s.PRsAuthored, "PR", "PRs")+" ("+strconv.Itoa(s.PRsMerged)+" merged) · "+
		plural(s.PRsReviewed, "review", "reviews")+" · "+plural(s.PRCommits+s.DirectCommits, "commit", "commits")+" · "+
		plural(s.Issues, "issue", "issues")+" · "+plural(s.Releases, "release", "releases")+" · "),
		span{text: "+" + n(s.Additions), fill: p.green}, fg(" "), span{text: minus + n(s.Deletions), fill: p.red})
	gap()

	if len(v.repos) == 0 {
		line(dim("No GitHub activity found in this time range."))
	}
	for _, r := range v.repos {
		head := []span{{text: r.name, fill: p.blue, weight: 600}}
		if r.private {
			head = append(head, fg(" "), dim("[private]"))
		}
		head = append(head, fg(" "), dim(r.summary))
		rows = append(rows, termRow{termRepoTop + termLineH, func(s *svg, top float64) {
			s.text(termX, baseline(top+termRepoTop, termLineH, termSize), termSize, "", "", fitSpans(head, termMaxCell)...)
		}})
		for x, it := range r.items {
			last := x == len(r.items)-1 && r.more == 0 && len(r.releases) == 0
			rows = append(rows, termRow{termLineH, func(s *svg, top float64) { termItem(s, p, it, last, top) }})
		}
		if r.more > 0 {
			more := "… +" + strconv.Itoa(r.more) + " more items"
			tree := "└─"
			if len(r.releases) > 0 {
				tree = "├─"
			}
			rows = append(rows, termRow{termLineH, func(s *svg, top float64) {
				y := baseline(top, termLineH, termSize)
				s.text(termTreeX, y, termSize, "", "", dim(tree))
				s.text(termBadgeX, y, termSize, "", "", dim(more))
			}})
		}
		if len(r.releases) > 0 {
			rels := r.releases
			rows = append(rows, termRow{termLineH, func(s *svg, top float64) { termReleases(s, p, rels, top) }})
		}
	}
	if v.moreRepos > 0 {
		line(dim("+" + strconv.Itoa(v.moreRepos) + " more repositories"))
	}
	gap()
	rows = append(rows, termRow{termLineH, func(s *svg, top float64) {
		s.text(termX, baseline(top, termLineH, termSize), termSize, "", "", prompt...)
		s.rect(termX+4*termSize*cellW, top+2, 9, 17, 0, p.fg, "") // static block cursor
	}})

	contentH := termPadTop + termPadBot
	for _, r := range rows {
		contentH += r.h
	}
	return windowPoster(p, contentH, fitTitle(v.user+"@github: ~"), "", "terminal · "+string(o.Theme), func(s *svg, top float64) {
		y := top + termPadTop
		for _, r := range rows {
			r.draw(s, y)
			y += r.h
		}
	})
}

// termItem draws one tree row: branch, badge, #number, title, and diff/author.
func termItem(s *svg, p palette, it item, last bool, top float64) {
	y := baseline(top, termLineH, termSize)
	tree := "├─"
	if last {
		tree = "└─"
	}
	s.text(termTreeX, y, termSize, "", "", span{text: tree, fill: p.dim})

	if it.kind == "commit" {
		s.text(termBadgeX, y, 13, "", "", span{text: it.sha, fill: p.warn})
	} else {
		label, fill := termBadge(p, it)
		bw := 12 + textW(label, termBadgeSz)
		bt := top + (termLineH-termBadgeH)/2
		s.rect(termBadgeX, bt, bw, termBadgeH, 3, fill, "")
		s.text(termBadgeX+6, baseline(bt, termBadgeH, termBadgeSz), termBadgeSz, "", `font-weight="700"`, span{text: label, fill: p.bg})
	}
	if it.no > 0 {
		s.text(termNoX, y, termSize, "", "", span{text: "#" + strconv.Itoa(it.no), fill: p.dim})
	}

	var right []span
	switch {
	case it.hasDiff:
		right = []span{{text: "+" + n(it.add), fill: p.green}, {text: " ", fill: p.fg}, {text: minus + n(it.del), fill: p.red}}
	case it.by != "":
		right = []span{{text: "@" + it.by, fill: p.dim}}
	}
	rightCells := 0
	for _, sp := range right {
		rightCells += cells(sp.text)
	}
	if len(right) > 0 {
		s.text(termRight, y, termSize, "end", "", right...)
	}
	title := it.title
	titleW := termRight - termTitleX - 8 - float64(rightCells)*termSize*cellW
	maxTitle := int(titleW / (termSize * cellW))
	if cells(title) > maxTitle {
		maxTitle-- // emoji glyphs run slightly wider than two cells; keep a gap before the diff column
	}
	s.text(termTitleX, y, termSize, "", "", span{text: fit(title, maxTitle), fill: p.fg})
}

// termReleases draws the single-line release footer at the bottom of a repo tree.
func termReleases(s *svg, p palette, rels []string, top float64) {
	y := baseline(top, termLineH, termSize)
	s.text(termTreeX, y, termSize, "", "", span{text: "└─", fill: p.dim})

	label := releaseLabel(len(rels))
	bw := 12 + textW(label, termBadgeSz)
	bt := top + (termLineH-termBadgeH)/2
	s.rect(termBadgeX, bt, bw, termBadgeH, 3, p.purple, "")
	s.text(termBadgeX+6, baseline(bt, termBadgeH, termBadgeSz), termBadgeSz, "", `font-weight="700"`, span{text: label, fill: p.bg})

	count := "×" + strconv.Itoa(len(rels))
	s.text(termRight, y, termSize, "end", "", span{text: count, fill: p.purple})

	tagX := termBadgeX + bw + 10
	avail := termRight - tagX - 12 - textW(count, termSize)
	maxCells := int(avail / (termSize * cellW))
	shown, hidden := fitReleaseTags(rels, maxCells, 0)

	spans := []span{{text: strings.Join(shown, ", "), fill: p.fg}}
	if hidden > 0 {
		spans = append(spans, span{text: ", +" + strconv.Itoa(hidden), fill: p.dim})
	}
	s.text(tagX, y, termSize, "", "", spans...)
}

func termBadge(p palette, it item) (string, string) {
	switch it.kind {
	case "pr":
		switch it.state {
		case "MERGED":
			return it.state, p.purple
		case "OPEN":
			return it.state, p.green
		case "CLOSED":
			return it.state, p.red
		}
		return it.state, p.dim
	case "review":
		return "REVIEW", p.green
	default:
		if it.state == "CLOSED" {
			return "ISSUE", p.purple
		}
		return "ISSUE", p.warn
	}
}
