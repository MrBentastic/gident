package main

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/MrBentastic/gident/internal/i18n"
)

func newUseCmd() *cobra.Command {
	var global bool

	cmd := &cobra.Command{
		Use:   "use <profile>",
		Short: i18n.T(i18n.UseShort),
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
				fmt.Println(styleSuccess.Render("✓"), i18n.T(i18n.UseGlobalSet, p.Name, p.Email))
				return nil
			}

			p, err := a.resolver.UseHere(id)
			if err != nil {
				return err
			}
			fmt.Println(styleSuccess.Render("✓"), i18n.T(i18n.UseRepoSet, id, p.Name, p.Email))
			if p.Sign {
				fmt.Println(styleSuccess.Render("✓"), i18n.T(i18n.SigningOn))
			}
			rememberRepo(a.git)
			enableGuardByDefault(a.git)
			unlockKey(id)
			return nil
		},
	}

	cmd.Flags().BoolVar(&global, "global", false, i18n.T(i18n.UseFlagGlobal))
	return cmd
}
