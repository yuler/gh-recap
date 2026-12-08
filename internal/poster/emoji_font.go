package poster

import (
	"encoding/base64"
	"encoding/binary"
	"os"
	"os/exec"
	"strings"
	"sync"
)

// emojiFor resolves a color bitmap for r. Tests replace it.
var emojiFor = notoEmoji

// emojiBitmap is one CBDT format-17 glyph: a PNG plus its placement metrics.
// ppem is the strike's pixels-per-em. bearingY is how far the bitmap top sits
// above the baseline, in font units.
type emojiBitmap struct {
	png       []byte
	w, h      int
	bearingX  int
	bearingY  int
	ppem      int
	uriOnce   sync.Once
	cachedURI string
}

func (g *emojiBitmap) uri() string {
	g.uriOnce.Do(func() {
		g.cachedURI = "data:image/png;base64," + base64.StdEncoding.EncodeToString(g.png)
	})
	return g.cachedURI
}

var (
	emojiLoad sync.Once
	emojiFace *emojiFont
)

func notoEmoji(r rune) *emojiBitmap {
	emojiLoad.Do(func() { emojiFace = openEmojiFont(findEmojiFont()) })
	if emojiFace == nil {
		return nil
	}
	return emojiFace.get(r)
}

type emojiFont struct {
	ppem   int
	cbdt   []byte
	cmap   []cmapSpan
	ranges []glyphRun
	mu     sync.Mutex
	cache  map[rune]*emojiBitmap
}

type cmapSpan struct {
	start, end rune
	glyph      int
}

type glyphRun struct {
	first, last int
	dataOff     uint32
	offs        []uint32
}

func (f *emojiFont) get(r rune) *emojiBitmap {
	f.mu.Lock()
	defer f.mu.Unlock()
	if g, ok := f.cache[r]; ok {
		return g
	}
	g := f.lookup(r)
	f.cache[r] = g
	return g
}

func (f *emojiFont) lookup(r rune) *emojiBitmap {
	gid, ok := f.glyphID(r)
	if !ok {
		return nil
	}
	for _, run := range f.ranges {
		if gid < run.first || gid > run.last {
			continue
		}
		i := gid - run.first
		if i+1 >= len(run.offs) {
			return nil
		}
		start := int(run.dataOff) + int(run.offs[i])
		end := int(run.dataOff) + int(run.offs[i+1])
		if start < 0 || end > len(f.cbdt) || end < start+9 {
			return nil
		}
		blob := f.cbdt[start:end]
		n := int(binary.BigEndian.Uint32(blob[5:9]))
		if n < 8 || 9+n > len(blob) {
			return nil
		}
		png := blob[9 : 9+n]
		if len(png) < 8 || string(png[:8]) != "\x89PNG\r\n\x1a\n" {
			return nil
		}
		return &emojiBitmap{
			png:      append([]byte(nil), png...),
			w:        int(blob[1]),
			h:        int(blob[0]),
			bearingX: int(int8(blob[2])),
			bearingY: int(int8(blob[3])),
			ppem:     f.ppem,
		}
	}
	return nil
}

func (f *emojiFont) glyphID(r rune) (int, bool) {
	lo, hi := 0, len(f.cmap)
	for lo < hi {
		mid := (lo + hi) / 2
		sp := f.cmap[mid]
		if r < sp.start {
			hi = mid
			continue
		}
		if r > sp.end {
			lo = mid + 1
			continue
		}
		return sp.glyph + int(r-sp.start), true
	}
	return 0, false
}

func findEmojiFont() string {
	for _, p := range []string{
		"/usr/share/fonts/noto/NotoColorEmoji.ttf",
		"/usr/share/fonts/truetype/noto/NotoColorEmoji.ttf",
		"/usr/share/fonts/google-noto-color-emoji/NotoColorEmoji.ttf",
	} {
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
			return p
		}
	}
	out, err := exec.Command("fc-match", "-f", "%{family}\n%{file}", "Noto Color Emoji").Output()
	if err != nil {
		return ""
	}
	family, file, ok := strings.Cut(strings.TrimSpace(string(out)), "\n")
	if !ok || !strings.Contains(strings.ToLower(family), "emoji") {
		return ""
	}
	if fi, err := os.Stat(file); err == nil && !fi.IsDir() {
		return file
	}
	return ""
}

