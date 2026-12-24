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

func TestMapAzureNetworkInterface_UsesInterfaceFields(t *testing.T) {
	t.Parallel()

	id := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Network/networkInterfaces/web"
	vm := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Compute/virtualMachines/web"
	nsg := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Network/networkSecurityGroups/web"
	state := armnetwork.ProvisioningStateSucceeded
	mac := "00-0D-3A-1B-2C-3D"
	primary := "10.0.0.4"
	observed, err := mapNetworkInterface(&armnetwork.Interface{
		ID:       &id,
		Name:     new("web"),
		Location: new("westeurope"),
		Properties: &armnetwork.InterfacePropertiesFormat{
			ProvisioningState:    &state,
			MacAddress:           &mac,
			VirtualMachine:       &armnetwork.SubResource{ID: &vm},
			NetworkSecurityGroup: &armnetwork.SecurityGroup{ID: &nsg},
			IPConfigurations: []*armnetwork.InterfaceIPConfiguration{
				nil,
				{Properties: nil},
				{Properties: &armnetwork.InterfaceIPConfigurationPropertiesFormat{PrivateIPAddress: new("")}},
				{Properties: &armnetwork.InterfaceIPConfigurationPropertiesFormat{PrivateIPAddress: &primary}},
			},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, id, observed.ExternalID)
	assert.Equal(t, "web", observed.Name)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "westeurope", *observed.Region)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"provisioning_state": "Succeeded",
		"mac_address": "00-0D-3A-1B-2C-3D",
		"virtual_machine_id": "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Compute/virtualMachines/web",
		"network_security_group_id": "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Network/networkSecurityGroups/web",
		"private_ip_addresses": ["10.0.0.4"],
		"resource_group": "app"
	}`, string(raw))
}

func TestMapAzureNetworkInterface_FillsAbsentFields(t *testing.T) {
	t.Parallel()

	id := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Network/networkInterfaces/web"
	observed, err := mapNetworkInterface(&armnetwork.Interface{ID: &id, Name: new("web")})
	require.NoError(t, err)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"provisioning_state": "",
		"mac_address": "",
		"virtual_machine_id": "",
		"network_security_group_id": "",
		"private_ip_addresses": [],
		"resource_group": "app"
	}`, string(raw))
}

func TestMapAzureNetworkInterface_RejectsMissingID(t *testing.T) {
	t.Parallel()

	_, err := mapNetworkInterface(nil)
	require.ErrorContains(t, err, "missing resource id")

	_, err = mapNetworkInterface(&armnetwork.Interface{})
	require.ErrorContains(t, err, "missing resource id")
}

func TestListNetworkInterfaces_RejectsMissingSubscription(t *testing.T) {
	t.Parallel()

	_, err := ListNetworkInterfaces(t.Context(), nil)
	require.ErrorContains(t, err, "cannot list network interfaces: missing subscription")

	_, err = ListNetworkInterfaces(t.Context(), azure.NewSessionFromToken("", "token"))
	require.ErrorContains(t, err, "cannot list network interfaces: missing subscription")
}

func TestMapAzureLoadBalancer_UsesBalancerFields(t *testing.T) {
	t.Parallel()

	id := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Network/loadBalancers/web"
	sku := armnetwork.LoadBalancerSKUNameStandard
	state := armnetwork.ProvisioningStateSucceeded
	observed, err := mapAzureLoadBalancer(&armnetwork.LoadBalancer{
		ID:       &id,
		Name:     new("web"),
		Location: new("westeurope"),
		SKU:      &armnetwork.LoadBalancerSKU{Name: &sku},
		Properties: &armnetwork.LoadBalancerPropertiesFormat{
			ProvisioningState: &state,
		},
	})
	require.NoError(t, err)
	assert.Equal(t, id, observed.ExternalID)
	assert.Equal(t, AzureLoadBalancerSchemaVersion, observed.SchemaVersion)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"sku": "Standard",
		"provisioning_state": "Succeeded",
		"resource_group": "app"
	}`, string(raw))
}

func TestMapAzureLoadBalancer_FillsAbsentFields(t *testing.T) {
	t.Parallel()

	id := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Network/loadBalancers/web"
	observed, err := mapAzureLoadBalancer(&armnetwork.LoadBalancer{ID: &id, Name: new("web")})
	require.NoError(t, err)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"sku": "",
		"provisioning_state": "",
		"resource_group": "app"
	}`, string(raw))
}

func TestMapAzureLoadBalancer_RejectsMissingID(t *testing.T) {
	t.Parallel()

	_, err := mapAzureLoadBalancer(nil)
	require.ErrorContains(t, err, "missing resource id")
}

