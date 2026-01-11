package fileset

import (
	"os"
	"path/filepath"
	"strings"
)

// FileInfo holds metadata about a file
type FileInfo struct {
	IsDir         bool
	IsSymlink     bool
	SymlinkTarget string // raw target if symlink
}

// FileSet maps relative paths to file info
type FileSet map[string]FileInfo

// Union returns all relative paths in either set
func Union(a, b FileSet) []string {
	seen := make(map[string]bool)
	for k := range a {
		seen[k] = true
	}
	for k := range b {
		seen[k] = true
	}

	result := make([]string, 0, len(seen))
	for k := range seen {
		result = append(result, k)
	}
	return result
}

// Collect walks a directory and returns a FileSet of matching files
func Collect(root string, patterns []string, skipDirs []string) (FileSet, error) {
	fs := make(FileSet)

	skipSet := make(map[string]bool)
	for _, d := range skipDirs {
		skipSet[d] = true
	}

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip certain directories
		if info.IsDir() && skipSet[info.Name()] {
			return filepath.SkipDir
		}

		// Check if name matches any pattern
		name := info.Name()
		matched := false
		for _, pattern := range patterns {
			if m, _ := matchPattern(name, pattern); m {
				matched = true
				break
			}
		}

		if !matched {
			return nil
		}

		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}

		fi := FileInfo{
			IsDir: info.IsDir(),
		}

		// Check if it's a symlink (info from Walk follows symlinks, need Lstat)
		linfo, err := os.Lstat(path)
		if err == nil && linfo.Mode()&os.ModeSymlink != 0 {
			fi.IsSymlink = true
			fi.SymlinkTarget, _ = os.Readlink(path)
		}

		fs[rel] = fi

		// Skip descending into matched directories
		if info.IsDir() {
			return filepath.SkipDir
		}

		return nil
	})

	return fs, err
}

// CollectStore walks the store directory and returns all files
func CollectStore(storePath string) (FileSet, error) {
	fs := make(FileSet)

	if _, err := os.Stat(storePath); os.IsNotExist(err) {
		return fs, nil
	}

	err := filepath.Walk(storePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip .git
		if info.IsDir() && info.Name() == ".git" {
			return filepath.SkipDir
		}

		rel, err := filepath.Rel(storePath, path)
		if err != nil {
			return err
		}

		// Skip root
		if rel == "." {
			return nil
		}

		// Only collect files (not intermediate directories)
		// But do collect directories that are "leaf" tracked items (like .cursor/)
		if info.IsDir() {
			// Check if this dir has any files - if so, it's intermediate
			// For now, just skip dirs and collect files only
			return nil
		}

		fi := FileInfo{
			IsDir: info.IsDir(),
		}

		// Check if it's a symlink
		linfo, err := os.Lstat(path)
		if err == nil && linfo.Mode()&os.ModeSymlink != 0 {
			fi.IsSymlink = true
			fi.SymlinkTarget, _ = os.Readlink(path)
		}

		fs[rel] = fi
		return nil
	})

	return fs, err
}

// IsLinkedTo checks if the file at projectPath is a symlink pointing to storePath
func IsLinkedTo(projectRoot, storePath, relPath string) bool {
	projectPath := filepath.Join(projectRoot, relPath)
	storeFilePath := filepath.Join(storePath, relPath)

	linfo, err := os.Lstat(projectPath)
	if err != nil || linfo.Mode()&os.ModeSymlink == 0 {
		return false
	}

	target, err := os.Readlink(projectPath)
	if err != nil {
		return false
	}

	// Resolve relative symlinks
	if !filepath.IsAbs(target) {
		target = filepath.Join(filepath.Dir(projectPath), target)
	}

	// Clean and compare
	target, _ = filepath.Abs(target)
	storeAbs, _ := filepath.Abs(storeFilePath)

	return target == storeAbs
}

func matchPattern(name, pattern string) (bool, error) {
	if strings.Contains(pattern, "*") {
		return filepath.Match(pattern, name)
	}
	return name == pattern, nil
}
