package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/pflag"
	"github.com/yuler/gh-recap/internal/config"
	"github.com/yuler/gh-recap/internal/deps"
	"github.com/yuler/gh-recap/internal/format"
	"github.com/yuler/gh-recap/internal/github"
	"github.com/yuler/gh-recap/internal/model"
	"github.com/yuler/gh-recap/internal/poster"
	"github.com/yuler/gh-recap/internal/ui"
	"github.com/yuler/gh-recap/internal/window"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "gh-recap: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := pflag.NewFlagSet("gh-recap", pflag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	fs.SortFlags = false

	var (
		winOpts window.Options
		ghOpts  github.Options

		asJSON       bool
		asPoster     bool
		configPath   string
		configInit   bool
		overwrite    bool
		posterStyles []string
		posterThemes []string
		outDir       string
		posterFormat string
		posterInput  string
		posterTitle  string
		posterShort  bool
		showVersion  bool
	)

	fs.BoolVarP(&showVersion, "version", "V", false, "Print version and exit")
	fs.BoolVarP(&winOpts.Yesterday, "yesterday", "y", false, "Collect yesterday's activity (system timezone, or timezone in config)")
	fs.StringVar(&winOpts.Date, "date", "", "Collect activity for a specific date (YYYY-MM-DD)")
	fs.IntVar(&winOpts.Days, "days", 0, "Collect activity for the last N days including today")
	fs.StringVar(&winOpts.Since, "since", "", "Start of window (YYYY-MM-DD or RFC3339)")
	fs.StringVar(&winOpts.Until, "until", "", "End of window (YYYY-MM-DD or RFC3339)")
	fs.StringVarP(&ghOpts.User, "user", "u", "@me", "GitHub username (defaults to authenticated user)")
	fs.StringVarP(&ghOpts.Org, "org", "o", "", "Filter to a single GitHub organization/owner")
	fs.StringVarP(&ghOpts.Repo, "repo", "r", "", "Filter to a single repository (name or owner/name)")
	fs.BoolVar(&ghOpts.PublicOnly, "public", false, "Only read public repositories (default reads public and private)")
	fs.BoolVarP(&asJSON, "json", "j", false, "Output structured JSON instead of Markdown")
	fs.BoolVarP(&ghOpts.Full, "full", "f", false, "Include PR bodies, commit lists, and richer detail (default is simple)")
	fs.BoolVar(&ghOpts.IncludeFiles, "include-files", false, "Include changed file paths on Pull Requests (implies --full)")
	fs.BoolVar(&ghOpts.IgnoreBotReleases, "ignore-bot-releases", false, "Exclude bot-authored releases (default includes them)")

	fs.BoolVar(&asPoster, "poster", false, "Generate a shareable poster image (SVG/PNG)")
	fs.StringSliceVar(&posterStyles, "poster-style", []string{string(poster.StyleReceipt)}, "Poster styles, comma-separated or repeated: code, receipt, terminal, or all")
	fs.StringSliceVar(&posterThemes, "poster-theme", []string{string(poster.ThemeLight)}, "Poster themes, comma-separated or repeated: light, dark, or all")
	fs.StringVar(&outDir, "poster-outdir", "", "Poster output directory or file (.svg, .png, a directory, or '-' for stdout)")
	fs.StringVar(&posterFormat, "poster-format", "", "Poster output format: svg or png (inferred from --poster-outdir, default png)")
	fs.StringVar(&posterInput, "poster-input", "", "Render the poster from a gh-recap JSON `file` (gh recap --json output; '-' for stdin)")
	fs.StringVar(&posterTitle, "poster-title", "", "Replace the poster heading text")
	fs.BoolVar(&posterShort, "poster-short", false, "Limit the poster to 4 items per repo and 6 repos")
	fs.StringVar(&configPath, "config", "", "Path to the config file (default: ~/.config/gh-recap/config.yaml)")
	fs.BoolVar(&configInit, "config-init", false, "Write a commented config file with the current defaults and exit")
	fs.BoolVar(&overwrite, "overwrite", false, "Replace an existing config file (used with --config-init)")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: gh recap [flags]\n\n")
		fmt.Fprintf(os.Stderr, "Collect, deduplicate, and structure your GitHub activity across all repos,\n")
		fmt.Fprintf(os.Stderr, "or render it into a shareable poster image.\n\n")
		fmt.Fprintf(os.Stderr, "Flags:\n%s\n", fs.FlagUsages())
		fmt.Fprintf(os.Stderr, "AI Agent Skill:\n  npx skills add yuler/gh-recap\n")
	}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, pflag.ErrHelp) {
			return nil
		}
		return err
	}

	if showVersion {
		fmt.Printf("gh-recap %s\n", Version)
		return nil
	}

	if overwrite && !configInit {
		return errors.New("--overwrite is used with --config-init")
	}
	if configInit {
		path, replaced, err := config.Init(configPath, overwrite)
		if err != nil {
			return err
		}
		verb := "Wrote config to"
		if replaced {
			verb = "Overwrote config at"
		}
		ui.OK(os.Stdout, verb+" "+path)
		return nil
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		return err
	}
	applyConfig(fs, cfg, &ghOpts, &posterStyles, &posterThemes, &outDir, &posterFormat, &posterTitle, &posterShort)

	// Convenience: poster-specific flags imply --poster.
	for _, name := range []string{"poster-style", "poster-theme", "poster-outdir", "poster-format", "poster-input", "poster-title", "poster-short"} {
		if fs.Changed(name) {
			asPoster = true
		}
	}

	if asJSON && asPoster {
		return errors.New("cannot combine --json and --poster")
	}

	ghOpts.Full = ghOpts.Full || ghOpts.IncludeFiles

	if asPoster {
		return runPoster(posterRunOpts{
			styles:       posterStyles,
			themes:       posterThemes,
			outDir:       outDir,
			posterFormat: posterFormat,
			posterInput:  posterInput,
			posterTitle:  posterTitle,
			short:        posterShort,
			winOpts:      winOpts,
			ghOpts:       ghOpts,
			timezone:     cfg.Timezone,
		})
	}

	if err := deps.RequireGH(); err != nil {
		return err
	}
	anim := ui.NewAnim()
	anim.Start()
	defer anim.Stop()
	recap, err := collectRecap(winOpts, ghOpts, cfg.Timezone, anim)
	if err != nil {
		return err
	}
	anim.Stop()

	if asJSON {
		return format.JSON(os.Stdout, recap)
	}
	return format.Pretty(os.Stdout, recap, format.Options{Full: ghOpts.Full})
}

