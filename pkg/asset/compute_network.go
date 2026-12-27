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

package asset

import (
	"context"
	"fmt"

	gcp "go.probo.inc/probo/pkg/cloud/gcp"
	"google.golang.org/api/compute/v1"
)

func ListComputeNetworks(ctx context.Context, session *gcp.Session) ([]AssetObservation, error) {
	if session == nil {
		return nil, fmt.Errorf("cannot list compute networks: missing session")
	}

	svc, err := computeService(ctx, session)
	if err != nil {
		return nil, err
	}

	var (
		pages  int
		listed []*compute.Network
	)

	err = svc.Networks.List(session.AccountID()).Pages(ctx, func(page *compute.NetworkList) error {
		if err := stopAtPageLimit(&pages); err != nil {
			return err
		}

		if page == nil {
			return nil
		}

		listed = append(listed, page.Items...)

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("cannot list compute networks: %w", err)
	}

	return mapComputeList(listed, mapComputeNetwork)
}

func ListComputeSubnetworks(ctx context.Context, session *gcp.Session) ([]AssetObservation, error) {
	if session == nil {
		return nil, fmt.Errorf("cannot list compute subnetworks: missing session")
	}

	svc, err := computeService(ctx, session)
	if err != nil {
		return nil, err
	}

	var (
		pages  int
		listed []*compute.Subnetwork
	)

	err = svc.Subnetworks.AggregatedList(session.AccountID()).Pages(
		ctx,
		func(page *compute.SubnetworkAggregatedList) error {
			if err := stopAtPageLimit(&pages); err != nil {
				return err
			}

			if page == nil {
				return nil
			}

			for _, scope := range page.Items {
				listed = append(listed, scope.Subnetworks...)
			}

			return nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot list compute subnetworks: %w", err)
	}

	return mapComputeList(listed, mapComputeSubnetwork)
}

func ListComputeFirewalls(ctx context.Context, session *gcp.Session) ([]AssetObservation, error) {
	if session == nil {
		return nil, fmt.Errorf("cannot list compute firewalls: missing session")
	}

	svc, err := computeService(ctx, session)
	if err != nil {
		return nil, err
	}

	var (
		pages  int
		listed []*compute.Firewall
	)

	err = svc.Firewalls.List(session.AccountID()).Pages(ctx, func(page *compute.FirewallList) error {
		if err := stopAtPageLimit(&pages); err != nil {
			return err
		}

		if page == nil {
			return nil
		}

		listed = append(listed, page.Items...)

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("cannot list compute firewalls: %w", err)
	}

	return mapComputeList(listed, mapComputeFirewall)
}

func ListComputeRoutes(ctx context.Context, session *gcp.Session) ([]AssetObservation, error) {
	if session == nil {
		return nil, fmt.Errorf("cannot list compute routes: missing session")
	}

	svc, err := computeService(ctx, session)
	if err != nil {
		return nil, err
	}

	var (
		pages  int
		listed []*compute.Route
	)

	err = svc.Routes.List(session.AccountID()).Pages(ctx, func(page *compute.RouteList) error {
		if err := stopAtPageLimit(&pages); err != nil {
			return err
		}

		if page == nil {
			return nil
		}

		listed = append(listed, page.Items...)

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("cannot list compute routes: %w", err)
	}

	return mapComputeList(listed, mapComputeRoute)
}

func mapComputeNetwork(item *compute.Network) (AssetObservation, error) {
	if item == nil || item.Name == "" {
		return AssetObservation{}, fmt.Errorf("cannot map compute network: missing name")
	}

	path, err := computeResourcePath(item.SelfLink)
	if err != nil {
		return AssetObservation{}, fmt.Errorf("cannot map compute network: %w", err)
	}

	var routingMode string
	if item.RoutingConfig != nil {
		routingMode = item.RoutingConfig.RoutingMode
	}

	return AssetObservation{
		ExternalID: path,
		Name:       item.Name,
		Configuration: ComputeNetworkConfiguration{
			AutoCreateSubnetworks: item.AutoCreateSubnetworks,
			RoutingMode:           routingMode,
		},
		SchemaVersion: ComputeNetworkSchemaVersion,
	}, nil
}

func mapComputeSubnetwork(item *compute.Subnetwork) (AssetObservation, error) {
	if item == nil || item.Name == "" {
		return AssetObservation{}, fmt.Errorf("cannot map compute subnetwork: missing name")
	}

	path, err := computeResourcePath(item.SelfLink)
	if err != nil {
		return AssetObservation{}, fmt.Errorf("cannot map compute subnetwork: %w", err)
	}

	regionName := resourceShortName(item.Region)

	var region *string
	if regionName != "" {
		region = new(regionName)
	}

	return AssetObservation{
		ExternalID: path,
		Name:       item.Name,
		Region:     region,
		Configuration: ComputeSubnetworkConfiguration{
			Network:               resourceShortName(item.Network),
			CIDR:                  item.IpCidrRange,
			Region:                regionName,
			PrivateIPGoogleAccess: item.PrivateIpGoogleAccess,
		},
		SchemaVersion: ComputeSubnetworkSchemaVersion,
	}, nil
}

func mapComputeFirewall(item *compute.Firewall) (AssetObservation, error) {
	if item == nil || item.Name == "" {
		return AssetObservation{}, fmt.Errorf("cannot map compute firewall: missing name")
	}

	path, err := computeResourcePath(item.SelfLink)
	if err != nil {
		return AssetObservation{}, fmt.Errorf("cannot map compute firewall: %w", err)
	}

	sourceRanges := make([]string, 0, len(item.SourceRanges))
	sourceRanges = append(sourceRanges, item.SourceRanges...)

	return AssetObservation{
		ExternalID: path,
		Name:       item.Name,
		Configuration: ComputeFirewallConfiguration{
			Network:      resourceShortName(item.Network),
			Direction:    item.Direction,
			Priority:     item.Priority,
			SourceRanges: sourceRanges,
			Allowed:      firewallAllowed(item.Allowed),
		},
		SchemaVersion: ComputeFirewallSchemaVersion,
	}, nil
}

func mapComputeRoute(item *compute.Route) (AssetObservation, error) {
	if item == nil || item.Name == "" {
		return AssetObservation{}, fmt.Errorf("cannot map compute route: missing name")
	}

	path, err := computeResourcePath(item.SelfLink)
	if err != nil {
		return AssetObservation{}, fmt.Errorf("cannot map compute route: %w", err)
	}

	return AssetObservation{
		ExternalID: path,
		Name:       item.Name,
		Configuration: ComputeRouteConfiguration{
			Network:   resourceShortName(item.Network),
			DestRange: item.DestRange,
			NextHop:   routeNextHop(item),
			RouteType: item.RouteType,
			Priority:  item.Priority,
		},
		SchemaVersion: ComputeRouteSchemaVersion,
	}, nil
}

func firewallAllowed(rules []*compute.FirewallAllowed) []string {
	allowed := make([]string, 0)

	for _, rule := range rules {
		if rule == nil || rule.IPProtocol == "" {
			continue
		}

		if len(rule.Ports) == 0 {
			allowed = append(allowed, rule.IPProtocol)
			continue
		}

		for _, port := range rule.Ports {
			allowed = append(allowed, rule.IPProtocol+":"+port)
		}
	}

	return allowed
}

func routeNextHop(item *compute.Route) string {
	for _, hop := range []string{
		item.NextHopGateway,
		item.NextHopIp,
		item.NextHopInstance,
		item.NextHopVpnTunnel,
		item.NextHopIlb,
		item.NextHopNetwork,
		item.NextHopPeering,
		item.NextHopHub,
	} {
		if hop != "" {
			return resourceShortName(hop)
		}
	}

	return ""
}
