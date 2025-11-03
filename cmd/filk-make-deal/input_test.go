package main

import (
	"os"
	"strings"
	"testing"
)

func TestReadProvidersFromStdin(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{
			name:  "comma-separated",
			input: "f01234,f05678,f09012",
			want:  []string{"f01234", "f05678", "f09012"},
		},
		{
			name:  "with whitespace",
			input: "f01234, f05678 , f09012",
			want:  []string{"f01234", "f05678", "f09012"},
		},
		{
			name:  "with newline",
			input: "f01234,f05678,f09012\n",
			want:  []string{"f01234", "f05678", "f09012"},
		},
		{
			name:  "single provider",
			input: "f01234",
			want:  []string{"f01234"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := strings.NewReader(tt.input)
			got, err := readProvidersFromReader(reader)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("expected %d providers, got %d", len(tt.want), len(got))
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("provider[%d]: expected %s, got %s", i, tt.want[i], got[i])
				}
			}
		})
	}
}

func TestIsTerminal_Mock(t *testing.T) {
	// Can't easily test real terminal detection, just verify function exists
	// Real testing happens in integration tests
	// Just check that isTerminal can be called without panicking
	_ = isTerminal(os.Stdin)
}
