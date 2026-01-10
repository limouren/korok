package cmd

import (
	"fmt"

	"github.com/limouren/korok/internal/git"
	"github.com/limouren/korok/internal/store"
	"github.com/spf13/cobra"
)

var pullCmd = &cobra.Command{
	Use:   "pull",
	Short: "Pull store from remote",
	RunE:  runPull,
}

func runPull(cmd *cobra.Command, args []string) error {
	s, err := store.New()
	if err != nil {
		return err
	}

	if !s.Exists() {
		return fmt.Errorf("store not initialized. Run 'korok init' first")
	}

	if err := git.Pull(s.Path); err != nil {
		return fmt.Errorf("pull failed: %w", err)
	}

	fmt.Println("Pulled from remote")
	return nil
}
