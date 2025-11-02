package main

import (
	"testing"

	"github.com/multiformats/go-multiaddr"
)

func TestIsPublicOrDNSAddr(t *testing.T) {
	tests := []struct {
		name string
		addr string
		want bool
	}{
		{
			name: "public IPv4",
			addr: "/ip4/1.2.3.4/tcp/1234",
			want: true,
		},
		{
			name: "private IPv4",
			addr: "/ip4/192.168.1.1/tcp/1234",
			want: false,
		},
		{
			name: "localhost",
			addr: "/ip4/127.0.0.1/tcp/8080",
			want: false,
		},
		{
			name: "DNS address",
			addr: "/dns4/example.com/tcp/443/https",
			want: true,
		},
		{
			name: "DNS6 address",
			addr: "/dns6/example.com/tcp/443",
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ma, err := multiaddr.NewMultiaddr(tt.addr)
			if err != nil {
				t.Fatalf("failed to create multiaddr: %v", err)
			}
			got := IsPublicOrDNSAddr(ma)
			if got != tt.want {
				t.Errorf("IsPublicOrDNSAddr() = %v, want %v", got, tt.want)
			}
		})
	}
}
