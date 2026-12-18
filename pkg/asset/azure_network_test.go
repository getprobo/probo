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
	"encoding/json"
	"testing"

	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/network/armnetwork/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	azure "go.probo.inc/probo/pkg/cloud/azure"
)

func TestMapAzureVirtualNetwork_UsesNetworkFields(t *testing.T) {
	t.Parallel()

	id := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Network/virtualNetworks/hub"
	state := armnetwork.ProvisioningStateSucceeded
	observed, err := mapVirtualNetwork(&armnetwork.VirtualNetwork{
		ID:       &id,
		Name:     new("hub"),
		Location: new("westeurope"),
		Properties: &armnetwork.VirtualNetworkPropertiesFormat{
			AddressSpace: &armnetwork.AddressSpace{
				AddressPrefixes: []*string{nil, new("10.0.0.0/16")},
			},
			ProvisioningState: &state,
			Subnets: []*armnetwork.Subnet{{
				ID:   new(id + "/subnets/app"),
				Name: new("app"),
			}},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, id, observed.ExternalID)
	assert.Equal(t, "hub", observed.Name)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "westeurope", *observed.Region)
	assert.Equal(t, VirtualNetworkSchemaVersion, observed.SchemaVersion)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"address_prefixes": ["10.0.0.0/16"],
		"provisioning_state": "Succeeded",
		"resource_group": "app"
	}`, string(raw))
	assert.NotContains(t, string(raw), "subnet")
}

func TestMapAzureVirtualNetwork_FillsAbsentPrefixes(t *testing.T) {
	t.Parallel()

	id := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Network/virtualNetworks/hub"
	observed, err := mapVirtualNetwork(&armnetwork.VirtualNetwork{
		ID:       &id,
		Name:     new("hub"),
		Location: new("westeurope"),
	})
	require.NoError(t, err)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"address_prefixes": [],
		"provisioning_state": "",
		"resource_group": "app"
	}`, string(raw))
}

func TestMapAzureVirtualNetwork_RejectsMissingID(t *testing.T) {
	t.Parallel()

	_, err := mapVirtualNetwork(nil)
	require.ErrorContains(t, err, "missing resource id")

	_, err = mapVirtualNetwork(&armnetwork.VirtualNetwork{})
	require.ErrorContains(t, err, "missing resource id")
}

func TestMapAzureSubnet_UsesSubnetFields(t *testing.T) {
	t.Parallel()

	parentID := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Network/virtualNetworks/hub"
	id := parentID + "/subnets/app"
	nsg := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Network/networkSecurityGroups/web"
	state := armnetwork.ProvisioningStateSucceeded
	observed, err := mapSubnet(parentID, &armnetwork.Subnet{
		ID:   &id,
		Name: new("app"),
		Properties: &armnetwork.SubnetPropertiesFormat{
			AddressPrefix:     new("10.1.0.0/24"),
			AddressPrefixes:   []*string{nil, new("10.0.1.0/24"), new("10.0.2.0/24")},
			ProvisioningState: &state,
			NetworkSecurityGroup: &armnetwork.SecurityGroup{
				ID: &nsg,
			},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, id, observed.ExternalID)
	assert.Equal(t, "app", observed.Name)
	assert.Nil(t, observed.Region)
	assert.Equal(t, SubnetSchemaVersion, observed.SchemaVersion)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"virtual_network_id": "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Network/virtualNetworks/hub",
		"address_prefixes": ["10.0.1.0/24", "10.0.2.0/24"],
		"provisioning_state": "Succeeded",
		"network_security_group_id": "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Network/networkSecurityGroups/web",
		"resource_group": "app"
	}`, string(raw))
}

func TestMapAzureSubnet_UsesSingularPrefix(t *testing.T) {
	t.Parallel()

	parentID := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Network/virtualNetworks/hub"
	id := parentID + "/subnets/app"
	observed, err := mapSubnet(parentID, &armnetwork.Subnet{
		ID:   &id,
		Name: new("app"),
		Properties: &armnetwork.SubnetPropertiesFormat{
			AddressPrefix:   new("10.1.0.0/24"),
			AddressPrefixes: []*string{nil},
		},
	})
	require.NoError(t, err)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"virtual_network_id": "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Network/virtualNetworks/hub",
		"address_prefixes": ["10.1.0.0/24"],
		"provisioning_state": "",
		"network_security_group_id": "",
		"resource_group": "app"
	}`, string(raw))
}

