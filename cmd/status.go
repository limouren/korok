package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/limouren/korok/internal/git"
	"github.com/limouren/korok/internal/project"
	"github.com/limouren/korok/internal/store"
	"github.com/limouren/korok/internal/symlink"
	"github.com/limouren/korok/internal/ui"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show tracked files status",
	RunE:  runStatus,
}

func runStatus(cmd *cobra.Command, args []string) error {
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

	projectName, err := project.DetectName(repoRoot)
	if err != nil {
		return fmt.Errorf("could not detect project name: %w", err)
	}

	storePath := s.ProjectPath(projectName)

	// Check if project is linked
	_, err = os.Stat(storePath)
	linked := err == nil

	if linked {
		fmt.Printf("Project: %s (linked)\n\n", projectName)
	} else {
		fmt.Printf("Project: %s (not linked)\n\n", projectName)
	}

	// Get tracked files from exclude
	trackedFiles, err := project.GetExcludedFiles(repoRoot)
	if err != nil {
		return err
	}

	if len(trackedFiles) > 0 {
		fmt.Println("Tracked files:")
		for _, f := range trackedFiles {
			localPath := filepath.Join(repoRoot, f)
			storeFilePath := filepath.Join(storePath, f)

			status := getFileStatus(localPath, storeFilePath)
			fmt.Printf("  %s %s\n", status, f)
		}
		fmt.Println()
	}

	// Find untracked discoverable files
	cfg, err := s.LoadConfig()
	if err != nil {
		return err
	}

	patterns := cfg.EffectivePatterns()
	discovered, err := project.DiscoverFiles(repoRoot, patterns)
	if err != nil {
		return err
	}

	// Filter out already tracked files
	trackedSet := make(map[string]bool)
	for _, f := range trackedFiles {
		trackedSet[f] = true
	}

	var untracked []string
	for _, d := range discovered {
		rel := project.RelPath(repoRoot, d)
		// Skip if it's a symlink to our store (already tracked)
		if symlink.IsSymlinkTo(d, filepath.Join(storePath, rel)) {
			continue
		}
		// Skip files tracked by project git
		if git.IsTracked(repoRoot, rel) {
			continue
		}
		if !trackedSet[rel] {
			untracked = append(untracked, rel)
		}
	}

	if len(untracked) > 0 {
		fmt.Println("Untracked (discoverable):")
		for _, f := range untracked {
			fmt.Printf("  %s %s\n", ui.Blue("+"), f)
		}
		fmt.Println()
	}

	// Show store git status
	if linked {
		showStoreStatus(s)
	}

	return nil
}

func getFileStatus(localPath, storePath string) string {
	if symlink.IsBroken(localPath) {
		return ui.Red("!")
	}

	if symlink.IsSymlinkTo(localPath, storePath) {
		return ui.Green("✓")
	}

	// Check if local exists but isn't a symlink
	if _, err := os.Lstat(localPath); err == nil {
		if !symlink.IsSymlink(localPath) {
			return ui.Yellow("~") // Modified or not a symlink
		}
	}

	return "?"
}

func showStoreStatus(s *store.Store) {
	// Check for uncommitted changes
	status, err := git.Status(s.Path, true)
	if err != nil {
		return
	}

	hasChanges := status != ""

	// Check for unpushed commits
	unpushed, _ := git.Run(s.Path, "rev-list", "@{u}..HEAD", "--count")

	if hasChanges || (unpushed != "" && unpushed != "0") {
		fmt.Print("Store:")
		if unpushed != "" && unpushed != "0" {
			fmt.Printf(" %s commits ahead", unpushed)
		}
		if hasChanges {
			if unpushed != "" && unpushed != "0" {
				fmt.Print(",")
			}
			fmt.Print(" uncommitted changes")
		}
		fmt.Println()
	}
}
