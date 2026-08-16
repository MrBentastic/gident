// Package settings stores app-wide preferences (currently just the interface
// language) separately from the identity profile store.
package settings

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/pelletier/go-toml/v2"

	"github.com/MrBentastic/gident/internal/config"
	"github.com/MrBentastic/gident/internal/i18n"
)

type fileFormat struct {
	Lang string `toml:"lang,omitempty"`
}

func path() (string, error) {
	dir, err := config.Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "settings.toml"), nil
}

func Load() (i18n.Lang, error) {
	p, err := path()
	if err != nil {
		return i18n.EN, err
	}

	data, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return i18n.EN, nil
	}
	if err != nil {
		return i18n.EN, err
	}

	var f fileFormat
	if err := toml.Unmarshal(data, &f); err != nil {
		return i18n.EN, err
	}
	if f.Lang == "" {
		return i18n.EN, nil
	}
	return i18n.ParseLang(f.Lang)
}

func SetLang(l i18n.Lang) error {
	p, err := path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}

	data, err := toml.Marshal(fileFormat{Lang: string(l)})
	if err != nil {
		return err
	}

	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}
