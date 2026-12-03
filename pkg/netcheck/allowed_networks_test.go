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

package netcheck_test

import (
	"context"
	"net/netip"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/netcheck"
)

func mustAllowedNetworks(t *testing.T, entries ...string) netcheck.AllowedNetworks {
	t.Helper()

	networks, err := netcheck.ParseAllowedNetworks(entries)
	require.NoError(t, err)

	return networks
}

func TestParseAllowedNetworks(t *testing.T) {
	t.Parallel()

	t.Run(
		"parses addresses and ranges",
		func(t *testing.T) {
			t.Parallel()

			networks, err := netcheck.ParseAllowedNetworks(
				[]string{"10.20.0.0/16", " 192.168.1.10 ", "fd12:3456::/48", "10.30.1.7/16"},
			)
			require.NoError(t, err)
			assert.Equal(
				t,
				netcheck.AllowedNetworks{
					netip.MustParsePrefix("10.20.0.0/16"),
					netip.MustParsePrefix("192.168.1.10/32"),
					netip.MustParsePrefix("fd12:3456::/48"),
					netip.MustParsePrefix("10.30.0.0/16"),
				},
				networks,
			)
		},
	)

	t.Run(
		"stores IPv4-mapped entries as IPv4",
		func(t *testing.T) {
			t.Parallel()

			networks, err := netcheck.ParseAllowedNetworks(
				[]string{"::ffff:10.20.0.0/112", "::ffff:192.168.1.10"},
			)
			require.NoError(t, err)
			assert.Equal(
				t,
				netcheck.AllowedNetworks{
					netip.MustParsePrefix("10.20.0.0/16"),
					netip.MustParsePrefix("192.168.1.10/32"),
				},
				networks,
			)
			assert.True(t, networks.Allows(netip.MustParseAddr("10.20.3.4")))
			assert.True(t, networks.Allows(netip.MustParseAddr("::ffff:10.20.3.4")))
			assert.False(t, networks.Allows(netip.MustParseAddr("10.21.0.1")))
		},
	)

	t.Run(
		"rejects an invalid range",
		func(t *testing.T) {
			t.Parallel()

			_, err := netcheck.ParseAllowedNetworks([]string{"10.20.0.0/33"})
			require.Error(t, err)
			assert.Contains(t, err.Error(), `cannot parse CIDR "10.20.0.0/33"`)
		},
	)

	t.Run(
		"rejects a host name",
		func(t *testing.T) {
			t.Parallel()

			_, err := netcheck.ParseAllowedNetworks([]string{"siem.internal"})
			require.Error(t, err)
			assert.Contains(t, err.Error(), `cannot parse IP address "siem.internal"`)
		},
	)
}

