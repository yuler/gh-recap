package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"time"

	"github.com/spf13/cobra"
	"github.com/yuler/gh-recap/internal/ui"
	"github.com/yuler/gh-recap/internal/upgrade"
)

func newUpgradeCmd() *cobra.Command {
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
			if upgrade.IsGHExtension(exePath) {
				if _, lookErr := exec.LookPath("gh"); lookErr != nil {
					return fmt.Errorf("gh-recap is installed as a gh extension; run `gh extension upgrade recap`")
				}
				c := exec.Command("gh", "extension", "upgrade", "recap")
				c.Stdout = cmd.OutOrStdout()
				c.Stderr = cmd.ErrOrStderr()
				c.Stdin = cmd.InOrStdin()
				return c.Run()
			}

			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()

			res, err := upgrade.Run(ctx, upgrade.Options{
				CurrentVersion: Version,
				Force:          force,
				ExecutablePath: exePath,
			})
			if err != nil {
				return err
			}
			if !res.Upgraded {
				ui.OK(cmd.OutOrStdout(), fmt.Sprintf("gh-recap is already up to date (%s)", res.ToVersion))
				return nil
			}
			ui.OK(cmd.OutOrStdout(), fmt.Sprintf("Upgraded gh-recap %s → %s", res.FromVersion, res.ToVersion))
			return nil
		},
	}

	cmd.Flags().BoolVar(&force, "force", false, "Reinstall even if already on the latest version")
	return cmd
}
