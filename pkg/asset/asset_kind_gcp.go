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
	"go.probo.inc/probo/pkg/coredata"
)

const (
	ComputeInstanceKind          = "gcp.compute.instance"
	ComputeInstanceSchemaVersion = 1

	ComputeNetworkKind          = "gcp.compute.network"
	ComputeNetworkSchemaVersion = 1

	ComputeSubnetworkKind          = "gcp.compute.subnetwork"
	ComputeSubnetworkSchemaVersion = 1

	ComputeFirewallKind          = "gcp.compute.firewall"
	ComputeFirewallSchemaVersion = 1

	ComputeRouteKind          = "gcp.compute.route"
	ComputeRouteSchemaVersion = 1

	ComputeDiskKind          = "gcp.compute.disk"
	ComputeDiskSchemaVersion = 1

	ComputeAddressKind          = "gcp.compute.address"
	ComputeAddressSchemaVersion = 1

	ComputeForwardingRuleKind          = "gcp.compute.forwarding_rule"
	ComputeForwardingRuleSchemaVersion = 1

	ComputeBackendServiceKind          = "gcp.compute.backend_service"
	ComputeBackendServiceSchemaVersion = 1

	StorageBucketKind          = "gcp.storage.bucket"
	StorageBucketSchemaVersion = 1

	SQLInstanceKind          = "gcp.sql.instance"
	SQLInstanceSchemaVersion = 1

	ContainerClusterKind          = "gcp.container.cluster"
	ContainerClusterSchemaVersion = 1

	DNSManagedZoneKind          = "gcp.dns.managed_zone"
	DNSManagedZoneSchemaVersion = 1
)

type (
	// ComputeNetworkConfiguration is schema version 1. encoding/json
	// ignores unknown fields and zero-fills missing ones.
	ComputeNetworkConfiguration struct {
		AutoCreateSubnetworks bool   `json:"auto_create_subnetworks"`
		RoutingMode           string `json:"routing_mode"`
	}

	// ComputeSubnetworkConfiguration is schema version 1. encoding/json
	// ignores unknown fields and zero-fills missing ones.
	ComputeSubnetworkConfiguration struct {
		Network               string `json:"network"`
		CIDR                  string `json:"cidr"`
		Region                string `json:"region"`
		PrivateIPGoogleAccess bool   `json:"private_ip_google_access"`
	}

	// ComputeFirewallConfiguration is schema version 1. encoding/json
	// ignores unknown fields and zero-fills missing ones.
	ComputeFirewallConfiguration struct {
		Network      string   `json:"network"`
		Direction    string   `json:"direction"`
		Priority     int64    `json:"priority"`
		SourceRanges []string `json:"source_ranges"`
		Allowed      []string `json:"allowed"`
	}

	// ComputeRouteConfiguration is schema version 1. encoding/json
	// ignores unknown fields and zero-fills missing ones.
	ComputeRouteConfiguration struct {
		Network   string `json:"network"`
		DestRange string `json:"dest_range"`
		NextHop   string `json:"next_hop"`
		RouteType string `json:"route_type"`
		Priority  int64  `json:"priority"`
	}

	// ComputeDiskConfiguration is schema version 1. encoding/json
	// ignores unknown fields and zero-fills missing ones.
	ComputeDiskConfiguration struct {
		DiskType string `json:"disk_type"`
		SizeGb   int64  `json:"size_gb"`
		Status   string `json:"status"`
		Zone     string `json:"zone"`
	}

	// ComputeAddressConfiguration is schema version 1. encoding/json
	// ignores unknown fields and zero-fills missing ones.
	ComputeAddressConfiguration struct {
		Address     string `json:"address"`
		AddressType string `json:"address_type"`
		Status      string `json:"status"`
	}

	// ComputeForwardingRuleConfiguration is schema version 1.
	// encoding/json ignores unknown fields and zero-fills missing ones.
	// BackendService is set when the rule points at a backend service.
	// Target is the other pointer, such as a target proxy, which is not
	// itself an inventory kind.
	ComputeForwardingRuleConfiguration struct {
		IPAddress           string `json:"ip_address"`
		IPProtocol          string `json:"ip_protocol"`
		PortRange           string `json:"port_range"`
		LoadBalancingScheme string `json:"load_balancing_scheme"`
		BackendService      string `json:"backend_service"`
		Target              string `json:"target"`
	}

	// ComputeBackendServiceConfiguration is schema version 1.
	// encoding/json ignores unknown fields and zero-fills missing ones.
	ComputeBackendServiceConfiguration struct {
		Protocol            string `json:"protocol"`
		LoadBalancingScheme string `json:"load_balancing_scheme"`
	}

	// StorageBucketConfiguration is schema version 1. encoding/json
	// ignores unknown fields and zero-fills missing ones.
	StorageBucketConfiguration struct {
		Location     string `json:"location"`
		LocationType string `json:"location_type"`
		StorageClass string `json:"storage_class"`
	}

	// SQLInstanceConfiguration is schema version 1. encoding/json
	// ignores unknown fields and zero-fills missing ones.
	SQLInstanceConfiguration struct {
		DatabaseVersion string `json:"database_version"`
		State           string `json:"state"`
		Tier            string `json:"tier"`
		ConnectionName  string `json:"connection_name"`
		PublicIP        string `json:"public_ip"`
	}

	// ContainerClusterConfiguration is schema version 1. encoding/json
	// ignores unknown fields and zero-fills missing ones.
	ContainerClusterConfiguration struct {
		Version         string `json:"version"`
		Status          string `json:"status"`
		Location        string `json:"location"`
		Network         string `json:"network"`
		PrivateEndpoint bool   `json:"private_endpoint"`
	}

	// DNSManagedZoneConfiguration is schema version 1. encoding/json
	// ignores unknown fields and zero-fills missing ones.
	DNSManagedZoneConfiguration struct {
		DNSName    string `json:"dns_name"`
		Visibility string `json:"visibility"`
	}

	// ComputeInstanceConfiguration is schema version 1. encoding/json
	// ignores unknown fields and zero-fills missing ones.
	ComputeInstanceConfiguration struct {
		MachineType string `json:"machine_type"`
		Status      string `json:"status"`
		Zone        string `json:"zone"`
		Network     string `json:"network"`
		Subnetwork  string `json:"subnetwork"`
		PublicIP    string `json:"public_ip"`
		InternalIP  string `json:"internal_ip"`
	}
)