// collectRecap fetches the recap, feeding progress and warnings to anim.
// The caller owns anim's Start/Stop so it can keep animating afterwards.
func collectRecap(winOpts window.Options, ghOpts github.Options, timezone string, anim *ui.Anim) (*model.Recap, error) {
	loc, tzName, err := config.LoadLocation(timezone)
	if err != nil {
		return nil, err
	}
	win, err := window.Resolve(time.Now().In(loc), winOpts)
	if err != nil {
		return nil, err
	}

	ghOpts.From = win.From
	ghOpts.To = win.To
	ghOpts.Timezone = tzName
	ghOpts.Full = ghOpts.Full || ghOpts.IncludeFiles

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	ghOpts.Progress = anim.FetchProgress

	collector, err := github.NewCollector()
	if err != nil {
		return nil, err
	}

	recap, err := collector.Collect(ctx, ghOpts)
	if err != nil {
		return nil, err
	}

	for _, w := range recap.Warnings {
		anim.Println(os.Stderr, "gh-recap: warning: "+w)
	}
	return recap, nil
}

type posterRunOpts struct {
	styles       []string
	themes       []string
	outDir       string
	posterFormat string
	posterInput  string
	posterTitle  string
	short        bool
	winOpts      window.Options
	ghOpts       github.Options
	timezone     string
}

