// Package repos remembers the repositories where a profile was applied.
package repos

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/pelletier/go-toml/v2"

	"github.com/MrBentastic/gident/internal/config"
)

type fileFormat struct {
	Repos []string `toml:"repos"`
}

func List() ([]string, error) {
	path, err := config.ReposPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var f fileFormat
	if err := toml.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}
	return f.Repos, nil
}

// Add records the root of a repository; adding it twice changes nothing.
func Add(root string) error {
	known, err := List()
	if err != nil {
		return err
	}
	root = filepath.Clean(filepath.FromSlash(root))
	if slices.Contains(known, root) {
		return nil
	}
	known = append(known, root)
	slices.Sort(known)

	data, err := toml.Marshal(fileFormat{Repos: known})
	if err != nil {
		return err
	}
	path, err := config.ReposPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
