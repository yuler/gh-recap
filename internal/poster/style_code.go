package poster

import (
	"strconv"
	"strings"
)

// Code style (screens.js codePoster): the recap written as a TypeScript snippet.
const (
	codeSize   = 13.5
	codeLineH  = codeSize * 1.75
	codePadTop = 18.0
	codePadBot = 20.0
	codeGutter = 36.0 // line numbers, tightened so the snippet starts further left
	codeNumGap = 8.0
	codeRight  = 16.0
	codeNumEnd = winPad + codeGutter - codeNumGap
	codeTextX  = winPad + codeGutter
)

var codeMaxCell = cellCount(winPosterW-winPad-codeRight-codeTextX, codeSize)

type codePen struct{ p palette }

func (c codePen) fg(t string) span   { return span{text: t, fill: c.p.fg} }
func (c codePen) kw(t string) span   { return span{text: t, fill: c.p.sKw} }
func (c codePen) str(t string) span  { return span{text: `"` + t + `"`, fill: c.p.sStr} }
func (c codePen) num(v int) span     { return span{text: strconv.Itoa(v), fill: c.p.sNum} }
func (c codePen) prop(t string) span { return span{text: t, fill: c.p.sNum} }
func (c codePen) fn(t string) span   { return span{text: t, fill: c.p.sFn} }
func (c codePen) ty(t string) span   { return span{text: t, fill: c.p.sTy} }
func (c codePen) com(t string) span  { return span{text: t, fill: c.p.sCom, italic: true} }

// state colours a quoted status string: merged purple, open green, closed red.
func (c codePen) state(st string) span {
	fill := c.p.fg
	switch st {
	case "MERGED":
		fill = c.p.purple
	case "OPEN":
		fill = c.p.green
	case "CLOSED":
		fill = c.p.red
	}
	return span{text: `"` + strings.ToLower(st) + `"`, fill: fill}
}

// diffComment is ` // +a −d` with the numbers in green and red, still italic.
func (c codePen) diffComment(add, del int) []span {
	return []span{c.fg(" "), c.com("// "),
		{text: "+" + n(add), fill: c.p.green, italic: true}, c.com(" "),
		{text: minus + n(del), fill: c.p.red, italic: true}}
}

// prop is `name: value` with an optional trailing separator.
func (c codePen) field(name string, value span, tail string) []span {
	return []span{c.prop(name), c.fg(": "), value, c.fg(tail)}
}

func (c codePen) item(i item, max int) []span {
	switch i.kind {
	case "pr":
		return c.titled(max, "pr", []span{c.num(i.no), c.state(i.state)}, i.title, c.diffComment(i.add, i.del))
	case "commit":
		return c.titled(max, "commit", []span{c.str(i.sha)}, i.title, c.diffComment(i.add, i.del))
	case "review":
		st := span{text: `"` + strings.ToLower(i.state) + `"`, fill: c.p.purple}
		var tail []span
		if i.by != "" {
			tail = []span{c.fg(" "), c.com("// @" + i.by)}
		}
		return c.titled(max, "review", []span{c.num(i.no), st}, i.title, tail)
	default:
		return c.titled(max, "issue", []span{c.num(i.no), c.state(i.state)}, i.title, nil)
	}
}

func (c codePen) releases(rels []string, max int) []span {
	if len(rels) == 1 {
		budget := max - len("release(") - len("),") - 2
		if budget < 1 {
			budget = 1
		}
		return []span{c.fn("release"), c.fg("("), c.str(fit(rels[0], budget)), c.fg("),")}
	}
	comment := "// " + strconv.Itoa(len(rels))
	budget := max - len("releases(") - len("), ") - len(comment)
	shown, hidden := fitReleaseTags(rels, budget, 2)
	out := []span{c.fn("releases"), c.fg("(")}
	for x, tag := range shown {
		if x > 0 {
			out = append(out, c.fg(", "))
		}
		out = append(out, c.str(tag))
	}
	if hidden > 0 {
		out = append(out, c.fg(", "), c.str("+"+strconv.Itoa(hidden)))
	}
	return append(out, c.fg("), "), c.com(comment))
}

