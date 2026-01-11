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

// Clone clones a repository to the given directory
func Clone(url, dir string) error {
	cmd := exec.Command("git", "clone", url, dir)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("git clone: %s", strings.TrimSpace(stderr.String()))
	}
	return nil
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

// UntrackedFiles returns untracked files under the given path prefix
// Uses -uall to show individual files even in untracked directories
func UntrackedFiles(dir, pathPrefix string) ([]string, error) {
	output, err := Run(dir, "status", "--porcelain", "-uall", "--", pathPrefix)
	if err != nil {
		return nil, err
	}
	if output == "" {
		return nil, nil
	}

	var untracked []string
	for _, line := range strings.Split(output, "\n") {
		if len(line) >= 3 && line[0] == '?' && line[1] == '?' {
			// Untracked file: "?? path/to/file"
			path := strings.TrimSpace(line[3:])
			untracked = append(untracked, path)
		}
	}
	return untracked, nil
}

// DiffNewFile generates a diff for an untracked file (shows as new file)
func DiffNewFile(dir, path string) (string, error) {
	// Use git diff --no-index to show new file content as a diff
	cmd := exec.Command("git", "diff", "--no-index", "--", "/dev/null", path)
	cmd.Dir = dir

	var stdout bytes.Buffer
	cmd.Stdout = &stdout

	// git diff --no-index exits with 1 when files differ, which is expected
	cmd.Run()

	return stdout.String(), nil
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
	cmd := exec.Command("git", "diff", "--cached", "--quiet")
	cmd.Dir = dir
	err := cmd.Run()
	if err != nil {
		// Exit code 1 means there are changes (not an error)
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			return true, nil
		}
		return false, fmt.Errorf("git diff --cached --quiet: %w", err)
	}
	return false, nil
}

// HasUnstagedChanges returns true if there are unstaged changes
func HasUnstagedChanges(dir string) (bool, error) {
	cmd := exec.Command("git", "diff", "--quiet")
	cmd.Dir = dir
	err := cmd.Run()
	if err != nil {
		// Exit code 1 means there are changes (not an error)
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			return true, nil
		}
		return false, fmt.Errorf("git diff --quiet: %w", err)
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
