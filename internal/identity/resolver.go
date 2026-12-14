// Package identity resolves which profile applies to the current repo: repo override,
// then auto-detection from the remote host, then the global default.
package identity

import (
	"errors"
	"fmt"
	"strings"

	"github.com/MrBentastic/gident/internal/gitcli"
	"github.com/MrBentastic/gident/internal/giturl"
	"github.com/MrBentastic/gident/internal/profile"
	"github.com/MrBentastic/gident/internal/signing"
)

const overrideKey = "gident.profile"

// ErrNoProfile means no rule selects a profile for the current directory.
var ErrNoProfile = errors.New("no profile could be resolved: run 'gident use <profile>'")

type Source string

const (
	SourceOverride   Source = "repo override"
	SourceAutoDetect Source = "auto-detected from remote"
	SourceDefault    Source = "global default"
)

type Resolution struct {
	ID      string
	Profile profile.Profile
	Source  Source
}

type Resolver struct {
	Store *profile.Store
	Git   *gitcli.Client
}

func NewResolver(store *profile.Store, git *gitcli.Client) *Resolver {
	return &Resolver{Store: store, Git: git}
}

func (r *Resolver) Resolve() (*Resolution, error) {
	profiles, err := r.Store.Load()
	if err != nil {
		return nil, err
	}

	if r.Git.IsRepo() {
		id, ok, err := Override(r.Git)
		if err != nil {
			return nil, err
		}
		if ok {
			p, exists := profiles[id]
			if !exists {
				return nil, fmt.Errorf("repo override points to unknown profile %q", id)
			}
			return &Resolution{ID: id, Profile: p, Source: SourceOverride}, nil
		}

		if id, p, ok, err := r.autoDetect(profiles); err != nil {
			return nil, err
		} else if ok {
			return &Resolution{ID: id, Profile: p, Source: SourceAutoDetect}, nil
		}
	}

	defaultID, hasDefault, err := r.Store.GetDefault()
	if err != nil {
		return nil, err
	}
	if hasDefault {
		p, exists := profiles[defaultID]
		if !exists {
			return nil, fmt.Errorf("global default points to unknown profile %q", defaultID)
		}
		return &Resolution{ID: defaultID, Profile: p, Source: SourceDefault}, nil
	}

	return nil, ErrNoProfile
}

// UseHere sets a repo-local override and applies it to the current repo's git config.
func (r *Resolver) UseHere(id string) (profile.Profile, error) {
	if !r.Git.IsRepo() {
		return profile.Profile{}, fmt.Errorf("not inside a git repository")
	}
	p, err := r.Store.Get(id)
	if err != nil {
		return profile.Profile{}, err
	}
	if err := r.Git.LocalConfigSet(overrideKey, id); err != nil {
		return profile.Profile{}, err
	}
	if err := r.Git.ApplyIdentity(p.Name, p.Email); err != nil {
		return profile.Profile{}, err
	}
	if err := signing.Apply(r.Git, id, p); err != nil {
		return profile.Profile{}, err
	}
	return p, nil
}

// Override returns the profile chosen for this repo with 'gident use', if any.
func Override(git *gitcli.Client) (string, bool, error) {
	return git.LocalConfigGet(overrideKey)
}

// Matches reports whether a git identity is the one of the resolved profile.
func (r *Resolution) Matches(name, email string) bool {
	return name == r.Profile.Name && strings.EqualFold(email, r.Profile.Email)
}

// UseGlobal sets the fallback default profile used outside of any override/auto-detect match.
func (r *Resolver) UseGlobal(id string) (profile.Profile, error) {
	p, err := r.Store.Get(id)
	if err != nil {
		return profile.Profile{}, err
	}
	if err := r.Store.SetDefault(id); err != nil {
		return profile.Profile{}, err
	}
	return p, nil
}

func (r *Resolver) autoDetect(profiles map[string]profile.Profile) (string, profile.Profile, bool, error) {
	remotes, err := r.Git.RemoteNames()
	if err != nil {
		return "", profile.Profile{}, false, err
	}

	matched := map[string]profile.Profile{}
	for _, remote := range remotes {
		remoteURL, ok, err := r.Git.RemoteURL(remote)
		if err != nil {
			return "", profile.Profile{}, false, err
		}
		if !ok {
			continue
		}

		host := giturl.ExtractHost(remoteURL)
		if host == "" {
			continue
		}
		for id, p := range profiles {
			if p.HostAlias == host || p.Host == host {
				matched[id] = p
			}
		}
	}

	if len(matched) != 1 {
		return "", profile.Profile{}, false, nil
	}
	for id, p := range matched {
		return id, p, true, nil
	}
	return "", profile.Profile{}, false, nil
}
