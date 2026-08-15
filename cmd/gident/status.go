package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "status",
		Aliases: []string{"st"},
		Short:   "Show which profile resolves here and why",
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
			fmt.Printf("  %s %s <%s>\n", styleDim.Render("identity:"), res.Profile.Name, res.Profile.Email)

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
				fmt.Println(styleBold.Render("Repository:"))
				fmt.Printf("  %s %s\n", styleDim.Render("path:"), root)
				if name == res.Profile.Name && email == res.Profile.Email {
					fmt.Printf("  %s local config matches\n", styleSuccess.Render("✓"))
				} else {
					fmt.Printf("  %s local config does not match (found %s <%s>)\n", styleError.Render("✗"), name, email)
				}
			}
			return nil
		},
	}
}
