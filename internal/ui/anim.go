package ui

// Scenes live in scene_fetch.go and scene_poster.go; terminal helpers in tty.go.

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/yuler/gh-recap/internal/github"
)

const (
	cursorHide = "\033[?25l"
	cursorShow = "\033[?25h"
	artHeight  = 7 // every scene is drawn this tall so switching never jumps
	artIndent  = "  "
)

// frameCtx is what a scene needs to draw one frame.
type frameCtx struct {
	frame int
	now   time.Time
}

type scene interface {
	// art is the full multi-line frame.
	art(f frameCtx) []string
	// line is the one-line fallback for small terminals.
	line(f frameCtx) string
	// minWidth is the narrowest terminal the art fits in.
	minWidth() int
}

// Anim is the live, multi-line status animation on stderr: a fishing cat with
// a log of real fetch events, then a printer while posters render. It stays
// silent off-terminal, waits a moment before drawing so fast runs don't
// flash, and erases itself completely on Stop.
//
// Layout, top to bottom: a blank line, the art (fixed height), a blank line,
// then any lines sent through Println. The art stays put while messages pile
// up underneath; on Stop the frame is erased and the messages are written for
// real to their own writers, in order.
type Anim struct {
	out   io.Writer
	delay time.Duration
	tick  time.Duration
	color bool
	size  func() (int, int)
	now   func() time.Time

	mu      sync.Mutex
	running bool
	shown   bool
	height  int // frame lines currently on screen
	frame   int
	started time.Time
	scene   scene
	stop    chan struct{}
	done    chan struct{}
	sig     chan os.Signal
	msgs    []message
}

type message struct {
	w    io.Writer
	line string
}

// NewAnim creates an animation that starts in the fetch scene.
func NewAnim() *Anim {
	a := &Anim{
		out:   os.Stderr,
		delay: 200 * time.Millisecond,
		tick:  80 * time.Millisecond,
		color: colorEnabled(),
		size:  termSize,
		now:   time.Now,
	}
	a.scene = newFetchScene(a.now())
	return a
}

// Start begins animating when stderr is an interactive terminal.
func (a *Anim) Start() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.running || !shouldAnimate() {
		return
	}
	a.running = true
	a.started = a.now()
	a.stop = make(chan struct{})
	a.done = make(chan struct{})
	a.sig = make(chan os.Signal, 1)
	signal.Notify(a.sig, os.Interrupt, syscall.SIGTERM)
	go a.loop()
}

// Stop erases the animation. Safe to call multiple times or before Start.
func (a *Anim) Stop() {
	a.mu.Lock()
	if !a.running {
		a.mu.Unlock()
		return
	}
	a.running = false
	stop, done := a.stop, a.done
	a.mu.Unlock()

	close(stop)
	<-done
	signal.Stop(a.sig)

	a.mu.Lock()
	a.erase()
	if a.shown {
		fmt.Fprint(a.out, cursorShow)
	}
	a.shown = false
	a.flush()
	a.mu.Unlock()
}

// FetchProgress feeds a collector event into the fetch scene.
func (a *Anim) FetchProgress(p github.Progress) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if fs, ok := a.scene.(*fetchScene); ok {
		fs.apply(p, a.now())
	}
}

// Printing switches to (or advances) the poster scene: poster idx of total.
func (a *Anim) Printing(idx, total int, name string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	ps, ok := a.scene.(*posterScene)
	if !ok {
		ps = newPosterScene(a.now())
		a.scene = ps
	}
	ps.next(idx, total, name, a.now())
}

// Println queues a permanent line for w. While animating it is shown under
// the art and written to w on Stop; otherwise it is written straight away.
func (a *Anim) Println(w io.Writer, line string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.running {
		fmt.Fprintln(w, line)
		return
	}
	a.msgs = append(a.msgs, message{w, line})
	if a.shown {
		a.paint()
	}
}

// flush writes queued messages to their writers. Caller holds a.mu.
func (a *Anim) flush() {
	for _, m := range a.msgs {
		fmt.Fprintln(m.w, m.line)
	}
	a.msgs = nil
}

func (a *Anim) loop() {
	defer close(a.done)
	ticker := time.NewTicker(a.tick)
	defer ticker.Stop()
	for {
		select {
		case <-a.stop:
			return
		case s := <-a.sig:
			a.interrupted(s)
			return
		case <-ticker.C:
			a.mu.Lock()
			a.frame++
			if a.shown || a.now().Sub(a.started) >= a.delay {
				a.paint()
			}
			a.mu.Unlock()
		}
	}
}

// interrupted restores the terminal on Ctrl-C, then re-delivers the signal.
func (a *Anim) interrupted(s os.Signal) {
	a.mu.Lock()
	a.erase()
	fmt.Fprint(a.out, cursorShow)
	a.flush()
	a.mu.Unlock()
	signal.Stop(a.sig)
	if p, err := os.FindProcess(os.Getpid()); err == nil && p.Signal(s) == nil {
		return
	}
	os.Exit(130)
}

// paint redraws the current frame in place. Caller holds a.mu.
func (a *Anim) paint() {
	lines := a.frameLines()
	w, _ := a.size()

	var b strings.Builder
	if !a.shown {
		b.WriteString(cursorHide)
		a.shown = true
	}
	a.rewind(&b)
	for i, l := range lines {
		if !a.color {
			l = stripANSI(l)
		}
		b.WriteString(truncate(l, w-1))
		b.WriteString("\033[K")
		if i < len(lines)-1 {
			b.WriteString("\r\n")
		}
	}
	b.WriteString("\033[J")
	a.height = len(lines)
	fmt.Fprint(a.out, b.String())
}

// frameLines lays out the region: blank, art, blank, messages. Small
// terminals get the one-line status plus as many messages as fit.
func (a *Anim) frameLines() []string {
	f := frameCtx{frame: a.frame, now: a.now()}
	w, h := a.size()
	room := h - 1 // keep a spare row so the region never scrolls the screen

	var lines []string
	if w >= a.scene.minWidth() && room >= artHeight+2 {
		art := a.scene.art(f)
		lines = append(lines, "")
		for i := len(art); i < artHeight; i++ {
			lines = append(lines, "")
		}
		for _, l := range art {
			lines = append(lines, artIndent+l)
		}
		if len(a.msgs) > 0 {
			lines = append(lines, "")
		}
	} else {
		lines = []string{a.scene.line(f)}
	}

	msgs := a.msgs
	if keep := room - len(lines); len(msgs) > keep {
		msgs = msgs[len(msgs)-max(0, keep):]
	}
	for _, m := range msgs {
		lines = append(lines, m.line)
	}
	return lines
}

// erase clears the frame and leaves the cursor where it began. Caller holds a.mu.
func (a *Anim) erase() {
	if a.height == 0 {
		return
	}
	var b strings.Builder
	a.rewind(&b)
	b.WriteString("\033[J")
	a.height = 0
	fmt.Fprint(a.out, b.String())
}

func (a *Anim) rewind(b *strings.Builder) {
	if a.height == 0 {
		return
	}
	b.WriteString("\r")
	if a.height > 1 {
		fmt.Fprintf(b, "\033[%dA", a.height-1)
	}
}
