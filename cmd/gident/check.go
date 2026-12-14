package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/MrBentastic/gident/internal/i18n"
	"github.com/MrBentastic/gident/internal/keychain"
	"github.com/MrBentastic/gident/internal/signing"
	"github.com/MrBentastic/gident/internal/sshkey"
)

func newCheckCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "check",
		Aliases: []string{"doctor"},
		Short:   i18n.T(i18n.CheckShort),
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
				fmt.Println(styleInfo.Render("ℹ"), i18n.T(i18n.CheckNoProfiles))
				return nil
			}

			healthy := true
			for _, e := range entries {
				priv, _, err := sshkey.KeyPaths(e.ID)
				if err != nil {
					return err
				}
				if _, err := os.Stat(priv); err != nil {
					fmt.Println(styleError.Render("✗"), i18n.T(i18n.CheckKeyMissing, e.ID, priv))
					healthy = false
					continue
				}
				keychainNote := ""
				if keychain.HasPassphrase(e.ID) {
					keychainNote = styleDim.Render(i18n.T(i18n.CheckKeychainNote))
				}
				fmt.Println(styleSuccess.Render("✓"), i18n.T(i18n.CheckKeyPresent, e.ID, keychainNote))
			}

			res, err := a.resolver.Resolve()
			if err != nil {
				fmt.Println(styleInfo.Render("ℹ"), err)
			} else {
				fmt.Println(styleSuccess.Render("✓"), i18n.T(i18n.CheckResolves, res.ID, string(res.Source)))
				if a.git.IsRepo() {
					name, email, err := a.git.CurrentIdentity()
					if err != nil {
						return err
					}
					if !res.Matches(name, email) {
						fmt.Println(styleError.Render("✗"), i18n.T(i18n.CheckMismatch))
						healthy = false
					}
					signed, err := signing.Enabled(a.git, res.ID)
					if err != nil {
						return err
					}
					if signed != res.Profile.Sign {
						fmt.Println(styleError.Render("✗"), i18n.T(i18n.CheckSigning, res.ID))
						healthy = false
					}
				}
			}

			if !healthy {
				return fmt.Errorf("%s", i18n.T(i18n.CheckErrUnhealthy))
			}
			return nil
		},
	}
}
