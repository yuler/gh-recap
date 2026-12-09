package poster

import (
	"encoding/base64"
	"encoding/binary"
	"io"
	"math"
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

	// sbix fields (Apple Color Emoji .ttc/.ttf), read on demand via ra so the
	// ~190 MB font file is never loaded into memory.
	ra         io.ReaderAt
	sbixStrike int64
	numGlyphs  int
	ascender   int
	descender  int

	mu    sync.Mutex
	cache map[rune]*emojiBitmap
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
	if f.ra != nil {
		return f.lookupSBIX(gid)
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

func (f *emojiFont) lookupSBIX(gid int) *emojiBitmap {
	if gid < 0 || gid >= f.numGlyphs {
		return nil
	}
	var offBuf [8]byte
	if _, err := f.ra.ReadAt(offBuf[:], f.sbixStrike+4+int64(gid)*4); err != nil {
		return nil
	}
	start := binary.BigEndian.Uint32(offBuf[0:4])
	end := binary.BigEndian.Uint32(offBuf[4:8])
	if end <= start || end-start <= 8 {
		return nil
	}
	size := int(end - start)
	if size > 1<<20 { // sanity cap: a single emoji PNG is a few KB
		return nil
	}
	buf := make([]byte, size)
	if _, err := f.ra.ReadAt(buf, f.sbixStrike+int64(start)); err != nil {
		return nil
	}
	ox := int(int16(binary.BigEndian.Uint16(buf[0:2])))
	oy := int(int16(binary.BigEndian.Uint16(buf[2:4])))
	if string(buf[4:8]) != "png " {
		return nil
	}
	png := buf[8:]
	if len(png) < 24 || string(png[:8]) != "\x89PNG\r\n\x1a\n" {
		return nil
	}
	w := int(binary.BigEndian.Uint32(png[16:20]))
	h := int(binary.BigEndian.Uint32(png[20:24]))
	if w <= 0 || h <= 0 {
		return nil
	}
	bearingY := h*8/10 + oy
	if f.ascender > 0 && f.descender < 0 {
		descPx := int(math.Round(float64(f.descender) / float64(f.ascender-f.descender) * float64(h)))
		bearingY = h + oy + descPx
	}
	return &emojiBitmap{
		png:      png,
		w:        w,
		h:        h,
		bearingX: ox,
		bearingY: bearingY,
		ppem:     f.ppem,
	}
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
		"/System/Library/Fonts/Apple Color Emoji.ttc",
		"/Library/Fonts/Apple Color Emoji.ttc",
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

type tableRef struct {
	off int64
	ln  int64
}

func openEmojiFont(path string) *emojiFont {
	if path == "" {
		return nil
	}
	file, err := os.Open(path)
	if err != nil {
		return nil
	}
	fi, err := file.Stat()
	if err != nil || fi.IsDir() {
		_ = file.Close()
		return nil
	}
	tables := readSFNTTableRefs(file, fi.Size())
	if tables == nil {
		_ = file.Close()
		return nil
	}
	cmapRef, okCmap := tables["cmap"]
	if !okCmap {
		_ = file.Close()
		return nil
	}
	cmap, ok := readTable(file, cmapRef)
	if !ok {
		_ = file.Close()
		return nil
	}

	// Prefer CBDT/CBLC (Noto Color Emoji on Linux).
	if cbdtRef, ok1 := tables["CBDT"]; ok1 {
		if cblcRef, ok2 := tables["CBLC"]; ok2 {
			cbdt, okD := readTable(file, cbdtRef)
			cblc, okL := readTable(file, cblcRef)
			_ = file.Close()
			if !okD || !okL {
				return nil
			}
			face := &emojiFont{cbdt: cbdt, cache: map[rune]*emojiBitmap{}}
			if !face.parseCmap(cmap) || !face.parseCBLC(cblc) {
				return nil
			}
			return face
		}
	}

	// Fall back to sbix (Apple Color Emoji on macOS), keeping file open for
	// on-demand glyph reads.
	sbixRef, okSbix := tables["sbix"]
	maxpRef, okMaxp := tables["maxp"]
	if !okSbix || !okMaxp {
		_ = file.Close()
		return nil
	}
	face := &emojiFont{ra: file, cache: map[rune]*emojiBitmap{}}
	if !face.parseCmap(cmap) || !face.parseSBIXHeader(file, sbixRef, maxpRef, tables["hhea"]) {
		_ = file.Close()
		return nil
	}
	return face
}

func readTable(ra io.ReaderAt, ref tableRef) ([]byte, bool) {
	if ref.off < 0 || ref.ln <= 0 || ref.ln > 64<<20 {
		return nil, false
	}
	buf := make([]byte, ref.ln)
	if _, err := ra.ReadAt(buf, ref.off); err != nil {
		return nil, false
	}
	return buf, true
}

func readSFNTTableRefs(ra io.ReaderAt, fileSize int64) map[string]tableRef {
	var hdr [12]byte
	if _, err := ra.ReadAt(hdr[:], 0); err != nil {
		return nil
	}
	var sfntOff int64
	if string(hdr[0:4]) == "ttcf" {
		numFonts := binary.BigEndian.Uint32(hdr[8:12])
		if numFonts == 0 {
			return nil
		}
		var firstOff [4]byte
		if _, err := ra.ReadAt(firstOff[:], 12); err != nil {
			return nil
		}
		sfntOff = int64(binary.BigEndian.Uint32(firstOff[:]))
		if _, err := ra.ReadAt(hdr[:], sfntOff); err != nil {
			return nil
		}
	}
	n := int(binary.BigEndian.Uint16(hdr[4:6]))
	if n == 0 || sfntOff+12+int64(n)*16 > fileSize {
		return nil
	}
	recs := make([]byte, n*16)
	if _, err := ra.ReadAt(recs, sfntOff+12); err != nil {
		return nil
	}
	out := make(map[string]tableRef, n)
	for i := 0; i < n; i++ {
		rec := recs[i*16 : (i+1)*16]
		tag := string(rec[0:4])
		off := int64(binary.BigEndian.Uint32(rec[8:12]))
		ln := int64(binary.BigEndian.Uint32(rec[12:16]))
		if off < 0 || ln < 0 || off+ln > fileSize {
			continue
		}
		out[tag] = tableRef{off: off, ln: ln}
	}
	return out
}

func (f *emojiFont) parseSBIXHeader(ra io.ReaderAt, sbixRef, maxpRef, hheaRef tableRef) bool {
	if maxpRef.ln < 6 || sbixRef.ln < 12 {
		return false
	}
	var maxp [6]byte
	if _, err := ra.ReadAt(maxp[:], maxpRef.off); err != nil {
		return false
	}
	f.numGlyphs = int(binary.BigEndian.Uint16(maxp[4:6]))
	if f.numGlyphs == 0 {
		return false
	}
	if hheaRef.ln >= 8 {
		var hhea [8]byte
		if _, err := ra.ReadAt(hhea[:], hheaRef.off); err == nil {
			f.ascender = int(int16(binary.BigEndian.Uint16(hhea[4:6])))
			f.descender = int(int16(binary.BigEndian.Uint16(hhea[6:8])))
		}
	}
	var hdr [8]byte
	if _, err := ra.ReadAt(hdr[:], sbixRef.off); err != nil {
		return false
	}
	nstrikes := int(binary.BigEndian.Uint32(hdr[4:8]))
	if nstrikes <= 0 || nstrikes > 64 || int64(8+nstrikes*4) > sbixRef.ln {
		return false
	}
	offsBuf := make([]byte, nstrikes*4)
	if _, err := ra.ReadAt(offsBuf, sbixRef.off+8); err != nil {
		return false
	}
	// Pick the smallest strike with ppem >= 64 (crisp at 2x poster scale without
	// bloating base64), falling back to the largest available strike.
	bestPPEM := 0
	var bestOff int64
	for i := 0; i < nstrikes; i++ {
		so := int64(binary.BigEndian.Uint32(offsBuf[i*4 : (i+1)*4]))
		if so+4+int64(f.numGlyphs+1)*4 > sbixRef.ln {
			continue
		}
		var sh [4]byte
		if _, err := ra.ReadAt(sh[:], sbixRef.off+so); err != nil {
			continue
		}
		ppem := int(binary.BigEndian.Uint16(sh[0:2]))
		if ppem == 0 {
			continue
		}
		if bestPPEM == 0 ||
			(ppem >= 64 && (bestPPEM < 64 || ppem < bestPPEM)) ||
			(bestPPEM < 64 && ppem > bestPPEM) {
			bestPPEM = ppem
			bestOff = sbixRef.off + so
		}
	}
	if bestPPEM == 0 {
		return false
	}
	f.ppem = bestPPEM
	f.sbixStrike = bestOff
	return true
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
