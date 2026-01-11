package cmd

import (
	"fmt"
	"os"

	"github.com/limouren/korok/internal/git"
	"github.com/limouren/korok/internal/store"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init [remote-url]",
	Short: "Initialize the korok store",
	Long: `Creates ~/.korok as a git repository for storing agent files.

If a remote URL is provided, clones the existing repository instead of
creating a new one. This is useful for setting up korok on a new machine.`,
	Args: cobra.MaximumNArgs(1),
	RunE: runInit,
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

	// Clone from remote URL if provided
	if len(args) == 1 {
		remoteURL := args[0]

		// Check if store path already exists
		if s.Exists() {
			return fmt.Errorf("directory already exists at %s; remove it first to clone", s.Path)
		}

		fmt.Println("Cloning store from", remoteURL)
		if err := git.Clone(remoteURL, s.Path); err != nil {
			return fmt.Errorf("failed to clone repository: %w", err)
		}

		fmt.Println("Cloned korok store to", s.Path)
		fmt.Println("\n🌳: \"Ah, you've returned from your travels. Your memories are intact.\"")
		return nil
	}

	// Create store directory
	if err := os.MkdirAll(s.Path, 0755); err != nil {
		return fmt.Errorf("failed to create store directory: %w", err)
	}

	// Initialize git repo
	if err := git.Init(s.Path); err != nil {
		return fmt.Errorf("failed to initialize git repository: %w", err)
	}

	fmt.Println("Initialized korok store at", s.Path)
	fmt.Println("\n🌳: \"Well, well...it's you. You finally decided to return.\"")
	return nil
}
