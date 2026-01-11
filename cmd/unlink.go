package cmd

import (
	"fmt"
	"path/filepath"
	"sort"

	"github.com/limouren/korok/internal/fileset"
	"github.com/limouren/korok/internal/project"
	"github.com/limouren/korok/internal/store"
	"github.com/limouren/korok/internal/ui"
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

	// Load config for patterns
	cfg, err := s.LoadConfig()
	if err != nil {
		return err
	}
	patterns := cfg.EffectivePatterns()

	// Collect both file sets
	storeFiles, err := fileset.CollectStore(storePath)
	if err != nil {
		return fmt.Errorf("failed to collect store files: %w", err)
	}

	projectFiles, err := fileset.Collect(repoRoot, patterns, defaultSkipDirs)
	if err != nil {
		return fmt.Errorf("failed to collect project files: %w", err)
	}

	// Compute states
	states := fileset.ComputeStates(storeFiles, projectFiles, repoRoot, storePath)

	// Filter to only linked files
	var linkedStates []fileset.State
	for _, state := range states {
		if state.IsLinked {
			linkedStates = append(linkedStates, state)
		}
	}

	if len(linkedStates) == 0 {
		fmt.Println("No files to unlink")
		return nil
	}

	// Sort for consistent output
	sort.Slice(linkedStates, func(i, j int) bool {
		return linkedStates[i].RelPath < linkedStates[j].RelPath
	})

	// Unlink each file
	var unlinkedFiles []string
	for _, state := range linkedStates {
		projectPath := filepath.Join(repoRoot, state.RelPath)
		storeFilePath := filepath.Join(storePath, state.RelPath)

		if err := fileset.CopyFromStore(storeFilePath, projectPath); err != nil {
			return fmt.Errorf("failed to unlink %s: %w", state.RelPath, err)
		}

		unlinkedFiles = append(unlinkedFiles, state.RelPath)
		fmt.Printf("  %s %s\n", ui.Green("✓"), state.RelPath)
	}

	// Remove entries from .git/info/exclude
	if err := project.RemoveExclude(repoRoot); err != nil {
		return fmt.Errorf("failed to update .git/info/exclude: %w", err)
	}

	fmt.Printf("\nUnlinked %d files (files remain in store)\n", len(unlinkedFiles))
	fmt.Println("\n🍃: \"Buh-bye!\"")
	return nil
}
