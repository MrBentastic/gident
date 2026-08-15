package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/MrBentastic/gident/internal/keychain"
	"github.com/MrBentastic/gident/internal/profile"
	"github.com/MrBentastic/gident/internal/sshkey"
)

func newNewCmd() *cobra.Command {
	var (
		name, email, provider, host, hostAlias string
		tags                                   []string
		passphrase                             bool
	)

	cmd := &cobra.Command{
		Use:     "new <id>",
		Aliases: []string{"create", "add"},
		Short:   "Create a profile and generate its SSH key",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id := args[0]
			if err := profile.ValidateID(id); err != nil {
				return err
			}

			reader := bufio.NewReader(os.Stdin)
			if name == "" {
				name = promptLine(reader, "Display name (for commits): ")
			}
			if email == "" {
				email = promptLine(reader, "Email: ")
			}
			if provider == "" {
				provider = promptLine(reader, "Provider (github/gitlab/other): ")
			}
			if host == "" {
				host = defaultHost(provider)
			}
			if host == "" {
				host = promptLine(reader, "Host (e.g. github.com): ")
			}
			if hostAlias == "" {
				hostAlias = strings.ReplaceAll(id, "_", "-")
			}

			p := profile.Profile{
				Name:      name,
				Email:     email,
				Provider:  provider,
				Host:      host,
				HostAlias: hostAlias,
				Tags:      tags,
			}

			a, err := newApp()
			if err != nil {
				return err
			}
			if err := a.store.Create(id, p); err != nil {
				return err
			}

			var pass string
			if passphrase {
				pass, err = promptPassword("SSH key passphrase (leave empty for none): ")
				if err != nil {
					return err
				}
			}
			pubKey, err := sshkey.Generate(id, email, pass)
			if err != nil {
				_ = a.store.Delete(id)
				return err
			}

			if pass != "" {
				if err := keychain.SetPassphrase(id, pass); err != nil {
					fmt.Println(styleInfo.Render("ℹ"), "could not store passphrase in system keychain:", err)
				} else {
					fmt.Println(styleSuccess.Render("✓"), "passphrase stored in system keychain")
				}
			}

			entries, err := a.store.List()
			if err != nil {
				return err
			}
			if err := sshkey.SyncConfig(entries); err != nil {
				return err
			}

			fmt.Println(styleSuccess.Render("✓"), "profile", id, "created")
			fmt.Println()
			fmt.Println(styleBold.Render("Public key (add it to " + provider + "):"))
			fmt.Println(pubKey)
			return nil
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "display name for commits")
	cmd.Flags().StringVar(&email, "email", "", "email for commits and the SSH key")
	cmd.Flags().StringVar(&provider, "provider", "", "github, gitlab, or other")
	cmd.Flags().StringVar(&host, "host", "", "SSH host (defaults based on provider)")
	cmd.Flags().StringVar(&hostAlias, "host-alias", "", "SSH config Host alias (defaults to <id> with _ replaced by -)")
	cmd.Flags().StringSliceVar(&tags, "tags", nil, "tags for filtering")
	cmd.Flags().BoolVar(&passphrase, "passphrase", false, "prompt for an SSH key passphrase")
	return cmd
}

func defaultHost(provider string) string {
	switch strings.ToLower(provider) {
	case "github":
		return "github.com"
	case "gitlab":
		return "gitlab.com"
	default:
		return ""
	}
}

func promptLine(reader *bufio.Reader, label string) string {
	fmt.Print(label)
	line, _ := reader.ReadString('\n')
	return strings.TrimSpace(line)
}

func promptPassword(label string) (string, error) {
	fmt.Print(label)
	b, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(b)), nil
}
