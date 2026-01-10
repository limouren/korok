package cmd

import (
	"os"
	"path/filepath"

	"github.com/limouren/korok/internal/git"
	"github.com/limouren/korok/internal/project"
)

// detectCurrentProject detects the project name from the current directory
func detectCurrentProject() (string, error) {
	repoRoot, err := getCurrentRepoRoot()
	if err != nil {
		return "", err
	}

	return project.DetectName(repoRoot)
}

// getCurrentRepoRoot returns the git repo root for the current directory
// with symlinks resolved (handles macOS /tmp -> /private/tmp)
func getCurrentRepoRoot() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	repoRoot, err := git.FindRepoRoot(cwd)
	if err != nil {
		return "", err
	}

	// Resolve symlinks for consistent paths
	return filepath.EvalSymlinks(repoRoot)
}