var gcpAssetKinds = []assetKind{
	{
		key:      ComputeInstanceKind,
		provider: coredata.ConnectorProviderGCP,
		list:     gcpAssetLister(ListComputeInstances),
	},
	{
		key:      ComputeNetworkKind,
		provider: coredata.ConnectorProviderGCP,
		list:     gcpAssetLister(ListComputeNetworks),
	},
	{
		key:      ComputeSubnetworkKind,
		provider: coredata.ConnectorProviderGCP,
		list:     gcpAssetLister(ListComputeSubnetworks),
	},
	{
		key:      ComputeFirewallKind,
		provider: coredata.ConnectorProviderGCP,
		list:     gcpAssetLister(ListComputeFirewalls),
	},
	{
		key:      ComputeRouteKind,
		provider: coredata.ConnectorProviderGCP,
		list:     gcpAssetLister(ListComputeRoutes),
	},
	{
		key:      ComputeDiskKind,
		provider: coredata.ConnectorProviderGCP,
		list:     gcpAssetLister(ListComputeDisks),
	},
	{
		key:      ComputeAddressKind,
		provider: coredata.ConnectorProviderGCP,
		list:     gcpAssetLister(ListComputeAddresses),
	},
	{
		key:      ComputeForwardingRuleKind,
		provider: coredata.ConnectorProviderGCP,
		list:     gcpAssetLister(ListComputeForwardingRules),
	},
	{
		key:      ComputeBackendServiceKind,
		provider: coredata.ConnectorProviderGCP,
		list:     gcpAssetLister(ListComputeBackendServices),
	},
	{
		key:      StorageBucketKind,
		provider: coredata.ConnectorProviderGCP,
		list:     gcpAssetLister(ListStorageBuckets),
	},
	{
		key:      SQLInstanceKind,
		provider: coredata.ConnectorProviderGCP,
		list:     gcpAssetLister(ListSQLInstances),
	},
	{
		key:      ContainerClusterKind,
		provider: coredata.ConnectorProviderGCP,
		list:     gcpAssetLister(ListContainerClusters),
	},
	{
		key:      DNSManagedZoneKind,
		provider: coredata.ConnectorProviderGCP,
		list:     gcpAssetLister(ListDNSManagedZones),
	},
}
