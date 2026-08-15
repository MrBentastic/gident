package main

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/MrBentastic/gident/internal/sshkey"
)

func newEditCmd() *cobra.Command {
	var name, email string
	var tags []string

	cmd := &cobra.Command{
		Use:   "edit <id>",
		Short: "Edit a profile's name, email or tags",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id := args[0]
			a, err := newApp()
			if err != nil {
				return err
			}

			p, err := a.store.Get(id)
			if err != nil {
				return err
			}
			if name != "" {
				p.Name = name
			}
			if email != "" {
				p.Email = email
			}
			if cmd.Flags().Changed("tags") {
				p.Tags = tags
			}

			if err := a.store.Update(id, p); err != nil {
				return err
			}

			entries, err := a.store.List()
			if err != nil {
				return err
			}
			if err := sshkey.SyncConfig(entries); err != nil {
				return err
			}

			fmt.Println(styleSuccess.Render("✓"), "profile", id, "updated")
			return nil
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "new display name")
	cmd.Flags().StringVar(&email, "email", "", "new email")
	cmd.Flags().StringSliceVar(&tags, "tags", nil, "new tags (replaces existing)")
	return cmd
}
