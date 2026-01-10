package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/limouren/korok/internal/store"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all managed projects",
	RunE:  runList,
}

func runList(cmd *cobra.Command, args []string) error {
	s, err := store.New()
	if err != nil {
		return err
	}

	if !s.Exists() {
		return fmt.Errorf("store not initialized. Run 'korok init' first")
	}

	projects, err := s.ListProjects()
	if err != nil {
		return err
	}

	if len(projects) == 0 {
		fmt.Println("No projects managed yet")
		return nil
	}

	for _, p := range projects {
		count, err := countFiles(s.ProjectPath(p))
		if err != nil {
			return err
		}

		fileWord := "files"
		if count == 1 {
			fileWord = "file"
		}
		fmt.Printf("%-20s %d %s\n", p, count, fileWord)
	}

	return nil
}

func countFiles(path string) (int, error) {
	count := 0
	err := filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			count++
		}
		return nil
	})
	return count, err
}
