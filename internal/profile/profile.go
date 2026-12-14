// Package profile manages the identity profile store (~/.config/gident/profiles.toml).
package profile

import (
	"fmt"
	"regexp"
	"strings"
)

type Profile struct {
	Name      string   `toml:"name"`
	Email     string   `toml:"email"`
	Provider  string   `toml:"provider"`
	Host      string   `toml:"host"`
	HostAlias string   `toml:"host_alias"`
	Tags      []string `toml:"tags,omitempty"`
	Sign      bool     `toml:"sign,omitempty"`
}

// Entry pairs a Profile with its store key, used wherever ordering/identity matters (list, resolution).
type Entry struct {
	ID string
	Profile
}

var idPattern = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9_-]*[a-z0-9])?$`)

func ValidateID(id string) error {
	if !idPattern.MatchString(id) {
		return fmt.Errorf("invalid profile id %q: use lowercase letters, digits, - or _", id)
	}
	return nil
}

func (p Profile) Validate() error {
	if strings.TrimSpace(p.Name) == "" {
		return fmt.Errorf("name is required")
	}
	if !strings.Contains(p.Email, "@") {
		return fmt.Errorf("invalid email %q", p.Email)
	}
	if strings.TrimSpace(p.Host) == "" {
		return fmt.Errorf("host is required")
	}
	if strings.TrimSpace(p.HostAlias) == "" {
		return fmt.Errorf("host_alias is required")
	}
	return nil
}
