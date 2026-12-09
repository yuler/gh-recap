// PROTOTYPE — Variant A: cat on a dock fishing (fetch) / next to a printer
// (poster), with the event log side-by-side on the right.
package main

import (
	"fmt"
	"strings"
	"time"
)

const aLeftW = 28

func renderA(st State, width int) []string {
	if st.Phase == "poster" {
		return renderAPoster(st)
	}
	e := eyes(st)
	catching := st.Catches > 0 && st.SinceEvt < 650*time.Millisecond
	bobUp := st.Frame/5%2 == 0

	r3tail, bobberInWater := "|", true
	if bobUp {
		r3tail, bobberInWater = cYel+"o"+reset, false
	}
	if catching {
		r3tail, bobberInWater = "", false
	}

	left := []string{
		"             " + cGray + "_.-'|" + reset,
		"  /\\_/\\  " + cGray + "_.-'" + reset + "    |",
		" ( " + e + " )" + cGray + "'" + reset + "        |",
		"  /|_|\\          " + r3tail,
	}
	if catching {
		left[3] = "  /|_|\\         " + cYel + "><>" + reset
	}

	// dock (cols 0-7) + water (cols 8-24); bobber or splash sits under the line at col 17
	seg := make([]byte, 17)
	pat := "~^~-~^^~-~~^-"
	for i := range seg {
		seg[i] = pat[(i+st.Frame/2)%len(pat)]
	}
	mark := cWave + string(seg) + reset
	switch {
	case catching:
		mark = cWave + string(seg[:9]) + reset + cBlue + "*" + reset + cWave + string(seg[10:]) + reset
	case bobberInWater:
		mark = cWave + string(seg[:9]) + reset + cYel + "o" + reset + cWave + string(seg[10:]) + reset
	}
	left = append(left, cGray+"▀▀▀▀▀▀▀▀"+reset+mark)

	right := make([]string, 5)
	log := recentLog(st, 4)
	copy(right[4-len(log):], log)
	right[4] = stageLine(st) + dim("  "+secs(st.Elapsed))
	return sideBySide(left, aLeftW, right)
}

var paperRows = []string{"▬▬ ▬▬▬", "▬▬▬▬ ▬", "▬ ▬▬▬▬", "▬▬▬ ▬▬", "▬▬ ▬ ▬"}

func renderAPoster(st State) []string {
	const rows = 4
	n := int(st.PrintProgress*rows + 0.5)
	paper := func(i int) string {
		k := i - (rows - n) // newest row sits just above the printer slot
		if k < 0 {
			return ""
		}
		return cPaper + "│" + paperRows[(k+st.PosterIdx)%len(paperRows)] + "│" + reset
	}
	led := cGreen + "*" + reset
	if st.Frame/3%2 == 0 {
		led = dim("*")
	}
	left := []string{
		pad("", 11) + paper(0),
		pad("", 11) + paper(1),
		pad("  /\\_/\\", 11) + paper(2),
		pad(" ( "+eyes(st)+" )", 11) + paper(3),
		"  /|_|\\== " + cGray + ".+------+." + reset,
		cGray + "▀▀▀▀▀▀▀▀▀▀|" + reset + " " + led + " ===  " + cGray + "|" + reset,
		cGray + "          '--------'" + reset,
	}
	bar := progressBar(st.PrintProgress, 16)
	right := []string{"", "", "", "", "",
		bar + dim(fmt.Sprintf("  poster %d/%d", st.PosterIdx, st.PosterTotal)),
		stageLine(st)}
	return sideBySide(left, aLeftW, right)
}

func progressBar(p float64, w int) string {
	n := min(w, int(p*float64(w)))
	return cG3 + strings.Repeat("█", n) + reset + cG1 + strings.Repeat("░", w-n) + reset
}
