package main

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/MrBentastic/gident/internal/i18n"
)

func newListCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   i18n.T(i18n.ListShort),
		RunE: func(cmd *cobra.Command, args []string) error {
			a, err := newApp()
			if err != nil {
				return err
			}

			entries, err := a.store.List()
			if err != nil {
				return err
			}
			if len(entries) == 0 {
				fmt.Println(styleDim.Render(i18n.T(i18n.ListEmpty)))
				return nil
			}

			defaultID, hasDefault, err := a.store.GetDefault()
			if err != nil {
				return err
			}

			for _, e := range entries {
				marker := ""
				if hasDefault && e.ID == defaultID {
					marker = styleActive.Render(i18n.T(i18n.ListDefaultMarker))
				}
				fmt.Printf("%s%s\n", styleBold.Render(e.ID), marker)
				fmt.Printf("  %s %s <%s>\n", styleDim.Render(i18n.T(i18n.ListNameLabel)), e.Name, e.Email)
				fmt.Printf("  %s %s\n", styleDim.Render(i18n.T(i18n.ListHostLabel)), e.HostAlias)
				if len(e.Tags) > 0 {
					fmt.Printf("  %s %v\n", styleDim.Render(i18n.T(i18n.ListTagsLabel)), e.Tags)
				}
			}
			return nil
		},
	}
}
