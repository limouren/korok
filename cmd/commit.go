package cmd

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/limouren/korok/internal/git"
	"github.com/limouren/korok/internal/store"
	"github.com/spf13/cobra"
)

var commitMessage string

var commitCmd = &cobra.Command{
	Use:   "commit",
	Short: "Commit changes for current project",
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
		return fmt.Errorf("store not initialized. Run 'krk init' first")
	}

	projectName, err := detectCurrentProject()
	if err != nil {
		return fmt.Errorf("not in a git repository or no remotes configured: %w", err)
	}

	// Stage changes for this project only
	projectPath := fmt.Sprintf("projects/%s/", projectName)
	if err := git.Add(s.Path, projectPath); err != nil {
		return err
	}

	// Check if there are staged changes to commit
	hasStagedChanges, err := git.HasStagedChanges(s.Path)
	if err != nil {
		return err
	}

	if !hasStagedChanges {
		fmt.Println("Nothing to commit")
		return nil
	}

	// Generate message if not provided
	message := commitMessage
	if message == "" {
		message = generateCommitMessage(s.Path, projectName)
	}

	// Commit
	if err := git.Commit(s.Path, message); err != nil {
		return err
	}

	fmt.Println("Committed:", message)
	return nil
}

// generateCommitMessage creates a message based on staged files
func generateCommitMessage(storePath, projectName string) string {
	files, err := git.StagedFiles(storePath)
	if err != nil || len(files) == 0 {
		return fmt.Sprintf("Update %s", projectName)
	}

	// Extract just the filenames (without project path prefix)
	prefix := fmt.Sprintf("projects/%s/", projectName)
	var names []string
	for _, f := range files {
		name := strings.TrimPrefix(f, prefix)
		name = filepath.Base(name)
		names = append(names, name)
	}

	return fmt.Sprintf("Update %s: %s", projectName, strings.Join(names, ", "))
}
