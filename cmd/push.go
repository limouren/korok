package cmd

import (
	"fmt"

	"github.com/limouren/korok/internal/git"
	"github.com/limouren/korok/internal/store"
	"github.com/spf13/cobra"
)

var pushCmd = &cobra.Command{
	Use:   "push",
	Short: "Push store to remote",
	RunE:  runPush,
}

func runPush(cmd *cobra.Command, args []string) error {
	s, err := store.New()
	if err != nil {
		return err
	}

	if !s.Exists() {
		return fmt.Errorf("store not initialized. Run 'korok init' first")
	}

	if err := git.Push(s.Path); err != nil {
		return fmt.Errorf("push failed: %w", err)
	}

	fmt.Println("Pushed to remote")
	return nil
}
