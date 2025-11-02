package main

import (
	"time"
)

// CrawlOptions configures the SP crawler
type CrawlOptions struct {
	MaxProviders int           // Max SPs to test
	MinProviders int           // Min to test before early stop
	TargetGood   int           // Target good SPs to find
	Parallelism  int           // Concurrent goroutines
	Timeout      time.Duration // Per-SP timeout
}

// DefaultCrawlOptions returns conservative defaults
func DefaultCrawlOptions() CrawlOptions {
	return CrawlOptions{
		MaxProviders: 200,
		MinProviders: 50,
		TargetGood:   5,
		Parallelism:  32,
		Timeout:      45 * time.Second,
	}
}

// CrawlResult contains test results for a single SP
type CrawlResult struct {
	ProviderID string
	Timestamp  time.Time

	Reachable bool
	PingMs    int
	Protocols []string // e.g. ["http", "graphsync"]
	AskPrice  float64

	Multiaddrs []string // Raw multiaddr strings

	Error error
}

// IsReachable checks if SP is reachable
func (r CrawlResult) IsReachable() bool {
	return r.Reachable
}
