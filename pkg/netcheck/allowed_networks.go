// Copyright (c) 2026 Probo Inc <hello@probo.com>.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package netcheck

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"slices"
	"strings"
	"syscall"
)

// AllowedNetworks lists non-public networks that outbound requests may reach
// in addition to public addresses. An empty list allows public addresses only.
type AllowedNetworks []netip.Prefix

// alwaysBlockedPrefixes stay blocked even when an allowed network covers them:
// cloud metadata services outside link-local space, and IPv6 transition ranges
// that can wrap any IPv4 address, metadata services included.
var alwaysBlockedPrefixes = []netip.Prefix{
	netip.MustParsePrefix("100.100.100.200/32"), // Alibaba Cloud metadata
	netip.MustParsePrefix("fd00:ec2::254/128"),  // AWS IPv6 metadata
	netip.MustParsePrefix("64:ff9b::/96"),       // RFC 6052 NAT64 well-known prefix
	netip.MustParsePrefix("64:ff9b:1::/48"),     // RFC 8215 NAT64 local-use prefix
	netip.MustParsePrefix("2001::/32"),          // RFC 4380 Teredo
	netip.MustParsePrefix("2002::/16"),          // RFC 3056 6to4
}

// ParseAllowedNetworks parses IP addresses and CIDR ranges.
func ParseAllowedNetworks(entries []string) (AllowedNetworks, error) {
	networks := make(AllowedNetworks, 0, len(entries))

	for _, entry := range entries {
		entry = strings.TrimSpace(entry)

		if strings.Contains(entry, "/") {
			prefix, err := netip.ParsePrefix(entry)
			if err != nil {
				return nil, fmt.Errorf("cannot parse CIDR %q: %w", entry, err)
			}

			prefix = prefix.Masked()

			// Allows unmaps dialed addresses, so an IPv4-mapped range is
			// stored as the IPv4 range it maps. Masking leaves a mapped
			// address only when the range is at least /96.
			if prefix.Addr().Is4In6() {
				prefix = netip.PrefixFrom(prefix.Addr().Unmap(), prefix.Bits()-96)
			}

			networks = append(networks, prefix)

			continue
		}

		addr, err := netip.ParseAddr(entry)
		if err != nil {
			return nil, fmt.Errorf("cannot parse IP address %q: %w", entry, err)
		}

		addr = addr.Unmap()
		networks = append(networks, netip.PrefixFrom(addr, addr.BitLen()))
	}

	return networks, nil
}

// Allows reports whether addr may be dialed: a public address, or an address
// inside an allowed network. Unspecified, multicast and link-local addresses,
// which include the cloud metadata service at 169.254.169.254, are refused
// whatever the list, and so are alwaysBlockedPrefixes.
func (n AllowedNetworks) Allows(addr netip.Addr) bool {
	addr = addr.Unmap()

	if isPublicAddr(addr) {
		return true
	}

	if !addr.IsValid() ||
		addr.IsUnspecified() ||
		addr.IsLinkLocalUnicast() ||
		addr.IsLinkLocalMulticast() ||
		addr.IsInterfaceLocalMulticast() ||
		addr.IsMulticast() {
		return false
	}

	for _, prefix := range alwaysBlockedPrefixes {
		if prefix.Contains(addr) {
			return false
		}
	}

	for _, prefix := range n {
		if prefix.Contains(addr) {
			return true
		}
	}

	return false
}

// DialControl is a net.Dialer.Control function that rejects peer addresses
// Allows refuses. Like the package DialControl, it runs on the resolved peer
// address at connect time, which defeats DNS rebinding.
func (n AllowedNetworks) DialControl(network, address string, _ syscall.RawConn) error {
	switch network {
	case "tcp", "tcp4", "tcp6", "udp", "udp4", "udp6":
	default:
		return fmt.Errorf("%w: refusing non-IP network %q", ErrBlockedAddress, network)
	}

	addrPort, err := netip.ParseAddrPort(address)
	if err != nil {
		return fmt.Errorf("%w: cannot parse peer address %q: %v", ErrBlockedAddress, address, err)
	}

	if !n.Allows(addrPort.Addr()) {
		return fmt.Errorf("%w: %s", ErrBlockedAddress, addrPort.Addr())
	}

	return nil
}

// CheckHost returns an error wrapping ErrBlockedAddress when host is an IP
// address that Allows refuses, or a name that resolves only to such
// addresses. A lookup failure is returned as is, so the caller decides
// whether a name that does not resolve yet is acceptable.
func (n AllowedNetworks) CheckHost(ctx context.Context, host string) error {
	if addr, err := netip.ParseAddr(host); err == nil {
		if !n.Allows(addr) {
			return fmt.Errorf("%w: %s", ErrBlockedAddress, addr)
		}

		return nil
	}

	addrs, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return fmt.Errorf("cannot resolve host %q: %w", host, err)
	}

	if slices.ContainsFunc(addrs, n.Allows) {
		return nil
	}

	return fmt.Errorf("%w: host %q resolves only to refused addresses", ErrBlockedAddress, host)
}
