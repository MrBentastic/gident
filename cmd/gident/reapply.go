package main

import (
	"errors"
	"fmt"

	"github.com/MrBentastic/gident/internal/gitcli"
	"github.com/MrBentastic/gident/internal/i18n"
	"github.com/MrBentastic/gident/internal/identity"
	"github.com/MrBentastic/gident/internal/repos"
	"github.com/MrBentastic/gident/internal/signing"
)

// rememberRepo never fails the caller: the identity is already applied at this point.
func rememberRepo(git *gitcli.Client) {
	root, err := git.RepoRoot()
	if err == nil {
		err = repos.Add(root)
	}
	if err != nil {
		fmt.Println(styleInfo.Render("ℹ"), i18n.T(i18n.RepoNotRemembered, err))
	}
}

// outdatedRepos lists the known repos that use a profile but do not match it anymore.
func (a *app) outdatedRepos(id string) ([]*gitcli.Client, error) {
	p, err := a.store.Get(id)
	if err != nil {
		return nil, err
	}
	known, err := repos.List()
	if err != nil {
		return nil, err
	}

	var outdated []*gitcli.Client
	for _, root := range known {
		git := &gitcli.Client{Dir: root}
		if !git.IsRepo() {
			continue
		}
		used, _, err := identity.Override(git)
		if err != nil {
			return nil, err
		}
		if used != id {
			continue
		}
		name, email, err := git.CurrentIdentity()
		if err != nil {
			return nil, err
		}
		signed, err := signing.Enabled(git, id)
		if err != nil {
			return nil, err
		}
		if name != p.Name || email != p.Email || signed != p.Sign {
			outdated = append(outdated, git)
		}
	}
	return outdated, nil
}

func (a *app) reapply(id string, outdated []*gitcli.Client) error {
	var failures []error
	for _, git := range outdated {
		if _, err := identity.NewResolver(a.store, git).UseHere(id); err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", git.Dir, err))
		}
	}
	return errors.Join(failures...)
}
