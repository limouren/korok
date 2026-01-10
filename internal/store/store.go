package store

import (
	"os"
	"path/filepath"
)

const (
	StoreDirName   = ".korok"
	ProjectsDir    = "projects"
	ConfigFileName = "config.toml"
)

// DefaultPath returns the default store path (~/.korok)
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, StoreDirName), nil
}

// Store represents the korok store at ~/.korok
type Store struct {
	Path string
}

// New creates a Store instance with the default path
func New() (*Store, error) {
	path, err := DefaultPath()
	if err != nil {
		return nil, err
	}
	return &Store{Path: path}, nil
}

// Exists returns true if the store directory exists
func (s *Store) Exists() bool {
	info, err := os.Stat(s.Path)
	return err == nil && info.IsDir()
}

// ProjectsPath returns the path to the projects directory
func (s *Store) ProjectsPath() string {
	return filepath.Join(s.Path, ProjectsDir)
}

// ProjectPath returns the path for a specific project in the store
func (s *Store) ProjectPath(name string) string {
	return filepath.Join(s.ProjectsPath(), name)
}

// ConfigPath returns the path to the config file
func (s *Store) ConfigPath() string {
	return filepath.Join(s.Path, ConfigFileName)
}

// ListProjects returns all project names in the store
func (s *Store) ListProjects() ([]string, error) {
	entries, err := os.ReadDir(s.ProjectsPath())
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var projects []string
	for _, e := range entries {
		if e.IsDir() {
			projects = append(projects, e.Name())
		}
	}
	return projects, nil
}
