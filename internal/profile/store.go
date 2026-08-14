package profile

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/pelletier/go-toml/v2"

	"github.com/MrBentastic/gident/internal/config"
)

const storeVersion = 1

type fileFormat struct {
	Version  int                `toml:"version"`
	Default  string             `toml:"default,omitempty"`
	Profiles map[string]Profile `toml:"profiles"`
}

type Store struct {
	path string
}

func Open() (*Store, error) {
	path, err := config.ProfilesPath()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	return &Store{path: path}, nil
}

func (s *Store) loadFile() (fileFormat, error) {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return fileFormat{Version: storeVersion, Profiles: map[string]Profile{}}, nil
	}
	if err != nil {
		return fileFormat{}, err
	}

	var f fileFormat
	if err := toml.Unmarshal(data, &f); err != nil {
		return fileFormat{}, fmt.Errorf("parsing %s: %w", s.path, err)
	}
	if f.Profiles == nil {
		f.Profiles = map[string]Profile{}
	}
	return f, nil
}

func (s *Store) saveFile(f fileFormat) error {
	f.Version = storeVersion
	data, err := toml.Marshal(f)
	if err != nil {
		return err
	}

	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func (s *Store) Load() (map[string]Profile, error) {
	f, err := s.loadFile()
	if err != nil {
		return nil, err
	}
	return f.Profiles, nil
}

func (s *Store) List() ([]Entry, error) {
	profiles, err := s.Load()
	if err != nil {
		return nil, err
	}

	entries := make([]Entry, 0, len(profiles))
	for id, p := range profiles {
		entries = append(entries, Entry{ID: id, Profile: p})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].ID < entries[j].ID })
	return entries, nil
}

func (s *Store) Get(id string) (Profile, error) {
	profiles, err := s.Load()
	if err != nil {
		return Profile{}, err
	}
	p, ok := profiles[id]
	if !ok {
		return Profile{}, fmt.Errorf("profile %q not found", id)
	}
	return p, nil
}

func (s *Store) Exists(id string) (bool, error) {
	profiles, err := s.Load()
	if err != nil {
		return false, err
	}
	_, ok := profiles[id]
	return ok, nil
}

func (s *Store) Create(id string, p Profile) error {
	if err := ValidateID(id); err != nil {
		return err
	}
	if err := p.Validate(); err != nil {
		return err
	}

	f, err := s.loadFile()
	if err != nil {
		return err
	}
	if _, exists := f.Profiles[id]; exists {
		return fmt.Errorf("profile %q already exists", id)
	}

	f.Profiles[id] = p
	return s.saveFile(f)
}

func (s *Store) Update(id string, p Profile) error {
	if err := p.Validate(); err != nil {
		return err
	}

	f, err := s.loadFile()
	if err != nil {
		return err
	}
	if _, exists := f.Profiles[id]; !exists {
		return fmt.Errorf("profile %q not found", id)
	}

	f.Profiles[id] = p
	return s.saveFile(f)
}

func (s *Store) Delete(id string) error {
	f, err := s.loadFile()
	if err != nil {
		return err
	}
	if _, exists := f.Profiles[id]; !exists {
		return fmt.Errorf("profile %q not found", id)
	}

	delete(f.Profiles, id)
	if f.Default == id {
		f.Default = ""
	}
	return s.saveFile(f)
}

// GetDefault returns (id, present, error) for the global default profile.
func (s *Store) GetDefault() (string, bool, error) {
	f, err := s.loadFile()
	if err != nil {
		return "", false, err
	}
	return f.Default, f.Default != "", nil
}

func (s *Store) SetDefault(id string) error {
	f, err := s.loadFile()
	if err != nil {
		return err
	}
	if _, exists := f.Profiles[id]; !exists {
		return fmt.Errorf("profile %q not found", id)
	}
	f.Default = id
	return s.saveFile(f)
}
