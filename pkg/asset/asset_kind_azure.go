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
	VirtualMachineKind          = "azure.compute.virtual_machine"
	VirtualMachineSchemaVersion = 1

	VirtualNetworkKind          = "azure.network.virtual_network"
	VirtualNetworkSchemaVersion = 1

	SubnetKind          = "azure.network.subnet"
	SubnetSchemaVersion = 1

	NetworkSecurityGroupKind          = "azure.network.network_security_group"
	NetworkSecurityGroupSchemaVersion = 1

	PublicIPAddressKind          = "azure.network.public_ip_address"
	PublicIPAddressSchemaVersion = 1
)

type (
	// VirtualMachineConfiguration is schema version 1. encoding/json
	// ignores unknown fields and zero-fills missing ones.
	VirtualMachineConfiguration struct {
		VMSize              string   `json:"vm_size"`
		ProvisioningState   string   `json:"provisioning_state"`
		OSType              string   `json:"os_type"`
		ResourceGroup       string   `json:"resource_group"`
		NetworkInterfaceIDs []string `json:"network_interface_ids"`
	}

	// VirtualNetworkConfiguration is schema version 1. encoding/json ignores
	// unknown fields and zero-fills missing ones.
	VirtualNetworkConfiguration struct {
		AddressPrefixes   []string `json:"address_prefixes"`
		ProvisioningState string   `json:"provisioning_state"`
		ResourceGroup     string   `json:"resource_group"`
	}

	// SubnetConfiguration is schema version 1. encoding/json ignores unknown
	// fields and zero-fills missing ones.
	SubnetConfiguration struct {
		VirtualNetworkID       string   `json:"virtual_network_id"`
		AddressPrefixes        []string `json:"address_prefixes"`
		ProvisioningState      string   `json:"provisioning_state"`
		NetworkSecurityGroupID string   `json:"network_security_group_id"`
		ResourceGroup          string   `json:"resource_group"`
	}

	// NetworkSecurityGroupConfiguration is schema version 1. encoding/json
	// ignores unknown fields and zero-fills missing ones.
	NetworkSecurityGroupConfiguration struct {
		SecurityRuleCount int    `json:"security_rule_count"`
		ProvisioningState string `json:"provisioning_state"`
		ResourceGroup     string `json:"resource_group"`
	}

	// PublicIPAddressConfiguration is schema version 1. encoding/json ignores
	// unknown fields and zero-fills missing ones.
	PublicIPAddressConfiguration struct {
		IPAddress         string `json:"ip_address"`
		AllocationMethod  string `json:"allocation_method"`
		Version           string `json:"version"`
		SKU               string `json:"sku"`
		ProvisioningState string `json:"provisioning_state"`
		ResourceGroup     string `json:"resource_group"`
	}
)

var azureAssetKinds = []assetKind{
	{
		key:      VirtualMachineKind,
		provider: coredata.ConnectorProviderAzure,
		list:     azureAssetLister(ListVirtualMachines),
	},
	{
		key:      VirtualNetworkKind,
		provider: coredata.ConnectorProviderAzure,
		list:     azureAssetLister(ListVirtualNetworks),
	},
	{
		key:      SubnetKind,
		provider: coredata.ConnectorProviderAzure,
		list:     azureAssetLister(ListSubnets),
	},
	{
		key:      NetworkSecurityGroupKind,
		provider: coredata.ConnectorProviderAzure,
		list:     azureAssetLister(ListNetworkSecurityGroups),
	},
	{
		key:      PublicIPAddressKind,
		provider: coredata.ConnectorProviderAzure,
		list:     azureAssetLister(ListPublicIPAddresses),
	},
}
