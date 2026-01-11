package fileset

import (
	"os"
	"path/filepath"
)

// State represents the state of a file across store and project
type State struct {
	RelPath  string
	InStore  bool
	InProject bool
	IsLinked bool
	StoreInfo   *FileInfo
	ProjectInfo *FileInfo
}

// ComputeStates computes the state for each file in the union of store and project
func ComputeStates(storeFiles, projectFiles FileSet, projectRoot, storePath string) []State {
	allPaths := Union(storeFiles, projectFiles)
	
	states := make([]State, 0, len(allPaths))
	for _, relPath := range allPaths {
		storeInfo, inStore := storeFiles[relPath]
		projectInfo, inProject := projectFiles[relPath]
		
		isLinked := inProject && IsLinkedTo(projectRoot, storePath, relPath)
		
		state := State{
			RelPath:   relPath,
			InStore:   inStore,
			InProject: inProject,
			IsLinked:  isLinked,
		}
		if inStore {
			state.StoreInfo = &storeInfo
		}
		if inProject {
			state.ProjectInfo = &projectInfo
		}
		
		states = append(states, state)
	}
	
	return states
}

// MoveToStore moves a file/symlink from project to store and creates a symlink back
func MoveToStore(projectPath, storePath string) error {
	// Ensure store parent directory exists
	if err := os.MkdirAll(filepath.Dir(storePath), 0755); err != nil {
		return err
	}

	// Check if it's a symlink
	linfo, err := os.Lstat(projectPath)
	if err != nil {
		return err
	}

	if linfo.Mode()&os.ModeSymlink != 0 {
		// It's a symlink - preserve it in the store
		target, err := os.Readlink(projectPath)
		if err != nil {
			return err
		}
		if err := os.Symlink(target, storePath); err != nil {
			return err
		}
	} else {
		// Regular file or directory - copy to store
		if err := copyPath(projectPath, storePath); err != nil {
			return err
		}
	}

	// Remove original
	if err := os.RemoveAll(projectPath); err != nil {
		return err
	}

	// Create symlink from project to store
	return CreateSymlink(storePath, projectPath)
}

// CreateSymlink creates a symlink from linkPath pointing to targetPath
func CreateSymlink(targetPath, linkPath string) error {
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

// CopyFromStore copies a file from store to project, removing any existing symlink
func CopyFromStore(storePath, projectPath string) error {
	// Remove existing symlink/file
	if err := os.RemoveAll(projectPath); err != nil {
		return err
	}

	// Ensure parent directory exists
	if err := os.MkdirAll(filepath.Dir(projectPath), 0755); err != nil {
		return err
	}

	// Check if store file is a symlink
	linfo, err := os.Lstat(storePath)
	if err != nil {
		return err
	}

	if linfo.Mode()&os.ModeSymlink != 0 {
		// Recreate symlink
		target, err := os.Readlink(storePath)
		if err != nil {
			return err
		}
		return os.Symlink(target, projectPath)
	}

	// Copy regular file/directory
	return copyPath(storePath, projectPath)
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
	content, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, content, 0644)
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

		// Check if entry is a symlink
		linfo, err := os.Lstat(srcPath)
		if err != nil {
			return err
		}

		if linfo.Mode()&os.ModeSymlink != 0 {
			target, err := os.Readlink(srcPath)
			if err != nil {
				return err
			}
			if err := os.Symlink(target, dstPath); err != nil {
				return err
			}
		} else if entry.IsDir() {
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
