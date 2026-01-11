package cmd

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/limouren/korok/internal/fileset"
	"github.com/limouren/korok/internal/git"
	"github.com/limouren/korok/internal/project"
	"github.com/limouren/korok/internal/store"
	"github.com/limouren/korok/internal/ui"
	"github.com/manifoldco/promptui"
	"github.com/spf13/cobra"
)

var defaultSkipDirs = []string{
	".git", "node_modules", "vendor", ".dart_tool", "build", ".build",
}

var linkCmd = &cobra.Command{
	Use:   "link [name]",
	Short: "Link project to store",
	Long:  "Link the current project to the korok store. Optionally provide a custom name.",
	RunE:  runLink,
	Args:  cobra.MaximumNArgs(1),
}

func runLink(cmd *cobra.Command, args []string) error {
	s, err := store.New()
	if err != nil {
		return err
	}

	if !s.Exists() {
		return fmt.Errorf("store not initialized. Run 'krk init' first")
	}

	repoRoot, err := getCurrentRepoRoot()
	if err != nil {
		return fmt.Errorf("not in a git repository: %w", err)
	}

	// Determine project name
	var projectName string
	if len(args) > 0 {
		projectName = args[0]
	} else {
		projectName, err = project.DetectName(repoRoot)
		if err != nil {
			return fmt.Errorf("could not detect project name (use 'krk link <name>' to specify): %w", err)
		}
	}

	// Validate project name
	if strings.HasPrefix(projectName, ".") {
		return fmt.Errorf("project name cannot start with a dot: %s", projectName)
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

	// Filter out files tracked by git
	for relPath := range projectFiles {
		if git.IsTracked(repoRoot, relPath) {
			fmt.Printf("  %s %s (tracked by git, skipping)\n", ui.Yellow("⊘"), relPath)
			delete(projectFiles, relPath)
		}
	}

	// Compute states
	states := fileset.ComputeStates(storeFiles, projectFiles, repoRoot, storePath)

	if len(states) == 0 {
		fmt.Println("No agent files found to link")
		return nil
	}

	// Sort for consistent output
	sort.Slice(states, func(i, j int) bool {
		return states[i].RelPath < states[j].RelPath
	})

	// Process each file
	var allFiles []string
	var newlyLinked int
	for _, state := range states {
		projectPath := filepath.Join(repoRoot, state.RelPath)
		storeFilePath := filepath.Join(storePath, state.RelPath)

		changed, err := processState(state, projectPath, storeFilePath)
		if err != nil {
			return fmt.Errorf("failed to process %s: %w", state.RelPath, err)
		}

		allFiles = append(allFiles, state.RelPath)
		if changed {
			newlyLinked++
			fmt.Printf("  %s %s\n", ui.Green("✓"), state.RelPath)
		}
	}

	// Update .git/info/exclude
	if err := project.UpdateExclude(repoRoot, allFiles); err != nil {
		return fmt.Errorf("failed to update .git/info/exclude: %w", err)
	}

	if newlyLinked == 0 {
		fmt.Printf("Already linked: %d files for project '%s'\n", len(allFiles), projectName)
	} else if newlyLinked == len(allFiles) {
		fmt.Printf("\nLinked %d files for project '%s'\n", newlyLinked, projectName)
		fmt.Println("\n🍃: \"Yahaha! You found me!\"")
	} else {
		fmt.Printf("\nLinked %d new files (%d total) for project '%s'\n", newlyLinked, len(allFiles), projectName)
		fmt.Println("\n🍃: \"Yahaha! You found me!\"")
	}
	return nil
}

func processState(state fileset.State, projectPath, storePath string) (changed bool, err error) {
	// Already linked - nothing to do
	if state.IsLinked {
		return false, nil
	}

	// Only in store - create symlink in project
	if state.InStore && !state.InProject {
		return true, fileset.CreateSymlink(storePath, projectPath)
	}

	// Only in project - move to store, create symlink
	if state.InProject && !state.InStore {
		return true, fileset.MoveToStore(projectPath, storePath)
	}

	// Both exist but not linked - conflict
	if state.InStore && state.InProject && !state.IsLinked {
		same, err := filesEqual(projectPath, storePath)
		if err != nil {
			return false, err
		}

		if same {
			// Same content - just create symlink
			if err := os.RemoveAll(projectPath); err != nil {
				return false, err
			}
			return true, fileset.CreateSymlink(storePath, projectPath)
		}

		// Conflict - prompt user
		return true, handleConflict(projectPath, storePath)
	}

	return false, nil
}

func handleConflict(localPath, storePath string) error {
	relPath := filepath.Base(localPath)

	prompt := promptui.Select{
		Label: fmt.Sprintf("Conflict in %s", relPath),
		Items: []string{
			"Keep store version (discard local)",
			"Keep local version (overwrite store)",
			"Show diff",
		},
	}

	for {
		idx, _, err := prompt.Run()
		if err != nil {
			return err
		}

		switch idx {
		case 0: // Keep store
			if err := os.RemoveAll(localPath); err != nil {
				return err
			}
			return fileset.CreateSymlink(storePath, localPath)

		case 1: // Keep local
			if err := os.RemoveAll(storePath); err != nil {
				return err
			}
			return fileset.MoveToStore(localPath, storePath)

		case 2: // Show diff
			showDiff(localPath, storePath)
			continue
		}
	}
}

func showDiff(localPath, storePath string) {
	output, err := git.Run(".", "diff", "--no-index", storePath, localPath)
	if err != nil {
		fmt.Println(output)
		return
	}
	fmt.Println(output)
}

func fileExists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func filesEqual(path1, path2 string) (bool, error) {
	info1, err := os.Stat(path1)
	if err != nil {
		return false, err
	}
	info2, err := os.Stat(path2)
	if err != nil {
		return false, err
	}

	// Check if both are symlinks with same target
	linfo1, _ := os.Lstat(path1)
	linfo2, _ := os.Lstat(path2)
	if linfo1.Mode()&os.ModeSymlink != 0 && linfo2.Mode()&os.ModeSymlink != 0 {
		target1, _ := os.Readlink(path1)
		target2, _ := os.Readlink(path2)
		return target1 == target2, nil
	}

	// If both are directories, compare recursively
	if info1.IsDir() && info2.IsDir() {
		return dirsEqual(path1, path2)
	}

	// If one is dir and other is file, not equal
	if info1.IsDir() != info2.IsDir() {
		return false, nil
	}

	// Compare file contents
	content1, err := os.ReadFile(path1)
	if err != nil {
		return false, err
	}
	content2, err := os.ReadFile(path2)
	if err != nil {
		return false, err
	}

	return bytes.Equal(content1, content2), nil
}

func dirsEqual(dir1, dir2 string) (bool, error) {
	entries1, err := os.ReadDir(dir1)
	if err != nil {
		return false, err
	}
	entries2, err := os.ReadDir(dir2)
	if err != nil {
		return false, err
	}

	if len(entries1) != len(entries2) {
		return false, nil
	}

	entryMap := make(map[string]os.DirEntry)
	for _, e := range entries2 {
		entryMap[e.Name()] = e
	}

	for _, e1 := range entries1 {
		e2, ok := entryMap[e1.Name()]
		if !ok {
			return false, nil
		}

		if e1.IsDir() != e2.IsDir() {
			return false, nil
		}

		path1 := filepath.Join(dir1, e1.Name())
		path2 := filepath.Join(dir2, e2.Name())

		equal, err := filesEqual(path1, path2)
		if err != nil {
			return false, err
		}
		if !equal {
			return false, nil
		}
	}

	return true, nil
}
