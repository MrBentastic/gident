package main

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/MrBentastic/gident/internal/i18n"
	"github.com/MrBentastic/gident/internal/settings"
)

func newLangCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "lang [en|fr]",
		Short: i18n.T(i18n.LangShort),
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				fmt.Println(i18n.T(i18n.LangCurrent, string(i18n.Current())))
				return nil
			}

			l, err := i18n.ParseLang(args[0])
			if err != nil {
				return err
			}
			if err := settings.SetLang(l); err != nil {
				return err
			}
			i18n.SetLang(l)
			fmt.Println(styleSuccess.Render("✓"), i18n.T(i18n.LangSet, string(l)))
			return nil
		},
	}
}
