// Package signing configures SSH commit signing with the key of a profile.
package signing

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/MrBentastic/gident/internal/config"
	"github.com/MrBentastic/gident/internal/gitcli"
	"github.com/MrBentastic/gident/internal/profile"
	"github.com/MrBentastic/gident/internal/sshkey"
)

const (
	formatKey         = "gpg.format"
	signingKeyKey     = "user.signingkey"
	signCommitsKey    = "commit.gpgsign"
	signTagsKey       = "tag.gpgsign"
	allowedSignersKey = "gpg.ssh.allowedSignersFile"
)

// Apply turns signing on or off in the repo, depending on the profile.
// Turning it off only touches settings gident wrote itself.
func Apply(git *gitcli.Client, id string, p profile.Profile) error {
	if !p.Sign {
		return remove(git)
	}

	priv, _, err := sshkey.KeyPaths(id)
	if err != nil {
		return err
	}
	if _, err := os.Stat(priv); err != nil {
		return fmt.Errorf("signing key: %w", err)
	}
	settings := [][2]string{
		{formatKey, "ssh"},
		{signingKeyKey, filepath.ToSlash(priv)},
		{signCommitsKey, "true"},
		{signTagsKey, "true"},
	}
	for _, s := range settings {
		if err := git.LocalConfigSet(s[0], s[1]); err != nil {
			return err
		}
	}
	return useAllowedSigners(git)
}

// Enabled reports whether this repo signs commits with the key of the profile.
func Enabled(git *gitcli.Client, id string) (bool, error) {
	priv, _, err := sshkey.KeyPaths(id)
	if err != nil {
		return false, err
	}
	key, _, err := git.ConfigGet(signingKeyKey)
	if err != nil {
		return false, err
	}
	sign, _, err := git.ConfigGet(signCommitsKey)
	if err != nil {
		return false, err
	}
	return sign == "true" && key == filepath.ToSlash(priv), nil
}

// SyncAllowedSigners rewrites the file git uses to verify signatures locally.
func SyncAllowedSigners(entries []profile.Entry) error {
	path, err := config.AllowedSignersPath()
	if err != nil {
		return err
	}
	var out strings.Builder
	for _, e := range entries {
		_, pub, err := sshkey.KeyPaths(e.ID)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(pub)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		fields := strings.Fields(string(data))
		if len(fields) < 2 {
			return fmt.Errorf("invalid public key: %s", pub)
		}
		fmt.Fprintf(&out, "%s namespaces=\"git\" %s %s\n", e.Email, fields[0], fields[1])
	}
	return os.WriteFile(path, []byte(out.String()), 0o644)
}

func useAllowedSigners(git *gitcli.Client) error {
	path, err := config.AllowedSignersPath()
	if err != nil {
		return err
	}
	_, configured, err := git.ConfigGet(allowedSignersKey)
	if err != nil || configured {
		return err
	}
	return git.LocalConfigSet(allowedSignersKey, filepath.ToSlash(path))
}

func remove(git *gitcli.Client) error {
	key, ok, err := git.LocalConfigGet(signingKeyKey)
	if err != nil || !ok {
		return err
	}
	root, err := config.SSHKeyRoot()
	if err != nil {
		return err
	}
	if !strings.HasPrefix(key, filepath.ToSlash(root)+"/") {
		return nil
	}
	for _, name := range []string{formatKey, signingKeyKey, signCommitsKey, signTagsKey} {
		if err := git.LocalConfigUnset(name); err != nil {
			return err
		}
	}

	signers, err := config.AllowedSignersPath()
	if err != nil {
		return err
	}
	if current, _, err := git.LocalConfigGet(allowedSignersKey); err != nil || current != filepath.ToSlash(signers) {
		return err
	}
	return git.LocalConfigUnset(allowedSignersKey)
}
