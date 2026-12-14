// Package guard installs a pre-commit hook that refuses commits made under the wrong identity.
package guard

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/MrBentastic/gident/internal/gitcli"
)

const (
	blockStart = "# >>> gident guard >>>"
	blockEnd   = "# <<< gident guard <<<"
	optOutKey  = "gident.guard"
)

var (
	// ErrSharedHooks means the hooks directory is managed elsewhere, for example by Husky.
	ErrSharedHooks = errors.New("hooks directory is managed outside of .git/hooks")
	// ErrForeignHook means an existing hook is not a shell script gident can extend.
	ErrForeignHook = errors.New("existing pre-commit hook is not a shell script")
	// ErrDamagedBlock means the gident block was edited and can no longer be located safely.
	ErrDamagedBlock = errors.New("gident block in the pre-commit hook is damaged")
)

var shellShebang = regexp.MustCompile(`^#!\s*(/usr/bin/env\s+|/(usr/)?bin/)(sh|bash|dash|zsh)\b`)

// Enable installs the hook and clears a previous opt-out.
func Enable(git *gitcli.Client, executable string) error {
	if err := install(git, executable); err != nil {
		return err
	}
	return git.LocalConfigUnset(optOutKey)
}

// EnableByDefault installs the hook unless the user turned the guard off in this repo.
func EnableByDefault(git *gitcli.Client, executable string) (bool, error) {
	value, _, err := git.LocalConfigGet(optOutKey)
	if err != nil {
		return false, err
	}
	if value == "false" {
		return false, nil
	}
	return true, install(git, executable)
}

// Disable removes the hook and remembers the choice for this repo.
func Disable(git *gitcli.Client) error {
	path, err := hookPath(git)
	if err != nil {
		return err
	}
	content, err := readHook(path)
	if err != nil {
		return err
	}
	rest, found, err := removeBlock(content)
	if err != nil {
		return err
	}
	if found {
		if isEmptyScript(rest) {
			err = os.Remove(path)
		} else {
			err = writeHook(path, rest)
		}
		if err != nil {
			return err
		}
	}
	return git.LocalConfigSet(optOutKey, "false")
}

func Installed(git *gitcli.Client) (bool, error) {
	path, err := hookPath(git)
	if err != nil {
		return false, err
	}
	content, err := readHook(path)
	if err != nil {
		return false, err
	}
	_, found, err := removeBlock(content)
	if err != nil || !found {
		return false, err
	}
	return isExecutable(path)
}

func install(git *gitcli.Client, executable string) error {
	path, err := hookPath(git)
	if err != nil {
		return err
	}
	private, err := isPrivateHooksDir(git, filepath.Dir(path))
	if err != nil {
		return err
	}
	if !private {
		return ErrSharedHooks
	}

	content, err := readHook(path)
	if err != nil {
		return err
	}
	content, _, err = removeBlock(content)
	if err != nil {
		return err
	}
	if content == "" {
		content = "#!/bin/sh\n"
	}
	if !shellShebang.MatchString(content) {
		return ErrForeignHook
	}

	shebang, rest, _ := strings.Cut(content, "\n")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return writeHook(path, shebang+"\n"+hookBlock(executable)+rest)
}

func hookBlock(executable string) string {
	return fmt.Sprintf(`%s
gident_bin=%s
[ -x "$gident_bin" ] || gident_bin=$(command -v gident || true)
if [ -n "$gident_bin" ]; then
  "$gident_bin" guard verify || exit 1
else
  echo "gident: command not found, commit identity not verified" >&2
fi
%s
`, blockStart, shellQuote(filepath.ToSlash(executable)), blockEnd)
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func removeBlock(content string) (rest string, found bool, err error) {
	start := strings.Index(content, blockStart)
	end := strings.Index(content, blockEnd)
	if start == -1 && end == -1 {
		return content, false, nil
	}
	if start == -1 || end < start {
		return "", false, ErrDamagedBlock
	}
	after := strings.TrimPrefix(content[end+len(blockEnd):], "\n")
	return content[:start] + after, true, nil
}

func isEmptyScript(content string) bool {
	_, body, _ := strings.Cut(content, "\n")
	return strings.TrimSpace(body) == ""
}

func hookPath(git *gitcli.Client) (string, error) {
	dir, err := git.HooksDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "pre-commit"), nil
}

func isPrivateHooksDir(git *gitcli.Client, hooksDir string) (bool, error) {
	commonDir, err := git.CommonDir()
	if err != nil {
		return false, err
	}
	return filepath.Clean(hooksDir) == filepath.Join(commonDir, "hooks"), nil
}

func readHook(path string) (string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	return string(data), err
}

func writeHook(path, content string) error {
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		return err
	}
	return os.Chmod(path, 0o755)
}
