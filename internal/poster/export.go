package poster

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// Format represents a supported poster output format.
type Format string

const (
	FormatSVG Format = "svg"
	FormatPNG Format = "png"
)

// ResolveFormat determines the output format from the --poster-format flag, then the
// output path extension, defaulting to PNG. A directory path has no format of its own.
func ResolveFormat(flagFormat, outPath string) (Format, error) {
	if f := strings.ToLower(strings.TrimSpace(flagFormat)); f != "" {
		return parseFormat(f)
	}
	if outPath != "" && outPath != "-" && !isOutputDir(outPath) {
		ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(outPath), "."))
		if ext == "svg" || ext == "png" {
			return Format(ext), nil
		}
	}
	return FormatPNG, nil
}

// VariantFile inserts -style-theme before the extension so each combination
// gets its own file.
func VariantFile(path string, style Style, theme Theme) string {
	ext := filepath.Ext(path)
	return strings.TrimSuffix(path, ext) + "-" + string(style) + "-" + string(theme) + ext
}

// OutputPathFor is OutputPath for one style/theme pair. When many combinations
// share a single target file, the style and theme are added to that filename.
func OutputPathFor(outPath, defaultName string, style Style, theme Theme, many bool) (string, error) {
	name := defaultName
	if many {
		name = VariantFile(defaultName, style, theme)
	}
	path, err := OutputPath(outPath, name)
	if err != nil || !many {
		return path, err
	}
	if strings.TrimSpace(outPath) == strings.TrimSpace(path) {
		return VariantFile(path, style, theme), nil
	}
	return path, nil
}

// OutputPath is where the poster is written. An empty path uses defaultName.
// When outPath is a directory — an existing directory, a trailing slash, or a
// path with no extension that does not exist yet — the file is defaultName inside it.
func OutputPath(outPath, defaultName string) (string, error) {
	outPath = strings.TrimSpace(outPath)
	if outPath == "" {
		return defaultName, nil
	}
	if outPath == "-" {
		return "-", nil
	}
	if isOutputDir(outPath) {
		return filepath.Join(outPath, defaultName), nil
	}
	if _, err := os.Stat(outPath); err != nil && !os.IsNotExist(err) {
		return "", fmt.Errorf("stat poster output %s: %w", outPath, err)
	}
	return outPath, nil
}

// isOutputDir reports whether outPath should receive a generated poster filename.
func isOutputDir(outPath string) bool {
	if outPath == "" || outPath == "-" {
		return false
	}
	if strings.HasSuffix(outPath, "/") || strings.HasSuffix(outPath, string(filepath.Separator)) {
		return true
	}
	info, err := os.Stat(outPath)
	if err == nil {
		return info.IsDir()
	}
	return os.IsNotExist(err) && filepath.Ext(outPath) == ""
}

func parseFormat(s string) (Format, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "svg":
		return FormatSVG, nil
	case "png":
		return FormatPNG, nil
	default:
		return "", fmt.Errorf("unsupported poster format %q (expected svg or png)", s)
	}
}

// Export writes svgData in the requested format to outPath (or stdout if outPath == "-").
func Export(svgData []byte, format Format, outPath string, scale int) error {
	if scale <= 0 {
		scale = 2
	}

	var outBytes []byte
	var err error
	switch format {
	case FormatSVG:
		outBytes = svgData
	case FormatPNG:
		outBytes, err = SVGToPNG(svgData, scale)
		if err != nil {
			return err
		}
	default:
		return fmt.Errorf("unsupported format %q", format)
	}

	if outPath == "-" {
		_, err = os.Stdout.Write(outBytes)
		return err
	}

	if dir := filepath.Dir(outPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create output dir %s: %w", dir, err)
		}
	}
	if err := os.WriteFile(outPath, outBytes, 0o644); err != nil {
		return fmt.Errorf("write poster %s: %w", outPath, err)
	}
	return nil
}

// pngRenderers is the search order for a local SVG-to-PNG converter.
var pngRenderers = []string{"resvg", "rsvg-convert", "inkscape", "magick"}

// RequirePNGRenderer reports whether a PNG converter is on PATH.
// Poster export calls this before fetching so a missing tool fails first.
func RequirePNGRenderer() error {
	for _, name := range pngRenderers {
		if _, err := exec.LookPath(name); err == nil {
			return nil
		}
	}
	return fmt.Errorf("PNG export requires an SVG renderer in PATH (%s); install one (e.g. `brew install librsvg` or `pacman -S librsvg`) or export SVG directly with `--poster-format svg`", strings.Join(pngRenderers, ", "))
}

// SVGToPNG rasterizes SVG bytes into a crisp PNG using the first available local
// SVG converter (resvg -> rsvg-convert -> inkscape -> magick).
func SVGToPNG(svgData []byte, scale int) ([]byte, error) {
	if scale <= 0 {
		scale = 2
	}

	tmpDir, err := os.MkdirTemp("", "gh-recap-poster-*")
	if err != nil {
		return nil, fmt.Errorf("create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	svgPath := filepath.Join(tmpDir, "poster.svg")
	pngPath := filepath.Join(tmpDir, "poster.png")
	if err := os.WriteFile(svgPath, svgData, 0o600); err != nil {
		return nil, fmt.Errorf("write temp svg: %w", err)
	}

	dpi := strconv.Itoa(96 * scale)
	zoom := strconv.Itoa(scale)
	converters := []struct {
		name string
		args []string
	}{
		{"resvg", []string{"--zoom", zoom, svgPath, pngPath}},
		{"rsvg-convert", []string{"--zoom", zoom, "-o", pngPath, svgPath}},
		{"inkscape", []string{"--export-type=png", "--export-dpi=" + dpi, "--export-filename=" + pngPath, svgPath}},
		{"magick", []string{"-background", "none", "-density", dpi, svgPath, pngPath}},
	}

	var attempts []string
	var failed []string

	for _, conv := range converters {
		bin, err := exec.LookPath(conv.name)
		if err != nil {
			continue
		}
		attempts = append(attempts, conv.name)
		out, runErr := exec.Command(bin, conv.args...).CombinedOutput()
		if runErr == nil {
			return os.ReadFile(pngPath)
		}
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = runErr.Error()
		}
		failed = append(failed, conv.name+": "+msg)
	}

	if len(attempts) == 0 {
		return nil, RequirePNGRenderer()
	}
	return nil, fmt.Errorf("png export failed: %s", strings.Join(failed, "; "))
}

// NeedsVariantName reports whether each poster file should include its style and
// theme. One poster keeps the plain dated name. More than one style or theme adds
// both names, including the receipt and light defaults, so the files stay distinct.
func NeedsVariantName(nStyles, nThemes int) bool {
	return nStyles > 1 || nThemes > 1
}

// ReadInput reads bytes from a file path or from r when path is "-".
func ReadInput(path string, r io.Reader) ([]byte, error) {
	if path == "-" {
		return io.ReadAll(r)
	}
	return os.ReadFile(path)
}
