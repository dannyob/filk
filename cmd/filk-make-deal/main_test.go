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
	cmd := exec.Command("go", "build", "-o", "fil-make-deal-test")
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to build: %v", err)
	}
	defer exec.Command("rm", "fil-make-deal-test").Run()

	// Run with --help
	cmd = exec.Command("./fil-make-deal-test", "--help")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("failed to run: %v", err)
	}

	outputStr := string(output)
	if !strings.Contains(outputStr, "filk-make-deal") {
		t.Errorf("expected help text to contain 'filk-make-deal'")
	}

	if !strings.Contains(outputStr, "Create storage deals") {
		t.Errorf("expected help text to contain description")
	}
}

func TestCLI_RequiresCarFile(t *testing.T) {
	// Build the binary
	cmd := exec.Command("go", "build", "-o", "fil-make-deal-test")
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to build: %v", err)
	}
	defer exec.Command("rm", "fil-make-deal-test").Run()

	// Run without arguments
	cmd = exec.Command("./fil-make-deal-test")
	output, err := cmd.CombinedOutput()

	// Should fail
	if err == nil {
		t.Errorf("expected error when no CAR file provided")
	}

	outputStr := string(output)
	if !strings.Contains(outputStr, "missing required argument") {
		t.Errorf("expected error message about missing argument")
	}
}

func TestCLI_MockMode(t *testing.T) {
	// Create test CAR file
	tmpDir := t.TempDir()
	carFile := filepath.Join(tmpDir, "test.car")
	if err := os.WriteFile(carFile, []byte("test car content"), 0644); err != nil {
		t.Fatal(err)
	}

	// Build the binary
	cmd := exec.Command("go", "build", "-o", "fil-make-deal-test")
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to build: %v", err)
	}
	defer exec.Command("rm", "fil-make-deal-test").Run()

	// Run with mock flag and explicit provider (no database needed)
	cmd = exec.Command("./fil-make-deal-test", "--mock", "--provider", "f01234", carFile)
	output, err := cmd.CombinedOutput()

	if err != nil {
		t.Fatalf("failed to run in mock mode: %v\n%s", err, output)
	}

	outputStr := string(output)
	if !strings.Contains(outputStr, "MOCK") || !strings.Contains(outputStr, "test.car") {
		t.Errorf("expected mock mode output, got: %s", outputStr)
	}
}

func TestCLI_Flags(t *testing.T) {
	// Build the binary
	cmd := exec.Command("go", "build", "-o", "fil-make-deal-test")
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to build: %v", err)
	}
	defer exec.Command("rm", "fil-make-deal-test").Run()

	// Run with --help and check for expected flags
	cmd = exec.Command("./fil-make-deal-test", "--help")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("failed to run: %v", err)
	}

	outputStr := string(output)
	expectedFlags := []string{
		"--count",
		"--duration",
		"--verified",
		"--mock",
		"--provider",
	}

	for _, flag := range expectedFlags {
		if !strings.Contains(outputStr, flag) {
			t.Errorf("expected help to contain flag %s", flag)
		}
	}
}
