// Package config resolves filesystem locations used by gident (XDG config dir, SSH key dir).
package config

import (
	"os"
	"path/filepath"
)

func Dir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "gident"), nil
}

func ProfilesPath() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "profiles.toml"), nil
}

// ReposPath lists the repositories where a profile was applied.
func ReposPath() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "repos.toml"), nil
}

// AllowedSignersPath is the file git reads to verify SSH signatures locally.
func AllowedSignersPath() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "allowed_signers"), nil
}

func SSHKeyRoot() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".ssh", "gident"), nil
}

func SSHKeyDir(profileID string) (string, error) {
	root, err := SSHKeyRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, profileID), nil
}

func SSHConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".ssh", "config"), nil
}
