package cmd

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/limouren/korok/internal/git"
	"github.com/limouren/korok/internal/project"
	"github.com/limouren/korok/internal/store"
	"github.com/limouren/korok/internal/symlink"
	"github.com/limouren/korok/internal/ui"
	"github.com/manifoldco/promptui"
	"github.com/spf13/cobra"
)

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

	// Discover files in project
	discoveredFiles, err := project.DiscoverFiles(repoRoot, patterns)
	if err != nil {
		return err
	}

	// Filter out files tracked by project git
	var localFiles []string
	for _, f := range discoveredFiles {
		rel := project.RelPath(repoRoot, f)
		if git.IsTracked(repoRoot, rel) {
			fmt.Printf("  %s %s (tracked by git, skipping)\n", ui.Yellow("⊘"), rel)
			continue
		}
		localFiles = append(localFiles, f)
	}

	// Get files already in store
	storeFiles, err := project.ListStoreFiles(storePath)
	if err != nil {
		return err
	}

	// Build union of files to process
	fileSet := make(map[string]bool)
	for _, f := range localFiles {
		rel := project.RelPath(repoRoot, f)
		fileSet[rel] = true
	}
	for _, f := range storeFiles {
		fileSet[f] = true
	}

	if len(fileSet) == 0 {
		fmt.Println("No agent files found to link")
		return nil
	}

	// Process each file
	var linkedFiles []string
	for relPath := range fileSet {
		localPath := filepath.Join(repoRoot, relPath)
		storeFilePath := filepath.Join(storePath, relPath)

		err := processFile(localPath, storeFilePath)
		if err != nil {
			return fmt.Errorf("failed to process %s: %w", relPath, err)
		}

		linkedFiles = append(linkedFiles, relPath)
		fmt.Printf("  %s %s\n", ui.Green("✓"), relPath)
	}

	// Update .git/info/exclude
	if err := project.UpdateExclude(repoRoot, linkedFiles); err != nil {
		return fmt.Errorf("failed to update .git/info/exclude: %w", err)
	}

	fmt.Printf("\nLinked %d files for project '%s'\n", len(linkedFiles), projectName)
	if len(linkedFiles) > 0 {
		fmt.Println("\n🍃: \"Yahaha! You found me!\"")
	}
	return nil
}

func processFile(localPath, storePath string) error {
	localExists := fileExists(localPath)
	storeExists := fileExists(storePath)
	localIsSymlink := symlink.IsSymlink(localPath)

	// Already linked correctly
	if localIsSymlink && symlink.IsSymlinkTo(localPath, storePath) {
		return nil
	}

	// Only in store - create symlink
	if storeExists && !localExists {
		return symlink.Create(storePath, localPath)
	}

	// Only in project - move to store
	if localExists && !storeExists && !localIsSymlink {
		return symlink.MoveToStore(localPath, storePath)
	}

	// Both exist - check for conflict
	if localExists && storeExists && !localIsSymlink {
		same, err := filesEqual(localPath, storePath)
		if err != nil {
			return err
		}

		if same {
			// Same content - just create symlink
			if err := os.RemoveAll(localPath); err != nil {
				return err
			}
			return symlink.Create(storePath, localPath)
		}

		// Conflict - prompt user
		return handleConflict(localPath, storePath)
	}

	// Local is a symlink pointing elsewhere - replace it
	if localIsSymlink {
		if err := os.Remove(localPath); err != nil {
			return err
		}
		if storeExists {
			return symlink.Create(storePath, localPath)
		}
	}

	return nil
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
			return symlink.Create(storePath, localPath)

		case 1: // Keep local
			if err := os.RemoveAll(storePath); err != nil {
				return err
			}
			return symlink.MoveToStore(localPath, storePath)

		case 2: // Show diff
			showDiff(localPath, storePath)
			continue
		}
	}
}

func showDiff(localPath, storePath string) {
	// Use git diff for nice formatting
	output, err := git.Run(".", "diff", "--no-index", storePath, localPath)
	if err != nil {
		// git diff returns exit code 1 when files differ, which is expected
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

	// Create map for dir2 entries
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
