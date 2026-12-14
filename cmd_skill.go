package main

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"
	"github.com/yuler/gh-recap/internal/skill"
)

func newSkillCmd() *cobra.Command {
	var (
		forceInstall bool
		skillRef     string
	)

	cmd := &cobra.Command{
		Use:   "skill",
		Short: "Manage the AI/Agent gh-recap skill globally",
		Long:  "Install, verify status, or uninstall the gh-recap skill across agent systems (~/.agents, ~/.gemini, ~/.claude).",
	}

	installCmd := &cobra.Command{
		Use:   "install",
		Short: "Install the gh-recap skill globally for AI coding assistants",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "🚀 Installing gh-recap skill (ref: %s) globally...\n", skillRef)
			statuses, err := skill.Install(skill.InstallOptions{
				Force: forceInstall,
				Ref:   skillRef,
			})
			if err != nil {
				return err
			}

			printSkillStatus(out, statuses)
			fmt.Fprintln(out, "🎉 Skill installed! Your agents (Antigravity, Gemini CLI, Claude Code) can now use the 'gh-recap' skill.")
			return nil
		},
	}
	installCmd.Flags().BoolVarP(&forceInstall, "force", "f", false, "Overwrite existing symlinks or files")
	installCmd.Flags().StringVar(&skillRef, "ref", skill.DefaultRef, "Git ref (branch, tag, or commit) to fetch SKILL.md from")

	statusCmd := &cobra.Command{
		Use:   "status",
		Short: "Check installation status of the gh-recap skill",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			statuses, err := skill.GetLocations()
			if err != nil {
				return err
			}
			printSkillStatus(cmd.OutOrStdout(), statuses)
			return nil
		},
	}

	uninstallCmd := &cobra.Command{
		Use:   "uninstall",
		Short: "Uninstall the gh-recap skill",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			out := cmd.OutOrStdout()
			fmt.Fprintln(out, "🧹 Uninstalling gh-recap skill...")
			statuses, err := skill.Uninstall()
			if err != nil {
				return err
			}
			printSkillStatus(out, statuses)
			return nil
		},
	}

	cmd.AddCommand(installCmd, statusCmd, uninstallCmd)
	return cmd
}

func printSkillStatus(w io.Writer, statuses []skill.LocationStatus) {
	fmt.Fprintf(w, "\n%-60s  %-10s  %s\n", "TARGET LOCATION", "STATUS", "DETAILS")
	fmt.Fprintf(w, "%-60s  %-10s  %s\n", "---------------", "------", "-------")
	for _, st := range statuses {
		statStr := "❌ Missing"
		if st.Installed {
			statStr = "✅ Active"
		}
		fmt.Fprintf(w, "%-60s  %-10s  %s\n", st.Name, statStr, st.Note)
	}
	fmt.Fprintln(w)
}
