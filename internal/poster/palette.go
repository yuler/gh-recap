package poster

// palette holds the poster colours from prototypes/poster-styles/screens.css.
// p* = shared poster chrome, s* = syntax colours (code style), r* = receipt paper.
type palette struct {
	back, back2, bg, bar, fg, dim, line string
	green, red, purple, blue, warn      string
	sKw, sStr, sNum, sFn, sTy, sCom     string
	rBack, rPaper, rInk, rDim           string
}

// lightPalette is based on GitHub Light.
var lightPalette = palette{
	back: "#dfe5ec", back2: "#eef1f5", bg: "#ffffff", bar: "#f6f8fa", fg: "#1f2328", dim: "#59636e", line: "#d1d9e0",
	green: "#1a7f37", red: "#d1242f", purple: "#8250df", blue: "#0969da", warn: "#9a6700",
	sKw: "#cf222e", sStr: "#0a3069", sNum: "#0550ae", sFn: "#8250df", sTy: "#953800", sCom: "#6e7781",
	rBack: "#e9e6df", rPaper: "#fbfaf6", rInk: "#24221e", rDim: "#7a756b",
}

// darkPalette is based on GitHub Dark Default.
var darkPalette = palette{
	back: "#010409", back2: "#0b1020", bg: "#0d1117", bar: "#151b23", fg: "#f0f6fc", dim: "#9198a1", line: "#3d444d",
	green: "#3fb950", red: "#f85149", purple: "#ab7df8", blue: "#4493f8", warn: "#d29922",
	sKw: "#ff7b72", sStr: "#a5d6ff", sNum: "#79c0ff", sFn: "#d2a8ff", sTy: "#ffa657", sCom: "#9198a1",
	rBack: "#010409", rPaper: "#24262b", rInk: "#e8e4d8", rDim: "#a29d90",
}

func paletteFor(t Theme) palette {
	if t == ThemeDark {
		return darkPalette
	}
	return lightPalette
}

// Window traffic-light dots are the same in both themes.
const (
	dotRed    = "#ff5f57"
	dotYellow = "#febc2e"
	dotGreen  = "#28c840"
)
