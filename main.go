package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/yuler/gh-recap/internal/config"
	"github.com/yuler/gh-recap/internal/deps"
	"github.com/yuler/gh-recap/internal/format"
	"github.com/yuler/gh-recap/internal/github"
	"github.com/yuler/gh-recap/internal/model"
	"github.com/yuler/gh-recap/internal/redact"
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
	cmd := newRootCmd()
	cmd.SetArgs(args)
	return cmd.Execute()
}

func newRootCmd() *cobra.Command {
	var (
		winOpts     window.Options
		ghOpts      github.Options
		maskPrivate bool
		asJSON      bool
		configPath  string
		showVersion bool
	)

	cmd := &cobra.Command{
		Use:   "gh-recap",
		Short: "Collect, deduplicate, and structure your GitHub activity across all repos",
		Long: "Collect, deduplicate, and structure your GitHub activity across all repos,\n" +
			"or render it into a shareable poster image.\n\n" +
			"Works both standalone (`gh-recap`) and as a GitHub CLI extension (`gh recap`).\n\n" +
			"AI Agent Skill:\n  gh-recap skill install",
		Args:          cobra.NoArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if showVersion {
				fmt.Fprintf(cmd.OutOrStdout(), "gh-recap %s\n", Version)
				return nil
			}
			cfg, err := config.Load(configPath)
			if err != nil {
				return err
			}
			if err := applyCollectConfig(cmd.Flags(), cfg, &ghOpts, &maskPrivate); err != nil {
				return err
			}
			ghOpts.Full = ghOpts.Full || ghOpts.IncludeFiles

			if err := deps.RequireAuth(); err != nil {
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
			if maskPrivate {
				redact.MaskPrivate(recap)
			}

			if asJSON {
				return format.JSON(cmd.OutOrStdout(), recap)
			}
			return format.Pretty(cmd.OutOrStdout(), recap, format.Options{Full: ghOpts.Full})
		},
	}

	cmd.Flags().SortFlags = false
	cmd.PersistentFlags().StringVar(&configPath, "config", "", "Path to the config file (default: ~/.config/gh-recap/config.yaml)")

	cmd.Flags().BoolVarP(&showVersion, "version", "V", false, "Print version and exit")
	bindCollectFlags(cmd.Flags(), &winOpts, &ghOpts, &maskPrivate)
	cmd.Flags().BoolVarP(&asJSON, "json", "j", false, "Output structured JSON instead of Markdown")
	cmd.Flags().BoolVarP(&ghOpts.Full, "full", "f", false, "Include PR bodies, commit lists, and richer detail (default is simple)")
	cmd.Flags().BoolVar(&ghOpts.IncludeFiles, "include-files", false, "Include changed file paths on Pull Requests (implies --full)")

	cmd.AddCommand(
		newPosterCmd(&configPath),
		newConfigCmd(&configPath),
		newSkillCmd(),
		newUpgradeCmd(),
		newVersionCmd(),
	)

	return cmd
}

func bindCollectFlags(fs *pflag.FlagSet, winOpts *window.Options, ghOpts *github.Options, maskPrivate *bool) {
	fs.BoolVarP(&winOpts.Yesterday, "yesterday", "y", false, "Collect yesterday's activity (system timezone, or timezone in config)")
	fs.StringVar(&winOpts.Date, "date", "", "Collect activity for a specific date (YYYY-MM-DD)")
	fs.IntVar(&winOpts.Days, "days", 0, "Collect activity for the last N days including today")
	fs.StringVar(&winOpts.Since, "since", "", "Start of window (YYYY-MM-DD or RFC3339)")
	fs.StringVar(&winOpts.Until, "until", "", "End of window (YYYY-MM-DD or RFC3339)")
	fs.StringVarP(&ghOpts.User, "user", "u", "@me", "GitHub username (defaults to authenticated user)")
	fs.StringVarP(&ghOpts.Org, "org", "o", "", "Filter to a single GitHub organization/owner")
	fs.StringVarP(&ghOpts.Repo, "repo", "r", "", "Filter to a single repository (name or owner/name)")
	fs.BoolVar(&ghOpts.PublicOnly, "public", false, "Only read public repositories (default reads public and private)")
	fs.BoolVar(maskPrivate, "mask-private", false, "Mask private repository names and titles instead of hiding them")
	fs.BoolVar(&ghOpts.IgnoreBotReleases, "ignore-bot-releases", false, "Exclude bot-authored releases (default includes them)")
}

// applyCollectConfig fills collection flags the user did not set from the config file
// and validates mutually exclusive visibility flags (--public vs --mask-private).
func applyCollectConfig(fs *pflag.FlagSet, cfg config.File, ghOpts *github.Options, maskPrivate *bool) error {
	pubChanged := fs.Changed("public")
	maskChanged := fs.Changed("mask-private")
	if pubChanged && maskChanged && ghOpts.PublicOnly && *maskPrivate {
		return errors.New("--public and --mask-private cannot be used together")
	}
	if !pubChanged {
		if maskChanged && *maskPrivate {
			ghOpts.PublicOnly = false
		} else {
			ghOpts.PublicOnly = cfg.Public
		}
	}
	if !maskChanged {
		if pubChanged && ghOpts.PublicOnly {
			*maskPrivate = false
		} else {
			*maskPrivate = cfg.MaskPrivate
		}
	}
	if ghOpts.PublicOnly && *maskPrivate {
		return errors.New("config has both public and mask_private enabled; choose one")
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
	if fs.Lookup("full") != nil && !fs.Changed("full") {
		ghOpts.Full = cfg.Full
	}
	if fs.Lookup("include-files") != nil && !fs.Changed("include-files") {
		ghOpts.IncludeFiles = cfg.IncludeFiles
	}
	if !fs.Changed("ignore-bot-releases") {
		ghOpts.IgnoreBotReleases = cfg.IgnoreBotReleases
	}
	return nil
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
