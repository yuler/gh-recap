package ui

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/mattn/go-isatty"
)

const (
	ansiReset = "\033[0m"
	ansiDim   = "\033[2m"
	ansiCyan  = "\033[36m"
)

// Spinner shows a braille indicator plus a pulsing status label on stderr.
// It stays silent when not attached to an interactive terminal (or when
// GH_SPINNER_DISABLED is set), so piped / JSON usage stays clean.
type Spinner struct {
	out    io.Writer
	msg    string
	frames []string
	delay  time.Duration

	mu      sync.Mutex
	running bool
	stop    chan struct{}
	done    chan struct{}
}

// NewSpinner creates a status indicator that writes to stderr.
func NewSpinner(msg string) *Spinner {
	return &Spinner{
		out:    os.Stderr,
		msg:    msg,
		frames: []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"},
		delay:  80 * time.Millisecond,
	}
}

// Start begins the animation when an interactive terminal is available.
func (s *Spinner) Start() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running || !shouldAnimate() {
		return
	}
	s.running = true
	s.stop = make(chan struct{})
	s.done = make(chan struct{})
	s.paint(0)
	go s.loop()
}

// Stop clears the status line. Safe to call multiple times / before Start.
func (s *Spinner) Stop() {
	s.mu.Lock()
	if !s.running {
		s.mu.Unlock()
		return
	}
	stop := s.stop
	done := s.done
	s.running = false
	s.mu.Unlock()

	close(stop)
	<-done
	fmt.Fprint(s.out, "\r\033[K")
}

func (s *Spinner) loop() {
	defer close(s.done)
	i := 1
	ticker := time.NewTicker(s.delay)
	defer ticker.Stop()

	for {
		select {
		case <-s.stop:
			return
		case <-ticker.C:
			s.paint(i)
			i++
		}
	}
}

func (s *Spinner) paint(i int) {
	frame := s.frames[i%len(s.frames)]
	// Pulse the label about once per ~480ms while the spinner keeps spinning.
	bright := (i/(480/80))%2 == 0
	if bright {
		fmt.Fprintf(s.out, "\r\033[K%s %s%s%s", frame, ansiCyan, s.msg, ansiReset)
		return
	}
	fmt.Fprintf(s.out, "\r\033[K%s %s%s%s%s", frame, ansiDim, ansiCyan, s.msg, ansiReset)
}

func shouldAnimate() bool {
	if spinnerDisabled() {
		return false
	}
	if os.Getenv("GH_FORCE_TTY") != "" {
		return true
	}
	return isTerminal(os.Stderr) || isTerminal(os.Stdout)
}

func spinnerDisabled() bool {
	v, ok := os.LookupEnv("GH_SPINNER_DISABLED")
	if !ok {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "", "0", "false", "no":
		return false
	default:
		return true
	}
}

func isTerminal(f *os.File) bool {
	if f == nil {
		return false
	}
	fd := f.Fd()
	return isatty.IsTerminal(fd) || isatty.IsCygwinTerminal(fd)
}
