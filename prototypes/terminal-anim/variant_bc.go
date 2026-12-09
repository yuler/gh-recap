// PROTOTYPE — Variant B (runner on a contribution track, log on top) and
// Variant C (boat at sea, speech bubble + horizontal ticker).
package main

import (
	"fmt"
	"strings"
	"time"
)

// ---------- B ----------

var greens = []string{cG1, cG2, cG3, cG4}

func renderB(st State, width int) []string {
	tw := min(width-2, 64)
	catW := 9
	x := int(progress(st) * float64(tw-catW-3))

	var out []string
	if st.Phase == "fetch" {
		log := recentLog(st, 3)
		for len(log) < 3 {
			log = append([]string{""}, log...)
		}
		out = append(out, log...)
	} else {
		out = append(out, "", "", posterMilestones(st))
	}
	out = append(out, stageLine(st)+dim("  "+secs(st.Elapsed)), "")

	legs := []string{"  /   \\", "   |\\  ", "   >\\  ", "  /|   "}[st.Frame/2%4]
	carry := ""
	if st.Phase == "poster" {
		carry = cPaper + "▤" + reset
	}
	flag := cGreen + "|>" + reset
	sp := strings.Repeat(" ", x)
	rest := func(used int) string { return strings.Repeat(" ", max(0, tw-used-2)) }

	out = append(out,
		sp+"  /\\_/\\ "+rest(x+8)+flag,
		sp+" ( "+eyes(st)+" )"+carry+rest(x+8+visWidth(carry))+cGreen+"|"+reset,
		sp+legs+rest(x+7)+cGreen+"|"+reset,
	)
	// ground: contribution-coloured trail behind the runner, grey ahead
	var g strings.Builder
	for i := 0; i < tw; i++ {
		if i < x+3 {
			g.WriteString(greens[(i*7+i/3)%4] + "▀")
		} else {
			g.WriteString(cGray + "▀")
		}
	}
	g.WriteString(reset)
	out = append(out, g.String())
	return out
}

func posterMilestones(st State) string {
	names := []string{"receipt", "code", "terminal"}
	var parts []string
	for i, n := range names {
		switch {
		case i+1 < st.PosterIdx:
			parts = append(parts, cGreen+"[✓] "+n+reset)
		case i+1 == st.PosterIdx:
			parts = append(parts, cCyan+"["+spinFrames[st.Frame%10]+"] "+n+reset)
		default:
			parts = append(parts, dim("[ ] "+n))
		}
	}
	return strings.Join(parts, dim("  ──  "))
}

// ---------- C ----------

func renderC(st State, width int) []string {
	sw := min(width-2, 66)
	boatW := 13
	x := int(progress(st) * float64(sw-boatW-8))
	sp := strings.Repeat(" ", x)

	// speech bubble: fresh event for ~1s, otherwise the live stage
	text := stageLine(st)
	if st.Phase == "fetch" && len(st.Log) > 0 && st.SinceEvt < time.Second {
		text = cBold + cGreen + st.Log[len(st.Log)-1] + reset
	}
	if st.Phase == "poster" {
		text += "  " + progressBar(st.PrintProgress, 10)
	}
	tw := visWidth(text)
	bx := strings.Repeat(" ", max(0, min(x, sw-tw-4)))
	tail := x + 5 - len(bx)
	tail = max(1, min(tail, tw+1))
	out := []string{
		bx + cGray + "╭" + strings.Repeat("─", tw+2) + "╮" + reset,
		bx + cGray + "│ " + reset + text + cGray + " │" + reset,
		bx + cGray + "╰" + strings.Repeat("─", tail) + "┬" + strings.Repeat("─", tw+1-tail) + "╯" + reset,
	}

	// fish jumps out of the water ahead of the boat on each catch
	fishRow := -1
	if st.Catches > 0 && st.SinceEvt < 700*time.Millisecond {
		fishRow = 2 - int(st.SinceEvt/(230*time.Millisecond)) // 2 → 0, rising
	}
	fish := func(row int, line string) string {
		if row != fishRow {
			return line
		}
		return pad(line, x+boatW+2) + cYel + "><>" + reset
	}
	mast := cGray + "|" + reset
	if st.Phase == "poster" {
		mast = cPaper + "▤" + reset
	}
	out = append(out,
		fish(0, sp+"    /\\_/\\  "+mast),
		fish(1, sp+"   ( "+eyes(st)+" ) "+mast),
		fish(2, sp+cGray+" \\_/|_|\\___/"+reset),
	)
	w := wave(sw, st.Frame, cWave)
	out = append(out, w, ticker(st, sw))
	return out
}

func ticker(st State, w int) string {
	if st.Phase == "poster" {
		return dim(fmt.Sprintf("posters %d/%d · %s", st.PosterIdx, st.PosterTotal, secs(st.Elapsed)))
	}
	if len(st.Log) == 0 {
		return dim("casting line… " + secs(st.Elapsed))
	}
	s := strings.Join(st.Log, "  ·  ") + "  ·  "
	r := []rune(s)
	off := (st.Frame / 2) % len(r)
	rot := string(append(r[off:], r[:off]...))
	for visWidth(rot) < w {
		rot += rot
	}
	return dim(runeTrim(rot, w))
}

func runeTrim(s string, w int) string {
	var b strings.Builder
	n := 0
	for _, r := range s {
		rw := visWidth(string(r))
		if n+rw > w {
			break
		}
		b.WriteRune(r)
		n += rw
	}
	return b.String()
}
