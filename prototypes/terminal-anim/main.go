// PROTOTYPE — throwaway. Answers: "what should the multi-line fetch / poster
// terminal animation look like?" Three structurally different variants of the
// agreed design (Octocat-ish character + real-event log), driven by a fake
// timeline that mimics `gh recap --poster --style all`.
//
// Run:  go run ./prototypes/terminal-anim        (←/→ or 1-3 switch variant)
package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"golang.org/x/term"
)

const tick = 80 * time.Millisecond

type variant struct {
	key, name string
	render    func(st State, width int) []string
}

var variants = []variant{
	{"A", "Fishing dock · side-by-side log", renderA},
	{"B", "Runner track · log on top", renderB},
	{"C", "Open sea · speech bubble + ticker", renderC},
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--frames" { // static snapshots for review
		tl := buildTimeline()
		for _, v := range variants {
			for _, at := range []int{400, 2100, 3400, 5500, 6500, 8000} {
				st := tl.at(ms(at))
				st.Frame = at / 80
				fmt.Printf("── %s @ %dms (%s) ──\n", v.key, at, st.Phase)
				for _, l := range v.render(st, 80) {
					fmt.Println(l + reset)
				}
			}
		}
		return
	}
	if !term.IsTerminal(int(os.Stdout.Fd())) {
		fmt.Fprintln(os.Stderr, "prototype needs an interactive terminal")
		os.Exit(1)
	}
	old, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	restore := func() {
		term.Restore(int(os.Stdin.Fd()), old)
		fmt.Print("\033[?25h\033[?1049l")
	}
	defer restore()
	fmt.Print("\033[?1049h\033[?25l") // alt screen, hide cursor

	keys := make(chan string, 8)
	go func() {
		buf := make([]byte, 16)
		for {
			n, err := os.Stdin.Read(buf)
			if err != nil {
				close(keys)
				return
			}
			keys <- string(buf[:n])
		}
	}()

	tl := buildTimeline()
	cur, t, frame, paused := 0, time.Duration(0), 0, false
	ticker := time.NewTicker(tick)
	defer ticker.Stop()

	for {
		select {
		case k, ok := <-keys:
			if !ok {
				return
			}
			switch {
			case k == "q" || k == "\x03" || k == "\x1b":
				return
			case strings.Contains(k, "\x1b[C") || k == "l":
				cur = (cur + 1) % len(variants)
			case strings.Contains(k, "\x1b[D") || k == "h":
				cur = (cur + len(variants) - 1) % len(variants)
			case k >= "1" && k <= "3":
				cur = int(k[0] - '1')
			case k == " ":
				paused = !paused
			case k == "r":
				t, frame = 0, 0
			}
		case <-ticker.C:
			if !paused {
				t += tick
				frame++
			}
		}
		draw(tl, variants[cur], t, frame, paused)
	}
}

func draw(tl timeline, v variant, t time.Duration, frame int, paused bool) {
	w, h, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || w < 20 {
		w, h = 80, 24
	}
	st := tl.at(t % tl.loop())
	st.Frame = frame

	var lines []string
	lines = append(lines, dim("$ gh recap --poster --style receipt,code,terminal --theme light"))
	// animation on top at a fixed height, messages pile up underneath
	if st.Done {
		lines = append(lines, st.Above...)
		lines = append(lines, "$ "+boolStr(frame/6%2 == 0, "█", " "))
	} else {
		art := v.render(st, w)
		lines = append(lines, "")
		for i := len(art); i < 9; i++ {
			lines = append(lines, "")
		}
		for _, l := range art {
			lines = append(lines, "  "+l)
		}
		if len(st.Above) > 0 {
			lines = append(lines, "")
			lines = append(lines, st.Above...)
		}
	}

	var b strings.Builder
	b.WriteString("\033[H")
	for _, l := range lines {
		b.WriteString(l + reset + "\033[K\r\n")
	}
	b.WriteString("\033[J")
	b.WriteString(fmt.Sprintf("\033[%d;1H", h))
	b.WriteString(switcherBar(v, w, paused))
	os.Stdout.WriteString(b.String())
}

func switcherBar(v variant, w int, paused bool) string {
	state := ""
	if paused {
		state = "  ⏸ paused"
	}
	s := fmt.Sprintf(" ◀  %s (%s)  ▶   ←/→ 1-3 switch · space pause · r restart · q quit%s ", v.key, v.name, state)
	if pad := w - visWidth(s); pad > 0 {
		s += strings.Repeat(" ", pad)
	}
	return "\033[7m" + s + reset
}

func boolStr(b bool, a, c string) string {
	if b {
		return a
	}
	return c
}
