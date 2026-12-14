package main

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/MrBentastic/gident/internal/guard"
	"github.com/MrBentastic/gident/internal/i18n"
	"github.com/MrBentastic/gident/internal/signing"
)

func newStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "status",
		Aliases: []string{"st"},
		Short:   i18n.T(i18n.StatusShort),
		RunE: func(cmd *cobra.Command, args []string) error {
			a, err := newApp()
			if err != nil {
				return err
			}

			res, err := a.resolver.Resolve()
			if err != nil {
				fmt.Println(styleInfo.Render("ℹ"), err)
				return nil
			}

			fmt.Printf("%s %s %s\n", styleSuccess.Render("✓"), styleBold.Render(res.ID), styleDim.Render("("+string(res.Source)+")"))
			fmt.Printf("  %s %s <%s>\n", styleDim.Render(i18n.T(i18n.StatusIdentityLabel)), res.Profile.Name, res.Profile.Email)

			if a.git.IsRepo() {
				root, err := a.git.RepoRoot()
				if err != nil {
					return err
				}
				name, email, err := a.git.CurrentIdentity()
				if err != nil {
					return err
				}

				fmt.Println()
				fmt.Println(styleBold.Render(i18n.T(i18n.StatusRepoHeading)))
				fmt.Printf("  %s %s\n", styleDim.Render(i18n.T(i18n.StatusPathLabel)), root)
				if res.Matches(name, email) {
					fmt.Printf("  %s %s\n", styleSuccess.Render("✓"), i18n.T(i18n.StatusMatch))
				} else {
					fmt.Printf("  %s %s\n", styleError.Render("✗"), i18n.T(i18n.StatusMismatch, name, email))
				}

				guarded, err := guard.Installed(a.git)
				if err != nil {
					return err
				}
				signed, err := signing.Enabled(a.git, res.ID)
				if err != nil {
					return err
				}
				fmt.Printf("  %s %s\n", styleDim.Render(i18n.T(i18n.StatusGuardLabel)), onOff(guarded))
				fmt.Printf("  %s %s\n", styleDim.Render(i18n.T(i18n.StatusSigningLabel)), onOff(signed))
			}
			return nil
		},
	}
}

func onOff(on bool) string {
	if on {
		return i18n.T(i18n.On)
	}
	return i18n.T(i18n.Off)
}
