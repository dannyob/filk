package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"
)

// isTerminal checks if fd is a terminal
func isTerminal(fd *os.File) bool {
	return term.IsTerminal(int(fd.Fd()))
}

// readProvidersFromStdin reads comma-separated provider IDs from stdin
func readProvidersFromStdin() ([]string, error) {
	return readProvidersFromReader(os.Stdin)
}

// readProvidersFromReader reads from any reader (for testing)
func readProvidersFromReader(r io.Reader) ([]string, error) {
	scanner := bufio.NewScanner(r)
	var lines []string

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			lines = append(lines, line)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to read stdin: %w", err)
	}

	if len(lines) == 0 {
		return nil, fmt.Errorf("no input received")
	}

	// Join all lines and split by comma
	input := strings.Join(lines, "")
	parts := strings.Split(input, ",")

	var providers []string
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			providers = append(providers, trimmed)
		}
	}

	return providers, nil
}
