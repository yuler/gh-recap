package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/yuler/gh-recap/internal/config"
	"github.com/yuler/gh-recap/internal/deps"
	"github.com/yuler/gh-recap/internal/github"
	"github.com/yuler/gh-recap/internal/model"
	"github.com/yuler/gh-recap/internal/poster"
	"github.com/yuler/gh-recap/internal/redact"
	"github.com/yuler/gh-recap/internal/ui"
	"github.com/yuler/gh-recap/internal/window"
)

func newPosterCmd(configPath *string) *cobra.Command {
	var (
		winOpts      window.Options
		ghOpts       github.Options
		maskPrivate  bool
		posterStyles []string
		posterThemes []string
		outDir       string
		posterFormat string
		posterInput  string
		posterTitle  string
		posterShort  bool
	)

	cmd := &cobra.Command{
		Use:   "poster",
		Short: "Render GitHub activity into a shareable poster image (SVG/PNG)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := config.Load(*configPath)
			if err != nil {
				return err
			}
			if err := applyCollectConfig(cmd.Flags(), cfg, &ghOpts, &maskPrivate); err != nil {
				return err
			}
			applyPosterConfig(cmd.Flags(), cfg, &posterStyles, &posterThemes, &outDir, &posterFormat, &posterTitle, &posterShort)

			return runPoster(posterRunOpts{
				styles:       posterStyles,
				themes:       posterThemes,
				outDir:       outDir,
				posterFormat: posterFormat,
				posterInput:  posterInput,
				posterTitle:  posterTitle,
				short:        posterShort,
				maskPrivate:  maskPrivate,
				winOpts:      winOpts,
				ghOpts:       ghOpts,
				timezone:     cfg.Timezone,
			})
		},
	}

	cmd.Flags().SortFlags = false
	cmd.Flags().StringSliceVar(&posterStyles, "style", []string{string(poster.StyleReceipt)}, "Poster styles, comma-separated or repeated: code, receipt, terminal, or all")
	cmd.Flags().StringSliceVar(&posterThemes, "theme", []string{string(poster.ThemeLight)}, "Poster themes, comma-separated or repeated: light, dark, or all")
	cmd.Flags().StringVar(&outDir, "out", "", "Output directory or file (.svg, .png, a directory, or '-' for stdout)")
	cmd.Flags().StringVar(&posterFormat, "format", "", "Output format: svg or png (inferred from --out, default png)")
	cmd.Flags().StringVar(&posterInput, "input", "", "Render from a gh-recap JSON file (gh-recap --json output; '-' for stdin)")
	cmd.Flags().StringVar(&posterTitle, "title", "", "Replace the poster heading text")
	cmd.Flags().BoolVar(&posterShort, "short", false, "Limit the poster to 4 items per repo and 6 repos")
	bindCollectFlags(cmd.Flags(), &winOpts, &ghOpts, &maskPrivate)

	_ = cmd.RegisterFlagCompletionFunc("style", func(_ *cobra.Command, _ []string, _ string) ([]string, cobra.ShellCompDirective) {
		return []string{"receipt", "code", "terminal", "all"}, cobra.ShellCompDirectiveNoFileComp
	})
	_ = cmd.RegisterFlagCompletionFunc("theme", func(_ *cobra.Command, _ []string, _ string) ([]string, cobra.ShellCompDirective) {
		return []string{"light", "dark", "all"}, cobra.ShellCompDirectiveNoFileComp
	})
	_ = cmd.RegisterFlagCompletionFunc("format", func(_ *cobra.Command, _ []string, _ string) ([]string, cobra.ShellCompDirective) {
		return []string{"png", "svg"}, cobra.ShellCompDirectiveNoFileComp
	})

	return cmd
}

type posterRunOpts struct {
	styles       []string
	themes       []string
	outDir       string
	posterFormat string
	posterInput  string
	posterTitle  string
	short        bool
	maskPrivate  bool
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
		return errors.New("cannot write multiple posters to stdout; pass a file or directory to --out")
	}
	if o.posterInput == "" {
		if err := deps.RequireAuth(); err != nil {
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
		if o.maskPrivate {
			redact.MaskPrivate(recap)
			opts.Command += " --mask-private"
		}
	} else {
		if recap, err = collectRecap(o.winOpts, o.ghOpts, o.timezone, anim); err != nil {
			return err
		}
		if o.maskPrivate {
			redact.MaskPrivate(recap)
		}
		opts.Command = poster.Command(poster.CommandFlags{
			Yesterday: o.winOpts.Yesterday, Date: o.winOpts.Date, Days: o.winOpts.Days,
			Since: o.winOpts.Since, Until: o.winOpts.Until,
			User: o.ghOpts.User, Org: o.ghOpts.Org, Repo: o.ghOpts.Repo,
			Public: o.ghOpts.PublicOnly, MaskPrivate: o.maskPrivate, ResolvedUser: recap.User,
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

func applyPosterConfig(fs *pflag.FlagSet, cfg config.File, styles, themes *[]string, outDir, format, title *string, short *bool) {
	if !fs.Changed("style") && strings.TrimSpace(cfg.Poster.Style) != "" {
		if _, err := poster.ParseStyles([]string{cfg.Poster.Style}); err != nil {
			fmt.Fprintf(os.Stderr, "gh-recap: warning: ignoring config poster.style %q (%v); run `gh-recap config init --overwrite` to update the file\n", cfg.Poster.Style, err)
		} else {
			*styles = []string{cfg.Poster.Style}
		}
	}
	if !fs.Changed("theme") && strings.TrimSpace(cfg.Poster.Theme) != "" {
		if _, err := poster.ParseThemes([]string{cfg.Poster.Theme}); err != nil {
			fmt.Fprintf(os.Stderr, "gh-recap: warning: ignoring config poster.theme %q (%v); run `gh-recap config init --overwrite` to update the file\n", cfg.Poster.Theme, err)
		} else {
			*themes = []string{cfg.Poster.Theme}
		}
	}
	if !fs.Changed("out") && strings.TrimSpace(cfg.Poster.OutDir) != "" {
		*outDir = cfg.Poster.OutDir
	}
	if !fs.Changed("format") && strings.TrimSpace(cfg.Poster.Format) != "" {
		if _, err := poster.ResolveFormat(cfg.Poster.Format, ""); err != nil {
			fmt.Fprintf(os.Stderr, "gh-recap: warning: ignoring config poster.format %q (%v); run `gh-recap config init --overwrite` to update the file\n", cfg.Poster.Format, err)
		} else {
			*format = cfg.Poster.Format
		}
	}
	if !fs.Changed("title") && strings.TrimSpace(cfg.Poster.Title) != "" {
		*title = cfg.Poster.Title
	}
	if !fs.Changed("short") {
		*short = cfg.Poster.Short
	}
}
