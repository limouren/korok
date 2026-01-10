package project

import (
	"fmt"

	"github.com/limouren/korok/internal/git"
)

// DetectName detects the project name from git remotes
// Prefers: upstream -> origin -> first available
func DetectName(repoRoot string) (string, error) {
	remotes, err := git.ListRemotes(repoRoot)
	if err != nil {
		return "", err
	}

	if len(remotes) == 0 {
		return "", fmt.Errorf("no git remotes configured")
	}

	// Priority order
	priority := []string{"upstream", "origin"}

	var selectedRemote string
	for _, name := range priority {
		for _, r := range remotes {
			if r == name {
				selectedRemote = name
				break
			}
		}
		if selectedRemote != "" {
			break
		}
	}

	// Fall back to first remote
	if selectedRemote == "" {
		selectedRemote = remotes[0]
	}

	url, err := git.GetRemoteURL(repoRoot, selectedRemote)
	if err != nil {
		return "", err
	}

	return git.ExtractRepoName(url), nil
}
