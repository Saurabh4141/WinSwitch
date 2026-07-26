// Package storage persists application settings to a JSON file.
package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"auto-window-switcher/internal/models"
)

const appDir = "AutoWindowSwitcher"

// Store reads and writes the settings file. It is safe for concurrent use.
type Store struct {
	mu   sync.Mutex
	path string
}

// New returns a Store backed by %APPDATA%\AutoWindowSwitcher\config.json,
// falling back to a local ./config directory if the user config dir is
// unavailable. It never fails hard — a bad location surfaces later as a
// Save error, which callers log rather than crash on.
func New() *Store {
	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		base = "config"
	} else {
		base = filepath.Join(base, appDir)
	}
	_ = os.MkdirAll(base, 0o755)
	return &Store{path: filepath.Join(base, "config.json")}
}

// Path returns the absolute path of the settings file.
func (s *Store) Path() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.path
}

// Load reads settings from disk, returning defaults when the file is missing
// or unreadable so the app always starts.
func (s *Store) Load() (models.Settings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return models.DefaultSettings(), nil
		}
		return models.DefaultSettings(), err
	}

	settings := models.DefaultSettings()
	if err := json.Unmarshal(data, &settings); err != nil {
		return models.DefaultSettings(), err
	}
	settings.Normalize()
	return settings, nil
}

// Save writes settings atomically (temp file + rename) so a crash mid-write
// can never leave a truncated config behind.
func (s *Store) Save(settings models.Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := json.MarshalIndent(settings, "", "    ")
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}

	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}
