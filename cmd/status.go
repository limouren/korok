package cmd

import (
	"fmt"
	"sort"

	"github.com/limouren/korok/internal/fileset"
	"github.com/limouren/korok/internal/git"
	"github.com/limouren/korok/internal/project"
	"github.com/limouren/korok/internal/store"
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
			delete(projectFiles, relPath)
		}
	}

	// Compute states
	states := fileset.ComputeStates(storeFiles, projectFiles, repoRoot, storePath)

	// Check if project is linked (has any linked files)
	hasLinked := false
	for _, state := range states {
		if state.IsLinked {
			hasLinked = true
			break
		}
	}

	if hasLinked {
		fmt.Printf("Project: %s (linked)\n\n", projectName)
	} else if len(storeFiles) > 0 {
		fmt.Printf("Project: %s (in store, not linked)\n\n", projectName)
	} else {
		fmt.Printf("Project: %s (not linked)\n\n", projectName)
	}

	// Sort states for consistent output
	sort.Slice(states, func(i, j int) bool {
		return states[i].RelPath < states[j].RelPath
	})

	// Categorize states
	var linked, storeOnly, projectOnly, conflict []fileset.State
	for _, state := range states {
		switch {
		case state.IsLinked:
			linked = append(linked, state)
		case state.InStore && !state.InProject:
			storeOnly = append(storeOnly, state)
		case state.InProject && !state.InStore:
			projectOnly = append(projectOnly, state)
		case state.InStore && state.InProject && !state.IsLinked:
			conflict = append(conflict, state)
		}
	}

	// Display linked files
	if len(linked) > 0 {
		fmt.Println("Tracked files:")
		for _, state := range linked {
			fmt.Printf("  %s %s\n", ui.Green("✓"), state.RelPath)
		}
		fmt.Println()
	}

	// Display store-only files
	if len(storeOnly) > 0 {
		fmt.Println("In store only:")
		for _, state := range storeOnly {
			fmt.Printf("  %s %s\n", ui.Yellow("S"), state.RelPath)
		}
		fmt.Println()
	}

	// Display project-only files (discoverable but not linked)
	if len(projectOnly) > 0 {
		fmt.Println("Discoverable (not linked):")
		for _, state := range projectOnly {
			fmt.Printf("  %s %s\n", ui.Blue("+"), state.RelPath)
		}
		fmt.Println()
	}

	// Display conflicts
	if len(conflict) > 0 {
		fmt.Println("Conflicts:")
		for _, state := range conflict {
			fmt.Printf("  %s %s\n", ui.Red("!"), state.RelPath)
		}
		fmt.Println()
	}

	// Show store git status
	if len(storeFiles) > 0 {
		showStoreStatus(s)
	}

	return nil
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
