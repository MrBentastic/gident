// Package gitcli wraps the git CLI via argv-only exec.Command calls (never shell strings).
package gitcli

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Client struct {
	Dir string // working directory; empty means current process dir
}

func New() *Client { return &Client{} }

type Error struct {
	Args   []string
	Stderr string
	Err    error
}

func (e *Error) Error() string {
	if e.Stderr != "" {
		return fmt.Sprintf("git %s: %s", strings.Join(e.Args, " "), e.Stderr)
	}
	return fmt.Sprintf("git %s: %v", strings.Join(e.Args, " "), e.Err)
}

func (e *Error) Unwrap() error { return e.Err }

func exitCode(err error) (int, bool) {
	var gerr *Error
	if !errors.As(err, &gerr) {
		return 0, false
	}
	var exitErr *exec.ExitError
	if !errors.As(gerr.Err, &exitErr) {
		return 0, false
	}
	return exitErr.ExitCode(), true
}

func (c *Client) run(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	if c.Dir != "" {
		cmd.Dir = c.Dir
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", &Error{Args: args, Stderr: strings.TrimSpace(stderr.String()), Err: err}
	}
	return strings.TrimSpace(stdout.String()), nil
}

func (c *Client) IsRepo() bool {
	_, err := c.run("rev-parse", "--is-inside-work-tree")
	return err == nil
}

func (c *Client) RepoRoot() (string, error) {
	return c.run("rev-parse", "--show-toplevel")
}

// LocalConfigGet returns (value, present, error). Absence of the key is not an error.
func (c *Client) LocalConfigGet(key string) (string, bool, error) {
	out, err := c.run("config", "--local", "--get", key)
	if err != nil {
		if code, ok := exitCode(err); ok && code == 1 {
			return "", false, nil
		}
		return "", false, err
	}
	return out, true, nil
}

// ConfigGet reads the effective value, whichever config file or override it comes from.
func (c *Client) ConfigGet(key string) (string, bool, error) {
	out, err := c.run("config", "--get", key)
	if err != nil {
		if code, ok := exitCode(err); ok && code == 1 {
			return "", false, nil
		}
		return "", false, err
	}
	return out, true, nil
}

func (c *Client) LocalConfigSet(key, value string) error {
	_, err := c.run("config", "--local", key, value)
	return err
}

func (c *Client) LocalConfigUnset(key string) error {
	_, err := c.run("config", "--local", "--unset", key)
	if err != nil {
		if code, ok := exitCode(err); ok && code == 5 {
			return nil
		}
		return err
	}
	return nil
}

func (c *Client) ApplyIdentity(name, email string) error {
	if err := c.LocalConfigSet("user.name", name); err != nil {
		return err
	}
	return c.LocalConfigSet("user.email", email)
}

func (c *Client) CurrentIdentity() (name, email string, err error) {
	name, _, err = c.LocalConfigGet("user.name")
	if err != nil {
		return "", "", err
	}
	email, _, err = c.LocalConfigGet("user.email")
	if err != nil {
		return "", "", err
	}
	return name, email, nil
}

// CommitterIdentity returns the identity git would record as committer right now.
func (c *Client) CommitterIdentity() (name, email string, err error) {
	ident, err := c.run("var", "GIT_COMMITTER_IDENT")
	if err != nil {
		return "", "", err
	}
	open, end := strings.LastIndex(ident, " <"), strings.LastIndex(ident, ">")
	if open == -1 || end < open {
		return "", "", fmt.Errorf("unexpected git identity %q", ident)
	}
	return ident[:open], ident[open+2 : end], nil
}

// HooksDir returns the absolute hooks directory, honoring core.hooksPath.
func (c *Client) HooksDir() (string, error) {
	return c.gitPath("--git-path", "hooks")
}

// CommonDir returns the absolute git directory shared by every worktree.
func (c *Client) CommonDir() (string, error) {
	return c.gitPath("--git-common-dir")
}

func (c *Client) gitPath(args ...string) (string, error) {
	out, err := c.run(append([]string{"rev-parse", "--path-format=absolute"}, args...)...)
	if err != nil {
		return "", err
	}
	return filepath.Clean(filepath.FromSlash(out)), nil
}

// RemoteURL returns (url, present, error) for the given remote name.
func (c *Client) RemoteURL(name string) (string, bool, error) {
	out, err := c.run("remote", "get-url", name)
	if err != nil {
		if code, ok := exitCode(err); ok && code == 2 {
			return "", false, nil
		}
		return "", false, err
	}
	return out, true, nil
}

func (c *Client) RemoteNames() ([]string, error) {
	out, err := c.run("remote")
	if err != nil {
		return nil, err
	}
	if out == "" {
		return nil, nil
	}
	return strings.Split(out, "\n"), nil
}

func (c *Client) Clone(url, dir string) error {
	args := []string{"clone", url}
	if dir != "" {
		args = append(args, dir)
	}
	cmd := exec.Command("git", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}
