package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/limouren/korok/internal/project"
	"github.com/limouren/korok/internal/store"
	"github.com/limouren/korok/internal/symlink"
	"github.com/spf13/cobra"
)

var unlinkCmd = &cobra.Command{
	Use:   "unlink",
	Short: "Remove symlinks, copy files back",
	Long:  "Unlink the current project from the store. Copies files back to the project.",
	RunE:  runUnlink,
}

func runUnlink(cmd *cobra.Command, args []string) error {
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

	storePath := s.ProjectPath(projectName)

	// Get tracked files from exclude
	trackedFiles, err := project.GetExcludedFiles(repoRoot)
	if err != nil {
		return err
	}

	if len(trackedFiles) == 0 {
		fmt.Println("No files to unlink")
		return nil
	}

	// Copy each file back
	for _, relPath := range trackedFiles {
		localPath := filepath.Join(repoRoot, relPath)
		storeFilePath := filepath.Join(storePath, relPath)

		if symlink.IsSymlinkTo(localPath, storeFilePath) {
			if err := symlink.Remove(localPath, true); err != nil {
				return fmt.Errorf("failed to unlink %s: %w", relPath, err)
			}
			fmt.Printf("  ✓ %s\n", relPath)
		}
	}

	// Remove entries from .git/info/exclude
	if err := project.RemoveExclude(repoRoot); err != nil {
		return fmt.Errorf("failed to update .git/info/exclude: %w", err)
	}

	fmt.Printf("\nUnlinked %d files (files remain in store)\n", len(trackedFiles))
	fmt.Println("\n🍃: \"Buh-bye!\"")
	return nil
}
