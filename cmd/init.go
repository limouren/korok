package cmd

import (
	"fmt"
	"os"

	"github.com/limouren/korok/internal/git"
	"github.com/limouren/korok/internal/store"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize the korok store",
	Long:  "Creates ~/.korok as a git repository for storing agent files.",
	RunE:  runInit,
}

func runInit(cmd *cobra.Command, args []string) error {
	s, err := store.New()
	if err != nil {
		return err
	}

	// Check if already initialized
	if s.Exists() && git.IsRepo(s.Path) {
		fmt.Println("Store already initialized at", s.Path)
		return nil
	}

	// Create store directory
	if err := os.MkdirAll(s.Path, 0755); err != nil {
		return fmt.Errorf("failed to create store directory: %w", err)
	}

	// Create projects directory
	if err := os.MkdirAll(s.ProjectsPath(), 0755); err != nil {
		return fmt.Errorf("failed to create projects directory: %w", err)
	}

	// Initialize git repo
	if err := git.Init(s.Path); err != nil {
		return fmt.Errorf("failed to initialize git repository: %w", err)
	}

	fmt.Println("Initialized korok store at", s.Path)
	fmt.Println("\n🌳: \"Well, well...it's you. You finally decided to return.\"")
	return nil
}
