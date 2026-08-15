package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newUseCmd() *cobra.Command {
	var global bool

	cmd := &cobra.Command{
		Use:   "use <profile>",
		Short: "Apply a profile to this repo, or set the global default with --global",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			a, err := newApp()
			if err != nil {
				return err
			}
			id := args[0]

			if global {
				p, err := a.resolver.UseGlobal(id)
				if err != nil {
					return err
				}
				fmt.Println(styleSuccess.Render("✓"), "global default set:", p.Name, "<"+p.Email+">")
				return nil
			}

			p, err := a.resolver.UseHere(id)
			if err != nil {
				return err
			}
			fmt.Println(styleSuccess.Render("✓"), "repo now uses", id+":", p.Name, "<"+p.Email+">")
			return nil
		},
	}

	cmd.Flags().BoolVar(&global, "global", false, "set the global default profile instead of a repo override")
	return cmd
}
