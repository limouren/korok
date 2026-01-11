package git

import (
	"bytes"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

// Run executes a git command in the given directory
func Run(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), strings.TrimSpace(stderr.String()))
	}

	return strings.TrimSpace(stdout.String()), nil
}

// Init initializes a git repository in the given directory
func Init(dir string) error {
	_, err := Run(dir, "init")
	return err
}

// IsRepo returns true if the directory is a git repository
func IsRepo(dir string) bool {
	_, err := Run(dir, "rev-parse", "--git-dir")
	return err == nil
}

// FindRepoRoot finds the root of the git repository containing the given path
func FindRepoRoot(path string) (string, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}

	output, err := Run(absPath, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", fmt.Errorf("not a git repository")
	}

	return output, nil
}

// GetRemoteURL returns the URL of the specified remote
func GetRemoteURL(dir, remote string) (string, error) {
	return Run(dir, "remote", "get-url", remote)
}

// ListRemotes returns all remote names
func ListRemotes(dir string) ([]string, error) {
	output, err := Run(dir, "remote")
	if err != nil {
		return nil, err
	}

	if output == "" {
		return nil, nil
	}

	return strings.Split(output, "\n"), nil
}

// ExtractRepoName extracts the repository name from a git URL
// e.g., git@github.com:org/repo.git -> repo
// e.g., https://github.com/org/repo.git -> repo
func ExtractRepoName(url string) string {
	// Remove .git suffix
	url = strings.TrimSuffix(url, ".git")

	// Handle SSH format (git@github.com:org/repo)
	if strings.Contains(url, ":") && strings.Contains(url, "@") {
		parts := strings.Split(url, ":")
		if len(parts) == 2 {
			url = parts[1]
		}
	}

	// Get the last path component
	parts := strings.Split(url, "/")
	return parts[len(parts)-1]
}

// Diff runs git diff for the specified paths
func Diff(dir string, paths ...string) (string, error) {
	args := []string{"diff"}
	if len(paths) > 0 {
		args = append(args, "--")
		args = append(args, paths...)
	}
	return Run(dir, args...)
}

// Status returns the git status output
func Status(dir string, porcelain bool) (string, error) {
	args := []string{"status"}
	if porcelain {
		args = append(args, "--porcelain")
	}
	return Run(dir, args...)
}

// Add stages files
func Add(dir string, paths ...string) error {
	args := []string{"add"}
	args = append(args, paths...)
	_, err := Run(dir, args...)
	return err
}

// Commit creates a commit with the given message
func Commit(dir, message string) error {
	_, err := Run(dir, "commit", "-m", message)
	return err
}

// Push pushes to the remote
func Push(dir string) error {
	_, err := Run(dir, "push")
	return err
}

// Pull pulls from the remote
func Pull(dir string) error {
	_, err := Run(dir, "pull")
	return err
}

// HasStagedChanges returns true if there are staged changes
func HasStagedChanges(dir string) (bool, error) {
	output, err := Run(dir, "diff", "--cached", "--quiet")
	if err != nil {
		// Exit code 1 means there are changes
		if strings.Contains(err.Error(), "exit status 1") {
			return true, nil
		}
		return false, err
	}
	return output != "", nil
}

// HasUnstagedChanges returns true if there are unstaged changes
func HasUnstagedChanges(dir string) (bool, error) {
	_, err := Run(dir, "diff", "--quiet")
	if err != nil {
		if strings.Contains(err.Error(), "exit status 1") {
			return true, nil
		}
		return false, err
	}
	return false, nil
}

// StagedFiles returns the list of staged file paths
func StagedFiles(dir string) ([]string, error) {
	output, err := Run(dir, "diff", "--cached", "--name-only")
	if err != nil {
		return nil, err
	}
	if output == "" {
		return nil, nil
	}
	return strings.Split(output, "\n"), nil
}

// IsTracked returns true if the file is tracked by git
func IsTracked(dir, path string) bool {
	output, err := Run(dir, "ls-files", path)
	if err != nil {
		return false
	}
	return output != ""
}