func openEmojiFont(path string) *emojiFont {
	if path == "" {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	tables := sfntTables(data)
	cbdt, ok1 := tables["CBDT"]
	cblc, ok2 := tables["CBLC"]
	cmap, ok3 := tables["cmap"]
	if !ok1 || !ok2 || !ok3 {
		return nil
	}
	face := &emojiFont{cbdt: cbdt, cache: map[rune]*emojiBitmap{}}
	if !face.parseCmap(cmap) || !face.parseCBLC(cblc) {
		return nil
	}
	return face
}

func sfntTables(data []byte) map[string][]byte {
	if len(data) < 12 {
		return nil
	}
	n := int(binary.BigEndian.Uint16(data[4:6]))
	out := make(map[string][]byte, n)
	for i := 0; i < n; i++ {
		rec := 12 + i*16
		if rec+16 > len(data) {
			return out
		}
		tag := string(data[rec : rec+4])
		off := int(binary.BigEndian.Uint32(data[rec+8 : rec+12]))
		ln := int(binary.BigEndian.Uint32(data[rec+12 : rec+16]))
		if off < 0 || ln < 0 || off+ln > len(data) {
			continue
		}
		out[tag] = data[off : off+ln]
	}
	return out
}

func (f *emojiFont) parseCmap(cmap []byte) bool {
	if len(cmap) < 4 {
		return false
	}
	n := int(binary.BigEndian.Uint16(cmap[2:4]))
	var sub []byte
	for i := 0; i < n; i++ {
		rec := 4 + i*8
		if rec+8 > len(cmap) {
			return false
		}
		plat := binary.BigEndian.Uint16(cmap[rec : rec+2])
		enc := binary.BigEndian.Uint16(cmap[rec+2 : rec+4])
		off := int(binary.BigEndian.Uint32(cmap[rec+4 : rec+8]))
		if off < 0 || off+16 > len(cmap) {
			continue
		}
		format := binary.BigEndian.Uint16(cmap[off : off+2])
		if format == 12 && (plat == 3 && enc == 10 || plat == 0) {
			sub = cmap[off:]
			break
		}
	}
	if len(sub) < 16 {
		return false
	}
	if n := int(binary.BigEndian.Uint32(sub[4:8])); n < len(sub) {
		sub = sub[:n]
	}
	groups := int(binary.BigEndian.Uint32(sub[12:16]))
	if 16+groups*12 > len(sub) {
		return false
	}
	f.cmap = make([]cmapSpan, 0, groups)
	for i := 0; i < groups; i++ {
		p := 16 + i*12
		start := binary.BigEndian.Uint32(sub[p : p+4])
		end := binary.BigEndian.Uint32(sub[p+4 : p+8])
		glyph := binary.BigEndian.Uint32(sub[p+8 : p+12])
		f.cmap = append(f.cmap, cmapSpan{start: rune(start), end: rune(end), glyph: int(glyph)})
	}
	return len(f.cmap) > 0
}

func (f *emojiFont) parseCBLC(cblc []byte) bool {
	if len(cblc) < 8 {
		return false
	}
	strikes := int(binary.BigEndian.Uint32(cblc[4:8]))
	if strikes < 1 || 8+48 > len(cblc) {
		return false
	}
	// Use the first strike. Noto Color Emoji ships a single 109px strike.
	bs := cblc[8:56]
	arrOff := int(binary.BigEndian.Uint32(bs[0:4]))
	nidx := int(binary.BigEndian.Uint32(bs[8:12]))
	f.ppem = int(bs[44])
	if f.ppem == 0 || arrOff < 0 || arrOff+nidx*8 > len(cblc) {
		return false
	}
	for i := 0; i < nidx; i++ {
		p := arrOff + i*8
		first := int(binary.BigEndian.Uint16(cblc[p : p+2]))
		last := int(binary.BigEndian.Uint16(cblc[p+2 : p+4]))
		add := int(binary.BigEndian.Uint32(cblc[p+4 : p+8]))
		sub := arrOff + add
		if sub+8 > len(cblc) {
			continue
		}
		indexFmt := binary.BigEndian.Uint16(cblc[sub : sub+2])
		imageFmt := binary.BigEndian.Uint16(cblc[sub+2 : sub+4])
		dataOff := binary.BigEndian.Uint32(cblc[sub+4 : sub+8])
		if indexFmt != 1 || imageFmt != 17 || last < first {
			continue
		}
		count := last - first + 2 // offsets plus the end sentinel
		if sub+8+count*4 > len(cblc) {
			continue
		}
		offs := make([]uint32, count)
		for j := 0; j < count; j++ {
			q := sub + 8 + j*4
			offs[j] = binary.BigEndian.Uint32(cblc[q : q+4])
		}
		f.ranges = append(f.ranges, glyphRun{first: first, last: last, dataOff: dataOff, offs: offs})
	}
	return len(f.ranges) > 0
}
