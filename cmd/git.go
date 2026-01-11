package cmd

import (
	"fmt"
	"strings"

	"github.com/limouren/korok/internal/git"
	"github.com/limouren/korok/internal/store"
	"github.com/spf13/cobra"
)

var gitCmd = &cobra.Command{
	Use:   "git",
	Short: "Git operations on the store",
}

var gitPushCmd = &cobra.Command{
	Use:   "push",
	Short: "Push store to remote",
	RunE:  runGitPush,
}

var gitPullCmd = &cobra.Command{
	Use:   "pull",
	Short: "Pull store from remote",
	RunE:  runGitPull,
}

func init() {
	gitCmd.AddCommand(gitPushCmd)
	gitCmd.AddCommand(gitPullCmd)
}

func runGitPush(cmd *cobra.Command, args []string) error {
	s, err := store.New()
	if err != nil {
		return err
	}

	if !s.Exists() {
		return fmt.Errorf("store not initialized. Run 'korok init' first")
	}

	if err := git.Push(s.Path); err != nil {
		errStr := err.Error()
		if strings.Contains(errStr, "rejected") ||
			strings.Contains(errStr, "fetch first") ||
			strings.Contains(errStr, "non-fast-forward") {
			fmt.Println("Hint: Run 'korok git pull' first to sync with remote")
			fmt.Println("\n🍃: \"I've been hearing that Korok Forest has been really weird lately...\"")
		}
		return fmt.Errorf("push failed: %w", err)
	}

	fmt.Println("Pushed to remote")
	return nil
}

func runGitPull(cmd *cobra.Command, args []string) error {
	s, err := store.New()
	if err != nil {
		return err
	}

	if !s.Exists() {
		return fmt.Errorf("store not initialized. Run 'korok init' first")
	}

	if _, err := git.Run(s.Path, "pull", "--rebase"); err != nil {
		return fmt.Errorf("pull failed: %w", err)
	}

	fmt.Println("Pulled from remote")
	return nil
}
