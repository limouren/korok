package symlink

import (
	"io"
	"os"
	"path/filepath"
)

// Create creates a symlink from linkPath pointing to targetPath
func Create(targetPath, linkPath string) error {
	// Ensure parent directory exists
	if err := os.MkdirAll(filepath.Dir(linkPath), 0755); err != nil {
		return err
	}

	// Remove existing file/symlink if present
	if err := os.RemoveAll(linkPath); err != nil {
		return err
	}

	return os.Symlink(targetPath, linkPath)
}

// IsSymlink returns true if the path is a symlink
func IsSymlink(path string) bool {
	info, err := os.Lstat(path)
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeSymlink != 0
}

// IsSymlinkTo returns true if the path is a symlink pointing to the target
func IsSymlinkTo(linkPath, targetPath string) bool {
	if !IsSymlink(linkPath) {
		return false
	}

	dest, err := os.Readlink(linkPath)
	if err != nil {
		return false
	}

	// If dest is relative, make it absolute relative to link location
	var absDest string
	if filepath.IsAbs(dest) {
		absDest = dest
	} else {
		absDest, err = filepath.Abs(filepath.Join(filepath.Dir(linkPath), dest))
		if err != nil {
			return false
		}
	}

	absTarget, err := filepath.Abs(targetPath)
	if err != nil {
		return false
	}

	return absDest == absTarget
}

// IsBroken returns true if the path is a broken symlink
func IsBroken(path string) bool {
	if !IsSymlink(path) {
		return false
	}

	// Try to stat the target (follows symlink)
	_, err := os.Stat(path)
	return os.IsNotExist(err)
}

// Remove removes a symlink and optionally copies the content back
func Remove(linkPath string, copyBack bool) error {
	if !IsSymlink(linkPath) {
		return nil
	}

	if copyBack {
		// Read the target path
		target, err := os.Readlink(linkPath)
		if err != nil {
			return err
		}

		// Make target path absolute relative to link location
		if !filepath.IsAbs(target) {
			target = filepath.Join(filepath.Dir(linkPath), target)
		}

		// Remove symlink first
		if err := os.Remove(linkPath); err != nil {
			return err
		}

		// Copy content from target to link location
		return copyPath(target, linkPath)
	}

	return os.Remove(linkPath)
}

// MoveToStore moves a file/directory from project to store and creates symlink
func MoveToStore(projectPath, storePath string) error {
	// Ensure store parent directory exists
	if err := os.MkdirAll(filepath.Dir(storePath), 0755); err != nil {
		return err
	}

	// Copy to store
	if err := copyPath(projectPath, storePath); err != nil {
		return err
	}

	// Remove original
	if err := os.RemoveAll(projectPath); err != nil {
		return err
	}

	// Create symlink
	return Create(storePath, projectPath)
}

func copyPath(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}

	if info.IsDir() {
		return copyDir(src, dst)
	}

	return copyFile(src, dst)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}

func copyDir(src, dst string) error {
	if err := os.MkdirAll(dst, 0755); err != nil {
		return err
	}

	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())

		if entry.IsDir() {
			if err := copyDir(srcPath, dstPath); err != nil {
				return err
			}
		} else {
			if err := copyFile(srcPath, dstPath); err != nil {
				return err
			}
		}
	}

	return nil
}
