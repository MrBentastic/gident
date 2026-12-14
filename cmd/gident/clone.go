package main

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/MrBentastic/gident/internal/gitcli"
	"github.com/MrBentastic/gident/internal/giturl"
	"github.com/MrBentastic/gident/internal/i18n"
	"github.com/MrBentastic/gident/internal/identity"
	"github.com/MrBentastic/gident/internal/profile"
)

func newCloneCmd() *cobra.Command {
	var profileFlag string

	cmd := &cobra.Command{
		Use:   "clone <url> [dir]",
		Short: i18n.T(i18n.CloneShort),
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			a, err := newApp()
			if err != nil {
				return err
			}

			rawURL := args[0]
			dir := ""
			if len(args) > 1 {
				dir = args[1]
			}

			id, p, err := resolveCloneProfile(a, rawURL, profileFlag)
			if err != nil {
				return err
			}

			transformed := giturl.RewriteHost(rawURL, p.HostAlias)
			fmt.Println(styleInfo.Render("ℹ"), i18n.T(i18n.CloneCloning, id))

			unlockKey(id)
			if err := a.git.Clone(transformed, dir); err != nil {
				return err
			}

			targetDir := dir
			if targetDir == "" {
				targetDir = giturl.RepoName(rawURL)
			}

			repoGit := &gitcli.Client{Dir: targetDir}
			if _, err := identity.NewResolver(a.store, repoGit).UseHere(id); err != nil {
				return err
			}

			fmt.Println(styleSuccess.Render("✓"), i18n.T(i18n.CloneCloned, targetDir))
			fmt.Println(styleSuccess.Render("✓"), i18n.T(i18n.CloneIdentityApplied, p.Name, p.Email))
			rememberRepo(repoGit)
			enableGuardByDefault(repoGit)
			return nil
		},
	}

	cmd.Flags().StringVar(&profileFlag, "profile", "", i18n.T(i18n.CloneFlagProfile))
	return cmd
}

func resolveCloneProfile(a *app, rawURL, explicit string) (string, profile.Profile, error) {
	if explicit != "" {
		p, err := a.store.Get(explicit)
		return explicit, p, err
	}

	entries, err := a.store.List()
	if err != nil {
		return "", profile.Profile{}, err
	}

	host := giturl.ExtractHost(rawURL)
	var matches []profile.Entry
	for _, e := range entries {
		if e.Host == host || e.HostAlias == host {
			matches = append(matches, e)
		}
	}

	switch len(matches) {
	case 1:
		return matches[0].ID, matches[0].Profile, nil
	case 0:
		defaultID, has, err := a.store.GetDefault()
		if err != nil {
			return "", profile.Profile{}, err
		}
		if !has {
			return "", profile.Profile{}, fmt.Errorf("%s", i18n.T(i18n.CloneErrNoMatch, host))
		}
		p, err := a.store.Get(defaultID)
		return defaultID, p, err
	default:
		return "", profile.Profile{}, fmt.Errorf("%s", i18n.T(i18n.CloneErrMultiMatch, host))
	}
}
