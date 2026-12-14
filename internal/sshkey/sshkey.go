// Package sshkey generates SSH keys and keeps a single marker-delimited block in
// ~/.ssh/config in sync with the profile store, without touching entries the user
// added by hand outside that block.
package sshkey

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/MrBentastic/gident/internal/config"
	"github.com/MrBentastic/gident/internal/profile"
)

const (
	blockStart = "# >>> gident managed block >>>"
	blockEnd   = "# <<< gident managed block <<<"
)

// errDamagedBlock stops the write: without both markers, entries of the user could be lost.
var errDamagedBlock = errors.New("gident managed block is damaged, restore its start and end markers")

func KeyPaths(profileID string) (priv, pub string, err error) {
	dir, err := config.SSHKeyDir(profileID)
	if err != nil {
		return "", "", err
	}
	return filepath.Join(dir, "id_ed25519"), filepath.Join(dir, "id_ed25519.pub"), nil
}

// Generate creates an ed25519 key pair for profileID and returns the public key content.
// passphrase may be empty; the caller decides whether to prompt for one.
func Generate(profileID, email, passphrase string) (pubKey string, err error) {
	dir, err := config.SSHKeyDir(profileID)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}

	priv, pub, err := KeyPaths(profileID)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(priv); err == nil {
		return "", fmt.Errorf("SSH key already exists: %s", priv)
	}

	cmd, err := keygenCommand(email, priv, passphrase)
	if err != nil {
		return "", err
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("ssh-keygen: %w: %s", err, strings.TrimSpace(string(out)))
	}

	if err := os.Chmod(priv, 0o600); err != nil {
		return "", err
	}
	if err := os.Chmod(pub, 0o644); err != nil {
		return "", err
	}

	data, err := os.ReadFile(pub)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

// keygenCommand keeps the passphrase out of argv, which other users can read in the process list.
func keygenCommand(email, priv, passphrase string) (*exec.Cmd, error) {
	args := []string{"-q", "-t", "ed25519", "-C", email, "-f", priv}
	if passphrase == "" {
		return exec.Command("ssh-keygen", append(args, "-N", "")...), nil
	}

	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	cmd := exec.Command("ssh-keygen", args...)
	cmd.Env = append(os.Environ(),
		"SSH_ASKPASS="+exe,
		"SSH_ASKPASS_REQUIRE=force",
		NewPassphraseEnv+"="+passphrase,
	)
	return cmd, nil
}

func RemoveKey(profileID string) error {
	dir, err := config.SSHKeyDir(profileID)
	if err != nil {
		return err
	}
	return os.RemoveAll(dir)
}

// AskPassEnv is the environment variable AddToAgent uses to tell the gident
// binary, when re-invoked as SSH_ASKPASS, which profile's passphrase to supply.
const AskPassEnv = "GIDENT_ASKPASS_PROFILE"

// NewPassphraseEnv carries the passphrase of a key being created to the same SSH_ASKPASS hook.
const NewPassphraseEnv = "GIDENT_ASKPASS_NEW"

// AddToAgent loads a single key into ssh-agent. Additive only: unlike the legacy
// tool, this never clears other keys the user may have loaded. If a passphrase is
// stored in the OS keychain for this profile, it's supplied non-interactively via
// SSH_ASKPASS (re-invoking the current binary); otherwise ssh-add prompts as usual.
func AddToAgent(profileID string) error {
	priv, _, err := KeyPaths(profileID)
	if err != nil {
		return err
	}

	cmd := exec.Command("ssh-add", priv)
	if exe, err := os.Executable(); err == nil {
		cmd.Env = append(os.Environ(),
			"SSH_ASKPASS="+exe,
			"SSH_ASKPASS_REQUIRE=force",
			AskPassEnv+"="+profileID,
		)
		cmd.Stdin = nil
	}

	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("ssh-add: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// SyncConfig regenerates the gident-managed block in ~/.ssh/config from the given
// entries (the profile store is the single source of truth) and leaves everything
// outside the block untouched.
func SyncConfig(entries []profile.Entry) error {
	path, err := config.SSHConfigPath()
	if err != nil {
		return err
	}
	if target, err := filepath.EvalSymlinks(path); err == nil {
		path = target
	}

	existing, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}

	before, after, err := splitManagedBlock(string(existing))
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}

	var block strings.Builder
	block.WriteString(blockStart + "\n")
	block.WriteString("# Managed by gident: do not edit by hand, changes are overwritten.\n")
	for _, e := range entries {
		priv, _, err := KeyPaths(e.ID)
		if err != nil {
			return err
		}
		fmt.Fprintf(&block, "\nHost %s\n", e.HostAlias)
		fmt.Fprintf(&block, "    HostName %s\n", e.Host)
		fmt.Fprintf(&block, "    User git\n")
		fmt.Fprintf(&block, "    IdentityFile %s\n", quotePath(priv))
		fmt.Fprintf(&block, "    IdentitiesOnly yes\n")
	}
	block.WriteString("\n" + blockEnd + "\n")

	var out strings.Builder
	out.WriteString(before)
	out.WriteString(block.String())
	out.WriteString(after)

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(out.String()), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func quotePath(path string) string {
	if strings.Contains(path, " ") {
		return `"` + path + `"`
	}
	return path
}

func splitManagedBlock(content string) (before, after string, err error) {
	startIdx := strings.Index(content, blockStart)
	if startIdx == -1 {
		if strings.Contains(content, blockEnd) {
			return "", "", errDamagedBlock
		}
		trimmed := strings.TrimRight(content, "\n")
		if trimmed == "" {
			return "", "", nil
		}
		return trimmed + "\n\n", "", nil
	}

	before = strings.TrimRight(content[:startIdx], "\n")
	if before != "" {
		before += "\n\n"
	}

	endIdx := strings.Index(content, blockEnd)
	if endIdx == -1 || endIdx < startIdx {
		return "", "", errDamagedBlock
	}

	afterStart := endIdx + len(blockEnd)
	after = strings.TrimLeft(content[afterStart:], "\n")
	if after != "" {
		after = "\n" + after
	}
	return before, after, nil
}
