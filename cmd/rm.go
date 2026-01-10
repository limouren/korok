package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/limouren/korok/internal/project"
	"github.com/limouren/korok/internal/store"
	"github.com/limouren/korok/internal/symlink"
	"github.com/spf13/cobra"
)

var rmCmd = &cobra.Command{
	Use:   "rm <file>",
	Short: "Untrack file (keeps copy in project)",
	Long:  "Remove a file from korok tracking. The file is copied back to the project.",
	RunE:  runRm,
	Args:  cobra.ExactArgs(1),
}

func runRm(cmd *cobra.Command, args []string) error {
	s, err := store.New()
	if err != nil {
		return err
	}

	if !s.Exists() {
		return fmt.Errorf("store not initialized")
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

	// Check if it's a tracked symlink
	if symlink.IsSymlinkTo(localPath, storeFilePath) {
		if err := symlink.Remove(localPath, true); err != nil {
			return fmt.Errorf("failed to copy file back: %w", err)
		}
	}

	// Update .git/info/exclude
	existingFiles, err := project.GetExcludedFiles(repoRoot)
	if err != nil {
		return err
	}

	// Remove file from list
	var newFiles []string
	for _, f := range existingFiles {
		if f != relPath {
			newFiles = append(newFiles, f)
		}
	}

	if err := project.UpdateExclude(repoRoot, newFiles); err != nil {
		return fmt.Errorf("failed to update .git/info/exclude: %w", err)
	}

	fmt.Printf("Removed %s (file remains in store)\n", relPath)
	return nil
}