func TestMapAzureSubnet_FillsAbsentFields(t *testing.T) {
	t.Parallel()

	parentID := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Network/virtualNetworks/hub"
	id := parentID + "/subnets/app"
	observed, err := mapSubnet(parentID, &armnetwork.Subnet{ID: &id, Name: new("app")})
	require.NoError(t, err)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"virtual_network_id": "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Network/virtualNetworks/hub",
		"address_prefixes": [],
		"provisioning_state": "",
		"network_security_group_id": "",
		"resource_group": "app"
	}`, string(raw))
}

func TestMapAzureSubnet_RejectsMissingID(t *testing.T) {
	t.Parallel()

	_, err := mapSubnet("parent", nil)
	require.ErrorContains(t, err, "missing resource id")

	_, err = mapSubnet("parent", &armnetwork.Subnet{})
	require.ErrorContains(t, err, "missing resource id")
}

func TestListVirtualNetworks_RejectsMissingSubscription(t *testing.T) {
	t.Parallel()

	_, err := ListVirtualNetworks(t.Context(), nil)
	require.ErrorContains(t, err, "cannot list virtual networks: missing subscription")

	_, err = ListVirtualNetworks(t.Context(), azure.NewSessionFromToken("", "token"))
	require.ErrorContains(t, err, "cannot list virtual networks: missing subscription")
}

func TestMapAzureNetworkSecurityGroup_CountsCustomRules(t *testing.T) {
	t.Parallel()

	id := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Network/networkSecurityGroups/web"
	state := armnetwork.ProvisioningStateSucceeded
	observed, err := mapNetworkSecurityGroup(&armnetwork.SecurityGroup{
		ID:       &id,
		Name:     new("web"),
		Location: new("westeurope"),
		Properties: &armnetwork.SecurityGroupPropertiesFormat{
			ProvisioningState: &state,
			SecurityRules: []*armnetwork.SecurityRule{
				{Name: new("allow-https")},
				nil,
				{Name: new("allow-ssh")},
			},
			DefaultSecurityRules: []*armnetwork.SecurityRule{
				{Name: new("AllowVnetInBound")},
			},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, id, observed.ExternalID)
	assert.Equal(t, "web", observed.Name)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "westeurope", *observed.Region)
	assert.Equal(t, NetworkSecurityGroupSchemaVersion, observed.SchemaVersion)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"security_rule_count": 2,
		"provisioning_state": "Succeeded",
		"resource_group": "app"
	}`, string(raw))
	assert.NotContains(t, string(raw), "allow-https")
	assert.NotContains(t, string(raw), "AllowVnetInBound")
}

