package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/MrBentastic/gident/internal/i18n"
	"github.com/MrBentastic/gident/internal/keychain"
	"github.com/MrBentastic/gident/internal/profile"
	"github.com/MrBentastic/gident/internal/sshkey"
)

func newNewCmd() *cobra.Command {
	var (
		name, email, provider, host, hostAlias string
		tags                                   []string
		passphrase, sign                       bool
	)

	cmd := &cobra.Command{
		Use:     "new <id>",
		Aliases: []string{"create", "add"},
		Short:   i18n.T(i18n.NewShort),
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id := args[0]
			if err := profile.ValidateID(id); err != nil {
				return err
			}

			reader := bufio.NewReader(os.Stdin)
			if name == "" {
				name = promptLine(reader, i18n.T(i18n.NewPromptName))
			}
			if email == "" {
				email = promptLine(reader, i18n.T(i18n.NewPromptEmail))
			}
			if provider == "" {
				provider = promptLine(reader, i18n.T(i18n.NewPromptProvider))
			}
			if host == "" {
				host = defaultHost(provider)
			}
			if host == "" {
				host = promptLine(reader, i18n.T(i18n.NewPromptHost))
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
				Sign:      sign,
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
				pass, err = promptPassword(i18n.T(i18n.NewPromptPassphrase))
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
					fmt.Println(styleInfo.Render("ℹ"), i18n.T(i18n.NewKeychainStoreFail, err))
				} else {
					fmt.Println(styleSuccess.Render("✓"), i18n.T(i18n.NewKeychainStored))
				}
			}

			if err := a.syncFiles(); err != nil {
				return err
			}

			fmt.Println(styleSuccess.Render("✓"), i18n.T(i18n.NewCreated, id))
			fmt.Println()
			fmt.Println(styleBold.Render(i18n.T(i18n.NewPubkeyHeading, provider)))
			fmt.Println(pubKey)
			if sign {
				fmt.Println()
				fmt.Println(styleInfo.Render("ℹ"), i18n.T(i18n.SigningRegister))
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&name, "name", "", i18n.T(i18n.NewFlagName))
	cmd.Flags().StringVar(&email, "email", "", i18n.T(i18n.NewFlagEmail))
	cmd.Flags().StringVar(&provider, "provider", "", i18n.T(i18n.NewFlagProvider))
	cmd.Flags().StringVar(&host, "host", "", i18n.T(i18n.NewFlagHost))
	cmd.Flags().StringVar(&hostAlias, "host-alias", "", i18n.T(i18n.NewFlagHostAlias))
	cmd.Flags().StringSliceVar(&tags, "tags", nil, i18n.T(i18n.NewFlagTags))
	cmd.Flags().BoolVar(&passphrase, "passphrase", false, i18n.T(i18n.NewFlagPassphrase))
	cmd.Flags().BoolVar(&sign, "sign", false, i18n.T(i18n.FlagSign))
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