func runPoster(o posterRunOpts) error {
	styles, err := poster.ParseStyles(o.styles)
	if err != nil {
		return err
	}
	themes, err := poster.ParseThemes(o.themes)
	if err != nil {
		return err
	}
	fmtKind, err := poster.ResolveFormat(o.posterFormat, o.outDir)
	if err != nil {
		return err
	}
	many := poster.NeedsVariantName(len(styles), len(themes))
	if many && strings.TrimSpace(o.outDir) == "-" {
		return errors.New("cannot write multiple posters to stdout; pass a file or directory to --poster-outdir")
	}
	if o.posterInput == "" {
		if err := deps.RequireGH(); err != nil {
			return err
		}
	}
	if fmtKind == poster.FormatPNG {
		if err := poster.RequirePNGRenderer(); err != nil {
			return err
		}
	}

	anim := ui.NewAnim()
	anim.Start()
	defer anim.Stop()

	opts := poster.Options{Title: strings.TrimSpace(o.posterTitle), Short: o.short}
	var recap *model.Recap
	defaultOutName := fmt.Sprintf("gh-recap-poster-%s.%s", time.Now().Format("2006-01-02"), fmtKind)

	if o.posterInput != "" {
		raw, err := poster.ReadInput(o.posterInput, os.Stdin)
		if err != nil {
			return fmt.Errorf("read poster input %s: %w", o.posterInput, err)
		}
		if recap, err = poster.ParseRecapJSON(raw); err != nil {
			return fmt.Errorf("poster input %s: %w", o.posterInput, err)
		}
		opts.Command = poster.InputCommand(o.posterInput)
	} else {
		if recap, err = collectRecap(o.winOpts, o.ghOpts, o.timezone, anim); err != nil {
			return err
		}
		opts.Command = poster.Command(poster.CommandFlags{
			Yesterday: o.winOpts.Yesterday, Date: o.winOpts.Date, Days: o.winOpts.Days,
			Since: o.winOpts.Since, Until: o.winOpts.Until,
			User: o.ghOpts.User, Org: o.ghOpts.Org, Repo: o.ghOpts.Repo,
			Public: o.ghOpts.PublicOnly,
		})
		fromDate := recap.From.Format("2006-01-02")
		toDate := recap.To.Format("2006-01-02")
		if fromDate == toDate {
			defaultOutName = fmt.Sprintf("gh-recap-%s.%s", fromDate, fmtKind)
		} else {
			defaultOutName = fmt.Sprintf("gh-recap-%s_%s.%s", fromDate, toDate, fmtKind)
		}
	}

	total, n := len(styles)*len(themes), 0
	for _, style := range styles {
		for _, theme := range themes {
			n++
			anim.Printing(n, total, fmt.Sprintf("%s · %s", style, theme))
			outPath, err := poster.OutputPathFor(o.outDir, defaultOutName, style, theme, many)
			if err != nil {
				return err
			}
			opts.Style = style
			opts.Theme = theme
			if err := poster.Export(poster.Render(recap, opts), fmtKind, outPath, 2); err != nil {
				return err
			}
			if outPath != "-" {
				anim.Println(os.Stdout, ui.PosterSavedLine(outPath, string(style), string(theme), string(fmtKind)))
			}
		}
	}
	return nil
}

// applyConfig fills flags the user did not set from the config file.
func applyConfig(fs *pflag.FlagSet, cfg config.File, ghOpts *github.Options, styles, themes *[]string, outDir, format, title *string, short *bool) {
	if !fs.Changed("public") {
		ghOpts.PublicOnly = cfg.Public
	}
	if !fs.Changed("user") && strings.TrimSpace(cfg.User) != "" {
		ghOpts.User = cfg.User
	}
	if !fs.Changed("org") && strings.TrimSpace(cfg.Org) != "" {
		ghOpts.Org = cfg.Org
	}
	if !fs.Changed("repo") && strings.TrimSpace(cfg.Repo) != "" {
		ghOpts.Repo = cfg.Repo
	}
	if !fs.Changed("full") {
		ghOpts.Full = cfg.Full
	}
	if !fs.Changed("include-files") {
		ghOpts.IncludeFiles = cfg.IncludeFiles
	}
	if !fs.Changed("ignore-bot-releases") {
		ghOpts.IgnoreBotReleases = cfg.IgnoreBotReleases
	}
	if !fs.Changed("poster-style") && strings.TrimSpace(cfg.Poster.Style) != "" {
		if _, err := poster.ParseStyles([]string{cfg.Poster.Style}); err != nil {
			fmt.Fprintf(os.Stderr, "gh-recap: warning: ignoring config poster.style %q (%v); run `gh recap --config-init --overwrite` to update the file\n", cfg.Poster.Style, err)
		} else {
			*styles = []string{cfg.Poster.Style}
		}
	}
	if !fs.Changed("poster-theme") && strings.TrimSpace(cfg.Poster.Theme) != "" {
		if _, err := poster.ParseThemes([]string{cfg.Poster.Theme}); err != nil {
			fmt.Fprintf(os.Stderr, "gh-recap: warning: ignoring config poster.theme %q (%v); run `gh recap --config-init --overwrite` to update the file\n", cfg.Poster.Theme, err)
		} else {
			*themes = []string{cfg.Poster.Theme}
		}
	}
	if !fs.Changed("poster-outdir") && strings.TrimSpace(cfg.Poster.OutDir) != "" {
		*outDir = cfg.Poster.OutDir
	}
	if !fs.Changed("poster-format") && strings.TrimSpace(cfg.Poster.Format) != "" {
		if _, err := poster.ResolveFormat(cfg.Poster.Format, ""); err != nil {
			fmt.Fprintf(os.Stderr, "gh-recap: warning: ignoring config poster.format %q (%v); run `gh recap --config-init --overwrite` to update the file\n", cfg.Poster.Format, err)
		} else {
			*format = cfg.Poster.Format
		}
	}
	if !fs.Changed("poster-title") && strings.TrimSpace(cfg.Poster.Title) != "" {
		*title = cfg.Poster.Title
	}
	if !fs.Changed("poster-short") {
		*short = cfg.Poster.Short
	}
}
