package testutil

import (
	"path/filepath"
	"testing"
)

// CreateTestDirectory creates a test directory structure
// Returns the path to the created directory
func CreateTestDirectory(t *testing.T) string {
	t.Helper()

	dir := CreateTempDir(t)

	// Create test files
	CreateTestFile(t, filepath.Join(dir, "file1.txt"), "Content of file 1\n")
	CreateTestFile(t, filepath.Join(dir, "file2.txt"), "Content of file 2\n")
	CreateTestFile(t, filepath.Join(dir, "subdir", "file3.txt"), "Content of file 3\n")

	return dir
}

// CreateEmptyDirectory creates an empty test directory
func CreateEmptyDirectory(t *testing.T) string {
	t.Helper()
	return CreateTempDir(t)
}

// CreateSingleFileDirectory creates a directory with a single file
func CreateSingleFileDirectory(t *testing.T, filename, content string) string {
	t.Helper()

	dir := CreateTempDir(t)
	CreateTestFile(t, filepath.Join(dir, filename), content)

	return dir
}