func TestMapAzureBackendAddressPool_UsesPoolFields(t *testing.T) {
	t.Parallel()

	parent := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Network/loadBalancers/web"
	id := parent + "/backendAddressPools/app"
	state := armnetwork.ProvisioningStateSucceeded
	location := "westeurope"
	observed, err := mapBackendAddressPool(parent, &armnetwork.BackendAddressPool{
		ID:   &id,
		Name: new("app"),
		Properties: &armnetwork.BackendAddressPoolPropertiesFormat{
			ProvisioningState: &state,
			Location:          &location,
			LoadBalancerBackendAddresses: []*armnetwork.LoadBalancerBackendAddress{
				nil,
				{Name: new("a")},
			},
			BackendIPConfigurations: []*armnetwork.InterfaceIPConfiguration{
				nil,
				{ID: new(parent + "/ip")},
			},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, id, observed.ExternalID)
	assert.Equal(t, "app", observed.Name)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "westeurope", *observed.Region)
	assert.Equal(t, BackendAddressPoolSchemaVersion, observed.SchemaVersion)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"load_balancer_id": "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Network/loadBalancers/web",
		"provisioning_state": "Succeeded",
		"backend_address_count": 2,
		"resource_group": "app"
	}`, string(raw))
}

func TestMapAzureBackendAddressPool_OmitsParentLocation(t *testing.T) {
	t.Parallel()

	parent := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Network/loadBalancers/web"
	id := parent + "/backendAddressPools/app"
	observed, err := mapBackendAddressPool(parent, &armnetwork.BackendAddressPool{
		ID:   &id,
		Name: new("app"),
	})
	require.NoError(t, err)
	assert.Nil(t, observed.Region)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"load_balancer_id": "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Network/loadBalancers/web",
		"provisioning_state": "",
		"backend_address_count": 0,
		"resource_group": "app"
	}`, string(raw))
}

func TestMapAzureBackendAddressPool_RejectsMissingID(t *testing.T) {
	t.Parallel()

	_, err := mapBackendAddressPool("lb", nil)
	require.ErrorContains(t, err, "missing resource id")

	_, err = mapBackendAddressPool("lb", &armnetwork.BackendAddressPool{})
	require.ErrorContains(t, err, "missing resource id")
}

func TestListLoadBalancers_RejectsMissingSubscription(t *testing.T) {
	t.Parallel()

	_, err := ListAzureLoadBalancers(t.Context(), nil)
	require.ErrorContains(t, err, "cannot list load balancers: missing subscription")

	_, err = ListAzureLoadBalancers(t.Context(), azure.NewSessionFromToken("", "token"))
	require.ErrorContains(t, err, "cannot list load balancers: missing subscription")
}

func TestListBackendAddressPools_RejectsMissingSubscription(t *testing.T) {
	t.Parallel()

	_, err := ListBackendAddressPools(t.Context(), nil)
	require.ErrorContains(t, err, "cannot list backend address pools: missing subscription")

	_, err = ListBackendAddressPools(t.Context(), azure.NewSessionFromToken("", "token"))
	require.ErrorContains(t, err, "cannot list backend address pools: missing subscription")
}

func TestMapPrivateEndpoint_TracksAutomaticAndManualConnections(t *testing.T) {
	t.Parallel()

	id := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Network/privateEndpoints/storage"
	observed, err := mapPrivateEndpoint(&armnetwork.PrivateEndpoint{
		ID:       &id,
		Location: new("westeurope"),
		Tags:     map[string]*string{"env": new("dev")},
		Properties: &armnetwork.PrivateEndpointProperties{
			ProvisioningState: new(armnetwork.ProvisioningStateSucceeded),
			Subnet:            &armnetwork.Subnet{ID: new("subnet-id")},
			PrivateLinkServiceConnections: []*armnetwork.PrivateLinkServiceConnection{
				nil,
				{Properties: &armnetwork.PrivateLinkServiceConnectionProperties{
					PrivateLinkServiceID: new("storage-id"),
					GroupIDs:             []*string{nil, new("blob")},
					PrivateLinkServiceConnectionState: &armnetwork.PrivateLinkServiceConnectionState{
						Status:      new("Approved"),
						Description: new("omit this approval message"),
					},
				}},
			},
			ManualPrivateLinkServiceConnections: []*armnetwork.PrivateLinkServiceConnection{
				{},
				{Properties: &armnetwork.PrivateLinkServiceConnectionProperties{
					PrivateLinkServiceID: new("other-id"),
					RequestMessage:       new("omit this request"),
				}},
			},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, id, observed.ExternalID)
	assert.Equal(t, "storage", observed.Name)
	assert.Equal(t, new("westeurope"), observed.Region)
	assert.Equal(t, PrivateEndpointSchemaVersion, observed.SchemaVersion)
	assert.Len(t, observed.Tags, 1)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"provisioning_state": "Succeeded",
		"subnet_id": "subnet-id",
		"connections": [
			{"service_id": "storage-id", "group_ids": ["blob"], "status": "Approved", "manual": false},
			{"service_id": "other-id", "group_ids": [], "status": "", "manual": true}
		],
		"resource_group": "app"
	}`, string(raw))
}

func TestMapPrivateEndpoint_FillsAbsentProperties(t *testing.T) {
	t.Parallel()

	id := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Network/privateEndpoints/storage"
	observed, err := mapPrivateEndpoint(&armnetwork.PrivateEndpoint{ID: &id})
	require.NoError(t, err)
	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"provisioning_state": "",
		"subnet_id": "",
		"connections": [],
		"resource_group": "app"
	}`, string(raw))
}

func TestMapPrivateEndpoint_RejectsMissingID(t *testing.T) {
	t.Parallel()

	_, err := mapPrivateEndpoint(nil)
	require.ErrorContains(t, err, "missing resource id")
	_, err = mapPrivateEndpoint(&armnetwork.PrivateEndpoint{})
	require.ErrorContains(t, err, "missing resource id")
}

func TestListPrivateEndpoints_RejectsMissingSubscription(t *testing.T) {
	t.Parallel()

	_, err := ListPrivateEndpoints(t.Context(), nil)
	require.ErrorContains(t, err, "cannot list private endpoints: missing subscription")
	_, err = ListPrivateEndpoints(t.Context(), azure.NewSessionFromToken("", "token"))
	require.ErrorContains(t, err, "cannot list private endpoints: missing subscription")
}
