package poster

import (
	"bytes"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestTextEmbedsEmojiImage(t *testing.T) {
	prev := emojiFor
	emojiFor = func(r rune) *emojiBitmap {
		if r != '✨' {
			return nil
		}
		return &emojiBitmap{
			png: []byte("\x89PNG\r\n\x1a\n"), w: 136, h: 128, bearingY: 101, ppem: 109,
		}
	}
	t.Cleanup(func() { emojiFor = prev })

	s := &svg{}
	s.text(10, 30, 12.5, "", "", span{text: "✨ hello", fill: "#111"})
	body := s.body.String()
	if !strings.Contains(body, "<image ") || !strings.Contains(body, "> hello</text>") {
		t.Fatalf("emoji line:\n%s", body)
	}
	if !strings.Contains(body, `x="25"`) {
		t.Fatalf("text after emoji should start at x=25:\n%s", body)
	}
	if !bytes.Contains(s.bytes(80, 40), []byte("xmlns:xlink")) {
		t.Fatal("svg root missing xlink namespace")
	}
}

func TestEmojiFontSparkles(t *testing.T) {
	g := notoEmoji('✨')
	if g == nil {
		t.Skip("no supported color emoji font is installed")
	}
	if g.w <= 0 || g.h <= 0 || g.ppem <= 0 || g.bearingY <= 0 {
		t.Fatalf("invalid sparkles metrics: %+v", g)
	}
	if !bytes.HasPrefix(g.png, []byte("\x89PNG\r\n\x1a\n")) {
		t.Fatal("glyph is not a PNG")
	}
}

func TestEmojiRasterKeepsColor(t *testing.T) {
	if notoEmoji('✨') == nil {
		t.Skip("Noto Color Emoji is not installed")
	}
	if _, err := exec.LookPath("rsvg-convert"); err != nil {
		t.Skip("rsvg-convert is not installed")
	}
	s := &svg{}
	s.rect(0, 0, 240, 64, 0, "#f6f3ea", "")
	s.text(16, 40, 16, "", "", span{text: "feat ✨ ship", fill: "#222"})
	dir := t.TempDir()
	svgPath := filepath.Join(dir, "e.svg")
	pngPath := filepath.Join(dir, "e.png")
	if err := os.WriteFile(svgPath, s.bytes(240, 64), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("rsvg-convert", "--zoom", "2", "-o", pngPath, svgPath).CombinedOutput(); err != nil {
		t.Fatalf("rsvg-convert: %v (%s)", err, out)
	}
	f, err := os.Open(pngPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	b := img.Bounds()
	chroma := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, _ := img.At(x, y).RGBA()
			rr, gg, bb := int(r>>8), int(g>>8), int(bl>>8)
			hi, lo := rr, rr
			for _, c := range []int{gg, bb} {
				if c > hi {
					hi = c
				}
				if c < lo {
					lo = c
				}
			}
			if hi-lo > 40 {
				chroma++
			}
		}
	}
	if chroma < 20 {
		t.Fatalf("rasterized emoji has %d colored pixels", chroma)
	}
}