func TestMapAzureNetworkSecurityGroup_CountsZeroRules(t *testing.T) {
	t.Parallel()

	id := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Network/networkSecurityGroups/web"
	observed, err := mapNetworkSecurityGroup(&armnetwork.SecurityGroup{
		ID:   &id,
		Name: new("web"),
		Properties: &armnetwork.SecurityGroupPropertiesFormat{
			SecurityRules:        []*armnetwork.SecurityRule{nil},
			DefaultSecurityRules: []*armnetwork.SecurityRule{{Name: new("AllowVnetInBound")}},
		},
	})
	require.NoError(t, err)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"security_rule_count": 0,
		"provisioning_state": "",
		"resource_group": "app"
	}`, string(raw))
}

func TestMapAzureNetworkSecurityGroup_RejectsMissingID(t *testing.T) {
	t.Parallel()

	_, err := mapNetworkSecurityGroup(nil)
	require.ErrorContains(t, err, "missing resource id")

	_, err = mapNetworkSecurityGroup(&armnetwork.SecurityGroup{})
	require.ErrorContains(t, err, "missing resource id")
}

func TestMapAzurePublicIP_UsesAddressFields(t *testing.T) {
	t.Parallel()

	id := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Network/publicIPAddresses/web"
	state := armnetwork.ProvisioningStateSucceeded
	method := armnetwork.IPAllocationMethodStatic
	version := armnetwork.IPVersionIPv4
	sku := armnetwork.PublicIPAddressSKUNameStandard
	observed, err := mapPublicIPAddress(&armnetwork.PublicIPAddress{
		ID:       &id,
		Name:     new("web"),
		Location: new("westeurope"),
		SKU:      &armnetwork.PublicIPAddressSKU{Name: &sku},
		Properties: &armnetwork.PublicIPAddressPropertiesFormat{
			IPAddress:                new("203.0.113.10"),
			PublicIPAllocationMethod: &method,
			PublicIPAddressVersion:   &version,
			ProvisioningState:        &state,
		},
	})
	require.NoError(t, err)
	assert.Equal(t, id, observed.ExternalID)
	assert.Equal(t, "web", observed.Name)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "westeurope", *observed.Region)
	assert.Equal(t, PublicIPAddressSchemaVersion, observed.SchemaVersion)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"ip_address": "203.0.113.10",
		"allocation_method": "Static",
		"version": "IPv4",
		"sku": "Standard",
		"provisioning_state": "Succeeded",
		"resource_group": "app"
	}`, string(raw))
}

func TestMapAzurePublicIP_LeavesUnassignedAddressEmpty(t *testing.T) {
	t.Parallel()

	id := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Network/publicIPAddresses/web"
	observed, err := mapPublicIPAddress(&armnetwork.PublicIPAddress{
		ID:   &id,
		Name: new("web"),
	})
	require.NoError(t, err)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"ip_address": "",
		"allocation_method": "",
		"version": "",
		"sku": "",
		"provisioning_state": "",
		"resource_group": "app"
	}`, string(raw))
}

func TestMapAzurePublicIP_RejectsMissingID(t *testing.T) {
	t.Parallel()

	_, err := mapPublicIPAddress(nil)
	require.ErrorContains(t, err, "missing resource id")

	_, err = mapPublicIPAddress(&armnetwork.PublicIPAddress{})
	require.ErrorContains(t, err, "missing resource id")
}

func TestListNetworkSecurityGroups_RejectsMissingSubscription(t *testing.T) {
	t.Parallel()

	_, err := ListNetworkSecurityGroups(t.Context(), nil)
	require.ErrorContains(t, err, "cannot list network security groups: missing subscription")

	_, err = ListNetworkSecurityGroups(t.Context(), azure.NewSessionFromToken("", "token"))
	require.ErrorContains(t, err, "cannot list network security groups: missing subscription")
}

func TestListPublicIPAddresses_RejectsMissingSubscription(t *testing.T) {
	t.Parallel()

	_, err := ListPublicIPAddresses(t.Context(), nil)
	require.ErrorContains(t, err, "cannot list public IP addresses: missing subscription")

	_, err = ListPublicIPAddresses(t.Context(), azure.NewSessionFromToken("", "token"))
	require.ErrorContains(t, err, "cannot list public IP addresses: missing subscription")
}

func TestListSubnets_RejectsMissingSubscription(t *testing.T) {
	t.Parallel()

	_, err := ListSubnets(t.Context(), nil)
	require.ErrorContains(t, err, "cannot list subnets: missing subscription")

	_, err = ListSubnets(t.Context(), azure.NewSessionFromToken("", "token"))
	require.ErrorContains(t, err, "cannot list subnets: missing subscription")
}
