package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/MrBentastic/gident/internal/i18n"
)

func newEditCmd() *cobra.Command {
	var name, email string
	var tags []string
	var sign, yes bool

	cmd := &cobra.Command{
		Use:   "edit <id>",
		Short: i18n.T(i18n.EditShort),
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
			if cmd.Flags().Changed("sign") {
				p.Sign = sign
			}

			if err := a.store.Update(id, p); err != nil {
				return err
			}

			if err := a.syncFiles(); err != nil {
				return err
			}

			fmt.Println(styleSuccess.Render("✓"), i18n.T(i18n.EditUpdated, id))
			if cmd.Flags().Changed("sign") && sign {
				fmt.Println(styleInfo.Render("ℹ"), i18n.T(i18n.SigningRegister))
			}
			return offerReapply(a, id, yes)
		},
	}

	cmd.Flags().StringVar(&name, "name", "", i18n.T(i18n.EditFlagName))
	cmd.Flags().StringVar(&email, "email", "", i18n.T(i18n.EditFlagEmail))
	cmd.Flags().StringSliceVar(&tags, "tags", nil, i18n.T(i18n.EditFlagTags))
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, i18n.T(i18n.EditFlagYes))
	cmd.Flags().BoolVar(&sign, "sign", false, i18n.T(i18n.FlagSign))
	return cmd
}

func offerReapply(a *app, id string, yes bool) error {
	outdated, err := a.outdatedRepos(id)
	if err != nil {
		return err
	}
	if len(outdated) > 0 {
		fmt.Println(styleInfo.Render("ℹ"), i18n.T(i18n.EditOutdated))
		for _, git := range outdated {
			fmt.Println("  " + git.Dir)
		}
		if !yes {
			answer := strings.ToLower(promptLine(bufio.NewReader(os.Stdin), i18n.T(i18n.EditConfirm)))
			yes = answer == "y" || answer == "o"
		}
		if yes {
			if err := a.reapply(id, outdated); err != nil {
				return err
			}
			fmt.Println(styleSuccess.Render("✓"), i18n.T(i18n.EditReapplied))
		}
	}
	fmt.Println(styleInfo.Render("ℹ"), i18n.T(i18n.EditReapply, id))
	return nil
}