// titled is name(head..., "title"), tail. The title fills whatever cells remain on the line.
func (c codePen) titled(max int, name string, head []span, title string, tail []span) []span {
	lead := []span{c.fn(name), c.fg("(")}
	for x, a := range head {
		if x > 0 {
			lead = append(lead, c.fg(", "))
		}
		lead = append(lead, a)
	}
	if len(head) > 0 {
		lead = append(lead, c.fg(", "))
	}
	end := append([]span{c.fg("),")}, tail...)
	used := 2 // the quotes around the title
	for _, sp := range lead {
		used += cells(sp.text)
	}
	for _, sp := range end {
		used += cells(sp.text)
	}
	budget := max - used
	if budget < 1 {
		budget = 1
	}
	return append(append(lead, c.str(fit(title, budget))), end...)
}

func codeLines(v view, c codePen, cmd string) [][]span {
	s := v.sum
	ind := func(depth int, sp ...span) []span { return append([]span{c.fg(strings.Repeat("  ", depth))}, sp...) }
	join := func(parts ...[]span) []span {
		var out []span
		for _, p := range parts {
			out = append(out, p...)
		}
		return out
	}
	L := [][]span{
		{c.com("// $ " + cmd)},
		{c.kw("import type"), c.fg(" { "), c.ty("Recap"), c.fg(" } "), c.kw("from"), c.fg(" "), c.str("gh-recap")},
		{},
		{c.kw("export const"), c.fg(" recap = {")},
		ind(1, c.field("user", c.str("@"+v.user), ",")...),
		ind(1, c.field("window", c.str(v.window), ",")...),
		ind(1, c.prop("summary"), c.fg(": {")),
		ind(2, join(c.field("repos", c.num(s.ActiveRepos), ", "), c.field("prs", c.num(s.PRsAuthored), ", "),
			c.field("merged", c.num(s.PRsMerged), ", "), c.field("reviews", c.num(s.PRsReviewed), ","))...),
		ind(2, join(c.field("commits", c.num(s.PRCommits+s.DirectCommits), ", "), c.field("issues", c.num(s.Issues), ", "),
			c.field("releases", c.num(s.Releases), ","))...),
		ind(2, c.prop("diff"), c.fg(": ["), span{text: "+" + n(s.Additions), fill: c.p.green}, c.fg(", "),
			span{text: minus + n(s.Deletions), fill: c.p.red}, c.fg("],")),
		ind(1, c.fg("},")),
	}
	if len(v.repos) == 0 {
		return append(L, ind(1, c.prop("repos"), c.fg(": {}, "), c.com("// No GitHub activity found in this time range.")),
			[]span{c.fg("} "), c.kw("satisfies"), c.fg(" "), c.ty("Recap")})
	}
	L = append(L, ind(1, c.prop("repos"), c.fg(": {")))
	for _, r := range v.repos {
		note := r.summary
		if r.private {
			note = "private · " + note
		}
		L = append(L, ind(2, c.str(r.name), c.fg(": [ "), c.com("// "+note)))
		for _, i := range r.items {
			L = append(L, ind(3, c.item(i, codeMaxCell-6)...))
		}
		if r.more > 0 {
			L = append(L, ind(3, c.com("// +"+strconv.Itoa(r.more)+" more items")))
		}
		if len(r.releases) > 0 {
			L = append(L, ind(3, c.releases(r.releases, codeMaxCell-6)...))
		}
		L = append(L, ind(2, c.fg("],")))
	}
	if v.moreRepos > 0 {
		L = append(L, ind(2, c.com("// +"+strconv.Itoa(v.moreRepos)+" more repositories")))
	}
	return append(L, ind(1, c.fg("},")), []span{c.fg("} "), c.kw("satisfies"), c.fg(" "), c.ty("Recap")})
}

func renderCode(v view, p palette, o Options) []byte {
	lines := codeLines(v, codePen{p}, o.Command)
	contentH := codePadTop + float64(len(lines))*codeLineH + codePadBot
	title := "recap.ts"
	if o.Title != "" {
		title = o.Title
	}
	return windowPoster(p, contentH, fitTitle(title), "@"+v.user, "code · "+string(o.Theme), func(s *svg, top float64) {
		for x, l := range lines {
			y := baseline(top+codePadTop+float64(x)*codeLineH, codeLineH, codeSize)
			s.text(codeNumEnd, y, codeSize, "end", `fill-opacity="0.55"`, span{text: strconv.Itoa(x + 1), fill: p.dim})
			s.text(codeTextX, y, codeSize, "", "", fitSpans(l, codeMaxCell)...)
		}
	})
}
