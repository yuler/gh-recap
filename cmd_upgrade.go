package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"time"

	"github.com/spf13/cobra"
	"github.com/yuler/gh-recap/internal/upgrade"
)

func newUpgradeCmd() *cobra.Command {
	var check bool
	var force bool

	cmd := &cobra.Command{
		Use:   "upgrade",
		Short: "Upgrade gh-recap to the latest GitHub Release",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			exePath, err := os.Executable()
			if err != nil {
				return fmt.Errorf("resolve executable path: %w", err)
			}
			if !check && upgrade.IsGHExtension(exePath) {
				if _, lookErr := exec.LookPath("gh"); lookErr != nil {
					return fmt.Errorf("gh-recap is installed as a gh extension; run `gh extension upgrade recap`")
				}
				c := exec.Command("gh", "extension", "upgrade", "recap")
				c.Stdout = cmd.OutOrStdout()
				c.Stderr = cmd.ErrOrStderr()
				c.Stdin = cmd.InOrStdin()
				return c.Run()
			}

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
			defer cancel()

			out := cmd.OutOrStdout()
			rep := upgrade.NewReporter(os.Stderr, upgrade.IsTerminal(os.Stderr))
			res, err := upgrade.Run(ctx, upgrade.Options{
				CurrentVersion: Version,
				Force:          force,
				CheckOnly:      check,
				ExecutablePath: exePath,
				Reporter:       rep,
				OnResolved: func(info upgrade.Result) {
					if !info.HasUpdate && !force {
						fmt.Fprintf(out, "Already up to date (%s)\n", info.FromVersion)
						return
					}
					if info.HasUpdate {
						fmt.Fprintf(out, "New version available: %s -> %s\n", info.FromVersion, info.ToVersion)
					} else {
						fmt.Fprintf(out, "Reinstalling version: %s\n", info.ToVersion)
					}
					if info.CompareURL != "" {
						fmt.Fprintf(out, "Changes: %s\n", info.CompareURL)
					} else if info.ReleaseURL != "" {
						fmt.Fprintf(out, "Release: %s\n", info.ReleaseURL)
					}
				},
			})
			if err != nil {
				return err
			}
			if res.Upgraded {
				fmt.Fprintf(out, "Upgraded %s to %s.\n", res.ExecutablePath, res.ToVersion)
			}
			return nil
		},
	}

	cmd.Flags().BoolVar(&check, "check", false, "Only check for a new version and list its changes link")
	cmd.Flags().BoolVar(&force, "force", false, "Reinstall even if already on the latest version")
	return cmd
}
