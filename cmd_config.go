package main

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/yuler/gh-recap/internal/config"
	"github.com/yuler/gh-recap/internal/ui"
)

func newConfigCmd(configPath *string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Manage gh-recap configuration",
	}

	var overwrite bool
	initCmd := &cobra.Command{
		Use:   "init",
		Short: "Write a commented config file with the current defaults",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			path, replaced, err := config.Init(*configPath, overwrite)
			if err != nil {
				return err
			}
			verb := "Wrote config to"
			if replaced {
				verb = "Overwrote config at"
			}
			ui.OK(cmd.OutOrStdout(), verb+" "+path)
			return nil
		},
	}
	initCmd.Flags().BoolVar(&overwrite, "overwrite", false, "Replace an existing config file")

	pathCmd := &cobra.Command{
		Use:   "path",
		Short: "Print the resolved config file path",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			p, err := config.ResolvePath(*configPath)
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), p)
			return nil
		},
	}

	cmd.AddCommand(initCmd, pathCmd)
	return cmd
}
