package poster

import (
	"fmt"
	"math"
)

// Window chrome shared by the code and terminal styles (.p-code / .p-term / .win in
// screens.css): 1200 wide, 44px padding, a 40px title bar, and a footer line.
const (
	winPosterW = 1200.0
	winPad     = 44.0
	winW       = winPosterW - 2*winPad
	winBarH    = 40.0
	footGap    = 14.0
	footLineH  = 14.5
	footPadBot = 18.0
)

// windowPoster draws the outer gradient, the window frame with its title bar, and the
// footer. body is drawn inside the window below the bar; its origin is the window's
// top-left corner plus the bar height.
func windowPoster(p palette, contentH float64, title, side, footRight string, body func(s *svg, top float64)) []byte {
	s := &svg{}
	winH := winBarH + contentH
	h := winPad + winH + footGap + footLineH + footPadBot

	// background: linear-gradient(135deg, back2, back)
	dx, dy := math.Sin(135*math.Pi/180), -math.Cos(135*math.Pi/180)
	half := (winPosterW*math.Abs(dx) + h*math.Abs(dy)) / 2
	cx, cy := winPosterW/2, h/2
	fmt.Fprintf(&s.defs, `<linearGradient id="bg" gradientUnits="userSpaceOnUse" x1="%s" y1="%s" x2="%s" y2="%s"><stop offset="0" stop-color="%s"/><stop offset="1" stop-color="%s"/></linearGradient>`+"\n",
		f(cx-dx*half), f(cy-dy*half), f(cx+dx*half), f(cy+dy*half), p.back2, p.back)
	s.blurFilter("win-shadow", 20)
	fmt.Fprintf(&s.defs, `<clipPath id="win-clip"><rect x="%s" y="%s" width="%s" height="%s" rx="12"/></clipPath>`+"\n", f(winPad), f(winPad), f(winW), f(winH))

	s.rect(0, 0, winPosterW, h, 14, "url(#bg)", "")
	// box-shadow: 0 0 0 1px line, 0 18px 40px rgba(0,0,0,.25)
	s.rect(winPad, winPad+18, winW, winH, 12, "#000000", `fill-opacity="0.25" filter="url(#win-shadow)"`)
	s.rect(winPad-1, winPad-1, winW+2, winH+2, 13, p.line, "")

	s.printf(`<g clip-path="url(#win-clip)">` + "\n")
	s.rect(winPad, winPad, winW, winH, 0, p.bg, "")
	s.rect(winPad, winPad, winW, winBarH, 0, p.bar, "")
	s.line(winPad, winPad+winBarH-0.5, winPad+winW, winPad+winBarH-0.5, p.line, 1, "")
	dotY := winPad + winBarH/2
	for i, c := range []string{dotRed, dotYellow, dotGreen} {
		s.printf(`<circle cx="%s" cy="%s" r="6" fill="%s"/>`+"\n", f(winPad+22+float64(i)*20), f(dotY), c)
	}
	barText := baseline(dotY-8, 16, 12)
	s.text(winPosterW/2, barText, 12, "middle", "", span{text: title, fill: p.dim})
	s.text(winPad+winW-16, barText, 12, "end", "", span{text: side, fill: p.dim})
	body(s, winPad+winBarH)
	s.printf("</g>\n")

	footY := baseline(winPad+winH+footGap, footLineH, 11)
	s.text(winPad+4, footY, 11, "", "", span{text: footerText, fill: p.dim})
	s.text(winPosterW-winPad-4, footY, 11, "end", "", span{text: footRight, fill: p.dim})
	return s.bytes(winPosterW, h)
}

// fitTitle keeps a centred bar title clear of the traffic-light dots.
func fitTitle(s string) string {
	// Centred 12px title, clear of the traffic lights and the side label.
	return fit(s, cellCount(winW-240, 12))
}
