package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newListCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List all profiles",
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
				fmt.Println(styleDim.Render("No profiles yet. Run 'gident new <id>' to create one."))
				return nil
			}

			defaultID, hasDefault, err := a.store.GetDefault()
			if err != nil {
				return err
			}

			for _, e := range entries {
				marker := ""
				if hasDefault && e.ID == defaultID {
					marker = styleActive.Render(" (default)")
				}
				fmt.Printf("%s%s\n", styleBold.Render(e.ID), marker)
				fmt.Printf("  %s %s <%s>\n", styleDim.Render("name:"), e.Name, e.Email)
				fmt.Printf("  %s %s\n", styleDim.Render("host:"), e.HostAlias)
				if len(e.Tags) > 0 {
					fmt.Printf("  %s %v\n", styleDim.Render("tags:"), e.Tags)
				}
			}
			return nil
		},
	}
}
