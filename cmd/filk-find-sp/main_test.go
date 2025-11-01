package main

import (
	"os/exec"
	"strings"
	"testing"
)

func TestCLI_HelpFlag(t *testing.T) {
	// Build the binary
	cmd := exec.Command("go", "build", "-o", "fil-find-sp-test")
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to build: %v", err)
	}
	defer exec.Command("rm", "fil-find-sp-test").Run()

	// Run with --help
	cmd = exec.Command("./fil-find-sp-test", "--help")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("failed to run: %v", err)
	}

	outputStr := string(output)
	if !strings.Contains(outputStr, "filk-find-sp") {
		t.Errorf("expected help text to contain 'filk-find-sp'")
	}

	if !strings.Contains(outputStr, "storage provider") || !strings.Contains(outputStr, "provider") {
		t.Errorf("expected help text to contain description about providers")
	}
}

func TestCLI_RequiredFlags(t *testing.T) {
	// Build the binary
	cmd := exec.Command("go", "build", "-o", "fil-find-sp-test")
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to build: %v", err)
	}
	defer exec.Command("rm", "fil-find-sp-test").Run()

	tests := []struct {
		name     string
		args     []string
		wantFlag string
	}{
		{
			name:     "has min-providers flag",
			args:     []string{"--help"},
			wantFlag: "min-providers",
		},
		{
			name:     "has max-price flag",
			args:     []string{"--help"},
			wantFlag: "max-price",
		},
		{
			name:     "has verified-only flag",
			args:     []string{"--help"},
			wantFlag: "verified-only",
		},
		{
			name:     "has config flag",
			args:     []string{"--help"},
			wantFlag: "config",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command("./fil-find-sp-test", tt.args...)
			output, _ := cmd.CombinedOutput()
			outputStr := string(output)

			if !strings.Contains(outputStr, tt.wantFlag) {
				t.Errorf("expected help text to contain flag '%s'", tt.wantFlag)
			}
		})
	}
}