func TestAllowedNetworks_Allows(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		allowed []string
		addr    string
		want    bool
	}{
		{name: "public address without a list", addr: "1.1.1.1", want: true},
		{name: "public IPv6 address without a list", addr: "2606:4700:4700::1111", want: true},
		{name: "private address without a list", addr: "10.20.3.4", want: false},
		{name: "loopback without a list", addr: "127.0.0.1", want: false},
		{name: "private address in a listed range", allowed: []string{"10.20.0.0/16"}, addr: "10.20.3.4", want: true},
		{name: "private address outside the listed range", allowed: []string{"10.20.0.0/16"}, addr: "10.21.0.1", want: false},
		{name: "listed single address", allowed: []string{"192.168.1.10"}, addr: "192.168.1.10", want: true},
		{name: "IPv4-mapped address in a listed range", allowed: []string{"10.20.0.0/16"}, addr: "::ffff:10.20.3.4", want: true},
		{name: "unique local address in a listed range", allowed: []string{"fd12:3456::/48"}, addr: "fd12:3456::1", want: true},
		{name: "CGNAT address in a listed range", allowed: []string{"100.64.0.0/10"}, addr: "100.100.1.1", want: true},
		{name: "loopback when listed", allowed: []string{"127.0.0.0/8"}, addr: "127.0.0.1", want: true},
		{name: "public address with a list", allowed: []string{"10.20.0.0/16"}, addr: "8.8.8.8", want: true},
		{name: "cloud metadata when its range is listed", allowed: []string{"169.254.0.0/16"}, addr: "169.254.169.254", want: false},
		{name: "cloud metadata when everything is listed", allowed: []string{"0.0.0.0/0"}, addr: "169.254.169.254", want: false},
		{name: "ECS task metadata when everything is listed", allowed: []string{"0.0.0.0/0"}, addr: "169.254.170.2", want: false},
		{name: "Alibaba Cloud metadata when CGNAT is listed", allowed: []string{"100.64.0.0/10"}, addr: "100.100.100.200", want: false},
		{name: "AWS IPv6 metadata when unique local is listed", allowed: []string{"fc00::/7"}, addr: "fd00:ec2::254", want: false},
		{name: "IPv6 link-local when everything is listed", allowed: []string{"::/0"}, addr: "fe80::1", want: false},
		{name: "NAT64 metadata when everything is listed", allowed: []string{"::/0"}, addr: "64:ff9b::a9fe:a9fe", want: false},
		{name: "unspecified when everything is listed", allowed: []string{"0.0.0.0/0"}, addr: "0.0.0.0", want: false},
		{name: "multicast when everything is listed", allowed: []string{"0.0.0.0/0"}, addr: "224.0.0.1", want: false},
	}

	for _, c := range cases {
		t.Run(
			c.name,
			func(t *testing.T) {
				t.Parallel()

				networks := mustAllowedNetworks(t, c.allowed...)
				assert.Equal(t, c.want, networks.Allows(netip.MustParseAddr(c.addr)))
			},
		)
	}
}

func TestAllowedNetworks_DialControl(t *testing.T) {
	t.Parallel()

	networks := mustAllowedNetworks(t, "10.20.0.0/16")

	t.Run(
		"allows a listed peer",
		func(t *testing.T) {
			t.Parallel()

			require.NoError(t, networks.DialControl("tcp", "10.20.3.4:443", nil))
		},
	)

	t.Run(
		"refuses a private peer that is not listed",
		func(t *testing.T) {
			t.Parallel()

			err := networks.DialControl("tcp4", "192.168.1.10:443", nil)
			require.ErrorIs(t, err, netcheck.ErrBlockedAddress)
		},
	)

	t.Run(
		"refuses a non-IP network",
		func(t *testing.T) {
			t.Parallel()

			err := networks.DialControl("unix", "/var/run/docker.sock", nil)
			require.ErrorIs(t, err, netcheck.ErrBlockedAddress)
		},
	)
}

func TestAllowedNetworks_CheckHost(t *testing.T) {
	t.Parallel()

	t.Run(
		"refuses a private address that is not listed",
		func(t *testing.T) {
			t.Parallel()

			err := netcheck.AllowedNetworks(nil).CheckHost(context.Background(), "10.20.3.4")
			require.ErrorIs(t, err, netcheck.ErrBlockedAddress)
		},
	)

	t.Run(
		"allows a listed address",
		func(t *testing.T) {
			t.Parallel()

			networks := mustAllowedNetworks(t, "10.20.0.0/16")
			require.NoError(t, networks.CheckHost(context.Background(), "10.20.3.4"))
		},
	)

	t.Run(
		"refuses a name that resolves only to loopback",
		func(t *testing.T) {
			t.Parallel()

			err := netcheck.AllowedNetworks(nil).CheckHost(context.Background(), "localhost")
			require.ErrorIs(t, err, netcheck.ErrBlockedAddress)
		},
	)

	t.Run(
		"returns a lookup failure without refusing the host",
		func(t *testing.T) {
			t.Parallel()

			err := netcheck.AllowedNetworks(nil).CheckHost(context.Background(), "probo-webhook.invalid")
			require.Error(t, err)
			assert.NotErrorIs(t, err, netcheck.ErrBlockedAddress)
		},
	)
}
