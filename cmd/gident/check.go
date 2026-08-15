package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/MrBentastic/gident/internal/keychain"
	"github.com/MrBentastic/gident/internal/sshkey"
)

func newCheckCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "check",
		Aliases: []string{"doctor"},
		Short:   "Validate profile and SSH configuration health",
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
				fmt.Println(styleInfo.Render("ℹ"), "no profiles yet")
				return nil
			}

			healthy := true
			for _, e := range entries {
				priv, _, err := sshkey.KeyPaths(e.ID)
				if err != nil {
					return err
				}
				if _, err := os.Stat(priv); err != nil {
					fmt.Println(styleError.Render("✗"), e.ID+":", "SSH key missing at", priv)
					healthy = false
					continue
				}
				keychainNote := ""
				if keychain.HasPassphrase(e.ID) {
					keychainNote = styleDim.Render(" (passphrase in keychain)")
				}
				fmt.Println(styleSuccess.Render("✓"), e.ID+":", "SSH key present"+keychainNote)
			}

			res, err := a.resolver.Resolve()
			if err != nil {
				fmt.Println(styleInfo.Render("ℹ"), err)
			} else {
				fmt.Println(styleSuccess.Render("✓"), "resolves to", res.ID, "("+string(res.Source)+")")
				if a.git.IsRepo() {
					name, email, err := a.git.CurrentIdentity()
					if err != nil {
						return err
					}
					if name != res.Profile.Name || email != res.Profile.Email {
						fmt.Println(styleError.Render("✗"), "local git config does not match resolved profile")
						healthy = false
					}
				}
			}

			if !healthy {
				return fmt.Errorf("health check found issues")
			}
			return nil
		},
	}
}
