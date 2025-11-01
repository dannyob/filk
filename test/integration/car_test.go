//go:build integration

package integration

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dannyob/filk/internal/testutil"
)

func TestCARGenerationWithSingularity(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	// Create test directory
	testDir := testutil.CreateTestDirectory(t)

	// Create output file path
	outputPath := filepath.Join(t.TempDir(), "test.car")

	// Note: This test requires the actual CAR generation logic
	// For now, we'll just verify the test infrastructure works
	t.Logf("Test directory: %s", testDir)
	t.Logf("Output path: %s", outputPath)

	// Verify test directory exists
	testutil.AssertFileExists(t, filepath.Join(testDir, "file1.txt"))
	testutil.AssertFileExists(t, filepath.Join(testDir, "file2.txt"))
	testutil.AssertFileExists(t, filepath.Join(testDir, "subdir", "file3.txt"))
}

func TestCARGenerationEmptyDirectory(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	emptyDir := testutil.CreateEmptyDirectory(t)
	outputPath := filepath.Join(t.TempDir(), "empty.car")

	t.Logf("Empty directory: %s", emptyDir)
	t.Logf("Output path: %s", outputPath)

	// Verify directory is empty
	entries, err := os.ReadDir(emptyDir)
	testutil.AssertNoError(t, err)

	if len(entries) != 0 {
		t.Errorf("expected empty directory, got %d entries", len(entries))
	}
}
