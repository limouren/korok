package cmd

import (
	"fmt"

	"github.com/limouren/korok/internal/git"
	"github.com/limouren/korok/internal/store"
	"github.com/spf13/cobra"
)

var diffCmd = &cobra.Command{
	Use:   "diff",
	Short: "Show uncommitted changes for current project",
	RunE:  runDiff,
}

func runDiff(cmd *cobra.Command, args []string) error {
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

	// Get diff for this project's directory (tracked files)
	projectPath := fmt.Sprintf("%s/", projectName)
	output, err := git.Diff(s.Path, projectPath)
	if err != nil {
		return err
	}

	if output != "" {
		fmt.Println(output)
	}

	// Also show untracked (new) files
	untracked, err := git.UntrackedFiles(s.Path, projectPath)
	if err != nil {
		return err
	}

	for _, file := range untracked {
		diff, err := git.DiffNewFile(s.Path, file)
		if err != nil {
			return err
		}
		if diff != "" {
			fmt.Print(diff)
		}
	}

	return nil
}
