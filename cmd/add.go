package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/limouren/korok/internal/project"
	"github.com/limouren/korok/internal/store"
	"github.com/limouren/korok/internal/symlink"
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add <file>",
	Short: "Track a new file",
	Long:  "Add a file to the korok store and create a symlink.",
	RunE:  runAdd,
	Args:  cobra.ExactArgs(1),
}

func runAdd(cmd *cobra.Command, args []string) error {
	s, err := store.New()
	if err != nil {
		return err
	}

	if !s.Exists() {
		return fmt.Errorf("store not initialized. Run 'korok init' first")
	}

	repoRoot, err := getCurrentRepoRoot()
	if err != nil {
		return fmt.Errorf("not in a git repository: %w", err)
	}

	projectName, err := project.DetectName(repoRoot)
	if err != nil {
		return fmt.Errorf("could not detect project name: %w", err)
	}

	// Get relative path from repo root
	filePath := args[0]
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return err
	}

	// Resolve symlinks in parent path only (not the file itself, which may be a symlink)
	parentDir, fileName := filepath.Split(absPath)
	if parentResolved, err := filepath.EvalSymlinks(parentDir); err == nil {
		absPath = filepath.Join(parentResolved, fileName)
	}

	relPath, err := filepath.Rel(repoRoot, absPath)
	if err != nil {
		return err
	}

	localPath := filepath.Join(repoRoot, relPath)
	storePath := s.ProjectPath(projectName)
	storeFilePath := filepath.Join(storePath, relPath)

	// Check if already tracked
	if symlink.IsSymlinkTo(localPath, storeFilePath) {
		fmt.Printf("%s is already tracked\n", relPath)
		return nil
	}

	// If file exists in project, move to store
	if _, err := os.Stat(localPath); err == nil {
		if err := symlink.MoveToStore(localPath, storeFilePath); err != nil {
			return fmt.Errorf("failed to move file to store: %w", err)
		}
	} else {
		// File doesn't exist - create empty file in store and symlink
		if err := os.MkdirAll(filepath.Dir(storeFilePath), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(storeFilePath, []byte{}, 0644); err != nil {
			return err
		}
		if err := symlink.Create(storeFilePath, localPath); err != nil {
			return err
		}
	}

	// Update .git/info/exclude
	existingFiles, err := project.GetExcludedFiles(repoRoot)
	if err != nil {
		return err
	}

	// Add new file if not already in list
	found := false
	for _, f := range existingFiles {
		if f == relPath {
			found = true
			break
		}
	}
	if !found {
		existingFiles = append(existingFiles, relPath)
	}

	if err := project.UpdateExclude(repoRoot, existingFiles); err != nil {
		return fmt.Errorf("failed to update .git/info/exclude: %w", err)
	}

	fmt.Printf("Added %s\n", relPath)
	return nil
}
