package main

import (
	"github.com/multiformats/go-multiaddr"
	manet "github.com/multiformats/go-multiaddr/net"
)

// IsPublicOrDNSAddr checks if multiaddr is publicly routable or DNS
// Ported from ribs/rbdeal/sp_crawl.go:493-507
func IsPublicOrDNSAddr(a multiaddr.Multiaddr) bool {
	if manet.IsPublicAddr(a) {
		return true
	}

	isPublic := false
	multiaddr.ForEach(a, func(c multiaddr.Component) bool {
		switch c.Protocol().Code {
		case multiaddr.P_DNS, multiaddr.P_DNS4, multiaddr.P_DNS6:
			isPublic = true
		}
		return false
	})
	return isPublic
}
