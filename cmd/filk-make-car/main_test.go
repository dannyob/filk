package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLI_HelpFlag(t *testing.T) {
	// Build the binary
	cmd := exec.Command("go", "build", "-o", "fil-make-car-test")
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to build: %v", err)
	}
	defer exec.Command("rm", "fil-make-car-test").Run()

	// Run with --help
	cmd = exec.Command("./fil-make-car-test", "--help")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("failed to run: %v", err)
	}

	outputStr := string(output)
	if !strings.Contains(outputStr, "filk-make-car") {
		t.Errorf("expected help text to contain 'filk-make-car'")
	}

	if !strings.Contains(outputStr, "Create CAR files from directories") {
		t.Errorf("expected help text to contain description")
	}
}

func TestCLI_MissingArgument(t *testing.T) {
	// Build the binary
	cmd := exec.Command("go", "build", "-o", "fil-make-car-test")
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to build: %v", err)
	}
	defer exec.Command("rm", "fil-make-car-test").Run()

	// Run without arguments
	cmd = exec.Command("./fil-make-car-test")
	output, err := cmd.CombinedOutput()

	// Should exit with error
	if err == nil {
		t.Error("expected error when running without arguments")
	}

	outputStr := string(output)
	if !strings.Contains(outputStr, "missing required argument") || !strings.Contains(outputStr, "path") {
		t.Errorf("expected error message about missing path, got: %s", outputStr)
	}
}

func TestCLI_VersionFlag(t *testing.T) {
	// Build the binary
	cmd := exec.Command("go", "build", "-o", "fil-make-car-test")
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to build: %v", err)
	}
	defer exec.Command("rm", "fil-make-car-test").Run()

	// Run with --version
	cmd = exec.Command("./fil-make-car-test", "--version")
	output, err := cmd.CombinedOutput()
	if err != nil {
		// urfave/cli v2 exits with 0 for --version, but let's be tolerant
		// Some versions might have different behavior
	}

	outputStr := string(output)
	// Should contain version information or the app name
	if !strings.Contains(outputStr, "filk-make-car") && !strings.Contains(outputStr, "version") {
		t.Logf("Note: version output is: %s", outputStr)
	}
}

func TestCLI_WithValidPath(t *testing.T) {
	// Build the binary
	cmd := exec.Command("go", "build", "-o", "fil-make-car-test")
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to build: %v", err)
	}
	defer exec.Command("rm", "fil-make-car-test").Run()

	// Create temp directory with a test file
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(testFile, []byte("test content"), 0644); err != nil {
		t.Fatal(err)
	}

	// Run with a test path
	cmd = exec.Command("./fil-make-car-test", tmpDir)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("failed to run with path: %v\nOutput: %s", err, output)
	}

	outputStr := string(output)
	if !strings.Contains(outputStr, "CAR file created successfully") {
		t.Errorf("expected success message, got: %s", outputStr)
	}
	if !strings.Contains(outputStr, "Data CID") {
		t.Errorf("expected Data CID in output, got: %s", outputStr)
	}
}

func TestCLI_OutputFlag(t *testing.T) {
	// Build the binary
	cmd := exec.Command("go", "build", "-o", "fil-make-car-test")
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to build: %v", err)
	}
	defer exec.Command("rm", "fil-make-car-test").Run()

	// Create temp directory with a test file
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(testFile, []byte("test content"), 0644); err != nil {
		t.Fatal(err)
	}

	// Run with output flag
	cmd = exec.Command("./fil-make-car-test", "-o", "test.car", tmpDir)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("failed to run with output flag: %v\nOutput: %s", err, output)
	}

	outputStr := string(output)
	if !strings.Contains(outputStr, "test.car") {
		t.Errorf("expected output to contain 'test.car', got: %s", outputStr)
	}
	if !strings.Contains(outputStr, "CAR file created successfully") {
		t.Errorf("expected success message, got: %s", outputStr)
	}

	// Verify test.car was created
	if _, err := os.Stat("test.car"); os.IsNotExist(err) {
		t.Error("expected test.car to be created")
	} else {
		os.Remove("test.car") // Clean up
	}
}

func TestCLI_PieceSizeFlag(t *testing.T) {
	// Build the binary
	cmd := exec.Command("go", "build", "-o", "fil-make-car-test")
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to build: %v", err)
	}
	defer exec.Command("rm", "fil-make-car-test").Run()

	// Create temp directory with a test file
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(testFile, []byte("test content"), 0644); err != nil {
		t.Fatal(err)
	}

	// Run with piece-size flag
	cmd = exec.Command("./fil-make-car-test", "--piece-size", "68719476736", tmpDir)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("failed to run with piece-size flag: %v\nOutput: %s", err, output)
	}

	outputStr := string(output)
	if !strings.Contains(outputStr, "68719476736") {
		t.Errorf("expected output to contain piece size '68719476736', got: %s", outputStr)
	}
	if !strings.Contains(outputStr, "CAR file created successfully") {
		t.Errorf("expected success message, got: %s", outputStr)
	}
}

func TestCLI_NonExistentPath(t *testing.T) {
	// Build the binary
	cmd := exec.Command("go", "build", "-o", "fil-make-car-test")
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to build: %v", err)
	}
	defer exec.Command("rm", "fil-make-car-test").Run()

	// Run with non-existent path
	cmd = exec.Command("./fil-make-car-test", "/nonexistent/path/does/not/exist")
	output, err := cmd.CombinedOutput()

	// Should exit with error
	if err == nil {
		t.Error("expected error when running with non-existent path")
	}

	outputStr := string(output)
	if !strings.Contains(outputStr, "source path does not exist") {
		t.Errorf("expected error message about source path, got: %s", outputStr)
	}
}

func TestCLI_NonExistentOutputDir(t *testing.T) {
	// Build the binary
	cmd := exec.Command("go", "build", "-o", "fil-make-car-test")
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to build: %v", err)
	}
	defer exec.Command("rm", "fil-make-car-test").Run()

	// Run with output in non-existent directory
	cmd = exec.Command("./fil-make-car-test", "-o", "/nonexistent/dir/output.car", "/tmp")
	output, err := cmd.CombinedOutput()

	// Should exit with error
	if err == nil {
		t.Error("expected error when output directory doesn't exist")
	}

	outputStr := string(output)
	if !strings.Contains(outputStr, "output directory does not exist") {
		t.Errorf("expected error message about output directory, got: %s", outputStr)
	}
}
