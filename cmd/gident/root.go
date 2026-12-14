package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/MrBentastic/gident/internal/i18n"
	"github.com/MrBentastic/gident/internal/settings"
)

var version = "dev"

func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "gident",
		Short:         i18n.T(i18n.RootShort),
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
		newGuardCmd(),
		newCheckCmd(),
		newCloneCmd(),
		newLangCmd(),
	)

	setupHelpStyling(cmd)
	return cmd
}

func main() {
	if maybeRunAskPass() {
		return
	}

	if lang, err := settings.Load(); err == nil {
		i18n.SetLang(lang)
	}

	if err := newRootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, styleError.Render("✗"), err)
		os.Exit(1)
	}
}
