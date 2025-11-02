package main

import (
	"testing"
	"time"
)

func TestDefaultCrawlOptions(t *testing.T) {
	opts := DefaultCrawlOptions()

	if opts.MaxProviders != 200 {
		t.Errorf("expected MaxProviders=200, got %d", opts.MaxProviders)
	}

	if opts.MinProviders != 50 {
		t.Errorf("expected MinProviders=50, got %d", opts.MinProviders)
	}

	if opts.Parallelism != 32 {
		t.Errorf("expected Parallelism=32, got %d", opts.Parallelism)
	}

	if opts.Timeout != 45*time.Second {
		t.Errorf("expected Timeout=45s, got %v", opts.Timeout)
	}
}

func TestCrawlResult_IsReachable(t *testing.T) {
	tests := []struct {
		name   string
		result CrawlResult
		want   bool
	}{
		{
			name: "reachable with ping",
			result: CrawlResult{
				Reachable: true,
				PingMs:    50,
			},
			want: true,
		},
		{
			name: "not reachable",
			result: CrawlResult{
				Reachable: false,
			},
			want: false,
		},
		{
			name: "reachable but slow ping",
			result: CrawlResult{
				Reachable: true,
				PingMs:    200,
			},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.result.IsReachable(); got != tt.want {
				t.Errorf("IsReachable() = %v, want %v", got, tt.want)
			}
		})
	}
}
