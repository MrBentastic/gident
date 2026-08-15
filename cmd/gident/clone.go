package main

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/MrBentastic/gident/internal/gitcli"
	"github.com/MrBentastic/gident/internal/giturl"
	"github.com/MrBentastic/gident/internal/profile"
)

func newCloneCmd() *cobra.Command {
	var profileFlag string

	cmd := &cobra.Command{
		Use:   "clone <url> [dir]",
		Short: "Clone a repo using a resolved profile's SSH identity",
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
			fmt.Println(styleInfo.Render("ℹ"), "cloning with profile", id)

			if err := a.git.Clone(transformed, dir); err != nil {
				return err
			}

			targetDir := dir
			if targetDir == "" {
				targetDir = giturl.RepoName(rawURL)
			}

			repoGit := &gitcli.Client{Dir: targetDir}
			if err := repoGit.ApplyIdentity(p.Name, p.Email); err != nil {
				return err
			}
			if err := repoGit.LocalConfigSet("gident.profile", id); err != nil {
				return err
			}

			fmt.Println(styleSuccess.Render("✓"), "cloned to", targetDir)
			fmt.Println(styleSuccess.Render("✓"), "identity applied:", p.Name, "<"+p.Email+">")
			return nil
		},
	}

	cmd.Flags().StringVar(&profileFlag, "profile", "", "profile id to use (skips auto-detection from the URL host)")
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
			return "", profile.Profile{}, fmt.Errorf("no profile matches host %q and no global default is set; pass --profile", host)
		}
		p, err := a.store.Get(defaultID)
		return defaultID, p, err
	default:
		return "", profile.Profile{}, fmt.Errorf("multiple profiles match host %q; pass --profile to disambiguate", host)
	}
}
