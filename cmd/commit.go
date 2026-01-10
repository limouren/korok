package cmd

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/limouren/korok/internal/git"
	"github.com/limouren/korok/internal/store"
	"github.com/spf13/cobra"
)

var commitMessage string

var commitCmd = &cobra.Command{
	Use:   "commit",
	Short: "Commit changes to the store",
	RunE:  runCommit,
}

func init() {
	commitCmd.Flags().StringVarP(&commitMessage, "message", "m", "", "Commit message")
}

func runCommit(cmd *cobra.Command, args []string) error {
	s, err := store.New()
	if err != nil {
		return err
	}

	if !s.Exists() {
		return fmt.Errorf("store not initialized. Run 'korok init' first")
	}

	// Stage all changes
	if err := git.Add(s.Path, "-A"); err != nil {
		return err
	}

	// Check if there are changes to commit
	status, err := git.Status(s.Path, true)
	if err != nil {
		return err
	}

	if status == "" {
		fmt.Println("Nothing to commit")
		return nil
	}

	// Generate message if not provided
	message := commitMessage
	if message == "" {
		message = generateCommitMessage(status)
	}

	// Commit
	if err := git.Commit(s.Path, message); err != nil {
		return err
	}

	fmt.Println("Committed:", message)
	return nil
}

// generateCommitMessage creates a message based on changed projects
func generateCommitMessage(status string) string {
	projects := make(map[string]bool)

	lines := strings.Split(status, "\n")
	for _, line := range lines {
		if len(line) < 4 {
			continue
		}

		// Status format: "XY path" where X is index, Y is worktree
		path := strings.TrimSpace(line[3:])

		// Extract project name from path like "projects/foo/AGENTS.md"
		if strings.HasPrefix(path, "projects/") {
			parts := strings.Split(path, string(filepath.Separator))
			if len(parts) >= 2 {
				projects[parts[1]] = true
			}
		}
	}

	if len(projects) == 0 {
		return "Update agent files"
	}

	// Sort project names for consistent messages
	names := make([]string, 0, len(projects))
	for name := range projects {
		names = append(names, name)
	}
	sort.Strings(names)

	return "Update " + strings.Join(names, ", ")
}
