package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/MrBentastic/gident/internal/i18n"
	"github.com/MrBentastic/gident/internal/keychain"
	"github.com/MrBentastic/gident/internal/sshkey"
)

func newDeleteCmd() *cobra.Command {
	var yes bool

	cmd := &cobra.Command{
		Use:     "delete <id>",
		Aliases: []string{"rm", "remove"},
		Short:   i18n.T(i18n.DeleteShort),
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id := args[0]
			a, err := newApp()
			if err != nil {
				return err
			}

			if _, err := a.store.Get(id); err != nil {
				return err
			}
			if defaultID, has, err := a.store.GetDefault(); err != nil {
				return err
			} else if has && defaultID == id {
				return fmt.Errorf("%s", i18n.T(i18n.DeleteErrDefault, id))
			}

			if !yes {
				reader := bufio.NewReader(os.Stdin)
				answer := promptLine(reader, i18n.T(i18n.DeleteConfirm, id))
				if strings.ToLower(answer) != "y" && strings.ToLower(answer) != "o" {
					fmt.Println(styleInfo.Render("ℹ"), i18n.T(i18n.DeleteCancelled))
					return nil
				}
			}

			if err := a.store.Delete(id); err != nil {
				return err
			}
			if err := sshkey.RemoveKey(id); err != nil {
				return err
			}
			_ = keychain.DeletePassphrase(id)

			entries, err := a.store.List()
			if err != nil {
				return err
			}
			if err := sshkey.SyncConfig(entries); err != nil {
				return err
			}

			fmt.Println(styleSuccess.Render("✓"), i18n.T(i18n.DeleteDeleted, id))
			return nil
		},
	}

	cmd.Flags().BoolVarP(&yes, "yes", "y", false, i18n.T(i18n.DeleteFlagYes))
	return cmd
}
