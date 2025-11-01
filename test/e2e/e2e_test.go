//go:build e2e

package e2e

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestBinariesExist verifies that all binaries are built before running E2E tests
func TestBinariesExist(t *testing.T) {
	binaries := []string{"filk-make-car", "filk-find-sp", "filk-make-deal"}
	binDir := filepath.Join("..", "..", "bin")

	for _, binary := range binaries {
		path := filepath.Join(binDir, binary)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Fatalf("binary not found: %s (run 'make build' first)", path)
		}
		t.Logf("Found binary: %s", path)
	}
}

// TestMakeCarBasic tests basic CAR file creation
func TestMakeCarBasic(t *testing.T) {
	// Create test directory
	testDir := t.TempDir()
	testFile := filepath.Join(testDir, "test.txt")
	if err := os.WriteFile(testFile, []byte("test content\n"), 0644); err != nil {
		t.Fatal(err)
	}

	// Create output CAR path
	outputCAR := filepath.Join(testDir, "output.car")

	// Run filk-make-car
	cmd := exec.Command("../../bin/filk-make-car", "-o", outputCAR, testDir)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("filk-make-car failed: %v\nOutput: %s", err, output)
	}

	// Verify CAR file was created
	if _, err := os.Stat(outputCAR); os.IsNotExist(err) {
		t.Fatalf("CAR file not created: %s", outputCAR)
	}

	// Verify CAR file has content
	stat, err := os.Stat(outputCAR)
	if err != nil {
		t.Fatal(err)
	}
	if stat.Size() == 0 {
		t.Error("CAR file is empty")
	}

	t.Logf("Created CAR file: %s (%d bytes)", outputCAR, stat.Size())
}

// TestMakeCarHelp tests that --help works
func TestMakeCarHelp(t *testing.T) {
	cmd := exec.Command("../../bin/filk-make-car", "--help")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("filk-make-car --help failed: %v", err)
	}

	outputStr := string(output)
	if !strings.Contains(outputStr, "filk-make-car") {
		t.Error("help output doesn't contain tool name")
	}
	if !strings.Contains(outputStr, "Create CAR files") || strings.Contains(outputStr, "CAR") {
		t.Log("Help output should mention CAR files")
	}
}

// TestFindSpHelp tests that fil-find-sp help works
func TestFindSpHelp(t *testing.T) {
	cmd := exec.Command("../../bin/filk-find-sp", "--help")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("filk-find-sp --help failed: %v", err)
	}

	outputStr := string(output)
	if !strings.Contains(outputStr, "filk-find-sp") {
		t.Error("help output doesn't contain tool name")
	}
}

// TestMakeDealHelp tests that filk-make-deal help works
func TestMakeDealHelp(t *testing.T) {
	cmd := exec.Command("../../bin/filk-make-deal", "--help")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("filk-make-deal --help failed: %v", err)
	}

	outputStr := string(output)
	if !strings.Contains(outputStr, "filk-make-deal") {
		t.Error("help output doesn't contain tool name")
	}
}
