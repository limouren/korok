package project

import (
	"bufio"
	"os"
	"path/filepath"
)

const (
	excludeFile  = ".git/info/exclude"
	markerStart  = "# korok:start"
	markerEnd    = "# korok:end"
)

// UpdateExclude updates the .git/info/exclude file with tracked files
func UpdateExclude(repoRoot string, files []string) error {
	excludePath := filepath.Join(repoRoot, excludeFile)

	// Ensure directory exists
	if err := os.MkdirAll(filepath.Dir(excludePath), 0755); err != nil {
		return err
	}

	// Read existing content
	existing, err := readExcludeFile(excludePath)
	if err != nil && !os.IsNotExist(err) {
		return err
	}

	// Remove old korok section and add new one
	newContent := removeKorokSection(existing)
	if len(files) > 0 {
		newContent = append(newContent, "")
		newContent = append(newContent, markerStart)
		newContent = append(newContent, files...)
		newContent = append(newContent, markerEnd)
	}

	// Write back
	return writeExcludeFile(excludePath, newContent)
}

// RemoveExclude removes korok entries from .git/info/exclude
func RemoveExclude(repoRoot string) error {
	excludePath := filepath.Join(repoRoot, excludeFile)

	existing, err := readExcludeFile(excludePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	newContent := removeKorokSection(existing)
	return writeExcludeFile(excludePath, newContent)
}

// GetExcludedFiles returns the files currently in the korok section
func GetExcludedFiles(repoRoot string) ([]string, error) {
	excludePath := filepath.Join(repoRoot, excludeFile)

	lines, err := readExcludeFile(excludePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var files []string
	inSection := false
	for _, line := range lines {
		if line == markerStart {
			inSection = true
			continue
		}
		if line == markerEnd {
			break
		}
		if inSection && line != "" {
			files = append(files, line)
		}
	}

	return files, nil
}

func readExcludeFile(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	return lines, scanner.Err()
}

func writeExcludeFile(path string, lines []string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	for _, line := range lines {
		if _, err := file.WriteString(line + "\n"); err != nil {
			return err
		}
	}

	return nil
}

func removeKorokSection(lines []string) []string {
	var result []string
	inSection := false

	for _, line := range lines {
		if line == markerStart {
			inSection = true
			// Remove trailing empty line before marker
			if len(result) > 0 && result[len(result)-1] == "" {
				result = result[:len(result)-1]
			}
			continue
		}
		if line == markerEnd {
			inSection = false
			continue
		}
		if !inSection {
			result = append(result, line)
		}
	}

	// Trim trailing empty lines
	for len(result) > 0 && result[len(result)-1] == "" {
		result = result[:len(result)-1]
	}

	return result
}
