package project

import (
	"os"
	"path/filepath"
	"strings"
)

// DiscoverFiles finds files matching the given patterns in the project root
func DiscoverFiles(root string, patterns []string) ([]string, error) {
	var discovered []string

	for _, pattern := range patterns {
		matches, err := findMatches(root, pattern)
		if err != nil {
			return nil, err
		}
		discovered = append(discovered, matches...)
	}

	return discovered, nil
}

// findMatches finds files/directories matching a pattern
func findMatches(root, pattern string) ([]string, error) {
	// Handle glob patterns (e.g., ".aider*")
	if strings.Contains(pattern, "*") {
		return filepath.Glob(filepath.Join(root, pattern))
	}

	// Check if path exists
	path := filepath.Join(root, pattern)
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	return []string{path}, nil
}

// ListStoreFiles lists all files for a project in the store
func ListStoreFiles(storePath string) ([]string, error) {
	if _, err := os.Stat(storePath); os.IsNotExist(err) {
		return nil, nil
	}

	var files []string
	err := filepath.Walk(storePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip .git directory
		if info.IsDir() && info.Name() == ".git" {
			return filepath.SkipDir
		}

		// Get relative path
		rel, err := filepath.Rel(storePath, path)
		if err != nil {
			return err
		}

		// Skip the root
		if rel == "." {
			return nil
		}

		// For directories, we only add them if they're a "leaf" (part of tracked patterns)
		// For files, always add
		if !info.IsDir() {
			files = append(files, rel)
		}

		return nil
	})

	return files, err
}

// RelPath returns the path relative to root, or the original if it fails
func RelPath(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return rel
}
