package cmd

import (
	"fmt"

	"github.com/limouren/korok/internal/store"
	"github.com/spf13/cobra"
)

var pathCmd = &cobra.Command{
	Use:   "path [project]",
	Short: "Print store path",
	Long: `Print the path to the store or a specific project's store directory.
Useful for: cd "$(korok path)"`,
	RunE: runPath,
	Args: cobra.MaximumNArgs(1),
}

func runPath(cmd *cobra.Command, args []string) error {
	s, err := store.New()
	if err != nil {
		return err
	}

	if len(args) == 0 {
		// Try to detect current project
		name, err := detectCurrentProject()
		if err == nil {
			fmt.Println(s.ProjectPath(name))
			return nil
		}
		// Fall back to store root
		fmt.Println(s.Path)
		return nil
	}

	// Print specific project path
	fmt.Println(s.ProjectPath(args[0]))
	return nil
}
