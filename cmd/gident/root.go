package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var version = "dev"

func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "gident",
		Short:         "Manage multiple Git/SSH identities without losing track of which one is active",
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runTUI()
		},
	}

	cmd.AddCommand(
		newListCmd(),
		newStatusCmd(),
		newUseCmd(),
		newNewCmd(),
		newEditCmd(),
		newDeleteCmd(),
		newCheckCmd(),
		newCloneCmd(),
	)
	return cmd
}

func main() {
	if maybeRunAskPass() {
		return
	}

	if err := newRootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, styleError.Render("✗"), err)
		os.Exit(1)
	}
}
