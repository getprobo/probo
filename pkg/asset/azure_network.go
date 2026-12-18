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

	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/network/armnetwork/v9"
	azure "go.probo.inc/probo/pkg/cloud/azure"
)

// ListVirtualNetworks lists Microsoft.Network/virtualNetworks in the
// session's subscription. Embedded subnets stay on the network resource
// and are not emitted as their own assets.
func ListVirtualNetworks(ctx context.Context, session *azure.Session) ([]AssetObservation, error) {
	listed, err := listAllVirtualNetworks(ctx, session, "virtual networks")
	if err != nil {
		return nil, err
	}

	return mapAzureList(listed, mapVirtualNetwork)
}

// ListSubnets lists subnets by walking the same virtual-network pager.
// Subnets have no subscription-wide list client of their own.
func ListSubnets(ctx context.Context, session *azure.Session) ([]AssetObservation, error) {
	listed, err := listAllVirtualNetworks(ctx, session, "subnets")
	if err != nil {
		return nil, err
	}

	observations := make([]AssetObservation, 0)

	for _, vnet := range listed {
		if vnet == nil || vnet.Properties == nil {
			continue
		}

		parentID := azureString(vnet.ID)

		for _, subnet := range vnet.Properties.Subnets {
			if subnet == nil {
				continue
			}

			observed, err := mapSubnet(parentID, subnet)
			if err != nil {
				return nil, err
			}

			observations = append(observations, observed)
		}
	}

	return observations, nil
}

func listAllVirtualNetworks(
	ctx context.Context,
	session *azure.Session,
	label string,
) ([]*armnetwork.VirtualNetwork, error) {
	if err := requireAzureSubscription(session, label); err != nil {
		return nil, err
	}

	client, err := armnetwork.NewVirtualNetworksClient(
		session.AccountID(),
		session.TokenCredential(),
		session.ARMClientOptions(),
	)
	if err != nil {
		return nil, fmt.Errorf("cannot list %s: %w", label, err)
	}

	pager := client.NewListAllPager(nil)

	return listAzurePages(
		ctx,
		label,
		pager.More,
		func(ctx context.Context) ([]*armnetwork.VirtualNetwork, error) {
			page, err := pager.NextPage(ctx)
			if err != nil {
				return nil, err
			}

			return page.Value, nil
		},
	)
}

func mapVirtualNetwork(vnet *armnetwork.VirtualNetwork) (AssetObservation, error) {
	if vnet == nil {
		return AssetObservation{}, fmt.Errorf("cannot map virtual network: missing resource id")
	}

	identity, err := azureIdentityFrom(
		azureString(vnet.ID),
		vnet.Name,
		vnet.Location,
		vnet.Tags,
		"virtual network",
	)
	if err != nil {
		return AssetObservation{}, err
	}

	return AssetObservation{
		ExternalID: identity.id,
		Name:       identity.name,
		Region:     identity.region,
		Configuration: VirtualNetworkConfiguration{
			AddressPrefixes:   virtualNetworkPrefixes(vnet),
			ProvisioningState: virtualNetworkState(vnet),
			ResourceGroup:     identity.group,
		},
		SchemaVersion: VirtualNetworkSchemaVersion,
		Tags:          identity.tags,
	}, nil
}

func virtualNetworkPrefixes(vnet *armnetwork.VirtualNetwork) []string {
	if vnet.Properties == nil || vnet.Properties.AddressSpace == nil {
		return []string{}
	}

	return azureStrings(vnet.Properties.AddressSpace.AddressPrefixes)
}

func virtualNetworkState(vnet *armnetwork.VirtualNetwork) string {
	if vnet.Properties == nil {
		return ""
	}

	return azureEnum(vnet.Properties.ProvisioningState)
}

func mapSubnet(parentID string, subnet *armnetwork.Subnet) (AssetObservation, error) {
	if subnet == nil {
		return AssetObservation{}, fmt.Errorf("cannot map subnet: missing resource id")
	}

	identity, err := azureIdentityFrom(azureString(subnet.ID), subnet.Name, nil, nil, "subnet")
	if err != nil {
		return AssetObservation{}, err
	}

	return AssetObservation{
		ExternalID: identity.id,
		Name:       identity.name,
		Region:     identity.region,
		Configuration: SubnetConfiguration{
			VirtualNetworkID:       parentID,
			AddressPrefixes:        subnetPrefixes(subnet),
			ProvisioningState:      subnetState(subnet),
			NetworkSecurityGroupID: subnetNSG(subnet),
			ResourceGroup:          identity.group,
		},
		SchemaVersion: SubnetSchemaVersion,
	}, nil
}

func subnetPrefixes(subnet *armnetwork.Subnet) []string {
	if subnet.Properties == nil {
		return []string{}
	}

	prefixes := azureStrings(subnet.Properties.AddressPrefixes)
	if len(prefixes) > 0 {
		return prefixes
	}

	if subnet.Properties.AddressPrefix != nil && *subnet.Properties.AddressPrefix != "" {
		return []string{*subnet.Properties.AddressPrefix}
	}

	return []string{}
}

func subnetState(subnet *armnetwork.Subnet) string {
	if subnet.Properties == nil {
		return ""
	}

	return azureEnum(subnet.Properties.ProvisioningState)
}

func subnetNSG(subnet *armnetwork.Subnet) string {
	if subnet.Properties == nil || subnet.Properties.NetworkSecurityGroup == nil {
		return ""
	}

	return azureString(subnet.Properties.NetworkSecurityGroup.ID)
}

// ListNetworkSecurityGroups lists Microsoft.Network/networkSecurityGroups.
// The stored configuration counts custom rules and does not copy them.
func ListNetworkSecurityGroups(ctx context.Context, session *azure.Session) ([]AssetObservation, error) {
	if err := requireAzureSubscription(session, "network security groups"); err != nil {
		return nil, err
	}

	client, err := armnetwork.NewSecurityGroupsClient(
		session.AccountID(),
		session.TokenCredential(),
		session.ARMClientOptions(),
	)
	if err != nil {
		return nil, fmt.Errorf("cannot list network security groups: %w", err)
	}

	pager := client.NewListAllPager(nil)
	listed, err := listAzurePages(
		ctx,
		"network security groups",
		pager.More,
		func(ctx context.Context) ([]*armnetwork.SecurityGroup, error) {
			page, err := pager.NextPage(ctx)
			if err != nil {
				return nil, err
			}

			return page.Value, nil
		},
	)
	if err != nil {
		return nil, err
	}

	return mapAzureList(listed, mapNetworkSecurityGroup)
}

// ListPublicIPAddresses lists Microsoft.Network/publicIPAddresses. An
// address that is not assigned yet still becomes an asset.
func ListPublicIPAddresses(ctx context.Context, session *azure.Session) ([]AssetObservation, error) {
	if err := requireAzureSubscription(session, "public IP addresses"); err != nil {
		return nil, err
	}

	client, err := armnetwork.NewPublicIPAddressesClient(
		session.AccountID(),
		session.TokenCredential(),
		session.ARMClientOptions(),
	)
	if err != nil {
		return nil, fmt.Errorf("cannot list public IP addresses: %w", err)
	}

	pager := client.NewListAllPager(nil)
	listed, err := listAzurePages(
		ctx,
		"public IP addresses",
		pager.More,
		func(ctx context.Context) ([]*armnetwork.PublicIPAddress, error) {
			page, err := pager.NextPage(ctx)
			if err != nil {
				return nil, err
			}

			return page.Value, nil
		},
	)
	if err != nil {
		return nil, err
	}

	return mapAzureList(listed, mapPublicIPAddress)
}

func mapNetworkSecurityGroup(group *armnetwork.SecurityGroup) (AssetObservation, error) {
	if group == nil {
		return AssetObservation{}, fmt.Errorf("cannot map network security group: missing resource id")
	}

	identity, err := azureIdentityFrom(
		azureString(group.ID),
		group.Name,
		group.Location,
		group.Tags,
		"network security group",
	)
	if err != nil {
		return AssetObservation{}, err
	}

	return AssetObservation{
		ExternalID: identity.id,
		Name:       identity.name,
		Region:     identity.region,
		Configuration: NetworkSecurityGroupConfiguration{
			SecurityRuleCount: securityRuleCount(group),
			ProvisioningState: networkSecurityGroupState(group),
			ResourceGroup:     identity.group,
		},
		SchemaVersion: NetworkSecurityGroupSchemaVersion,
		Tags:          identity.tags,
	}, nil
}

func securityRuleCount(group *armnetwork.SecurityGroup) int {
	if group.Properties == nil {
		return 0
	}

	count := 0

	for _, rule := range group.Properties.SecurityRules {
		if rule == nil {
			continue
		}

		count++
	}

	return count
}

func networkSecurityGroupState(group *armnetwork.SecurityGroup) string {
	if group.Properties == nil {
		return ""
	}

	return azureEnum(group.Properties.ProvisioningState)
}

func mapPublicIPAddress(ip *armnetwork.PublicIPAddress) (AssetObservation, error) {
	if ip == nil {
		return AssetObservation{}, fmt.Errorf("cannot map public IP address: missing resource id")
	}

	identity, err := azureIdentityFrom(
		azureString(ip.ID),
		ip.Name,
		ip.Location,
		ip.Tags,
		"public IP address",
	)
	if err != nil {
		return AssetObservation{}, err
	}

	return AssetObservation{
		ExternalID: identity.id,
		Name:       identity.name,
		Region:     identity.region,
		Configuration: PublicIPAddressConfiguration{
			IPAddress:         publicIPValue(ip),
			AllocationMethod:  publicIPAllocation(ip),
			Version:           publicIPVersion(ip),
			SKU:               publicIPSKU(ip),
			ProvisioningState: publicIPState(ip),
			ResourceGroup:     identity.group,
		},
		SchemaVersion: PublicIPAddressSchemaVersion,
		Tags:          identity.tags,
	}, nil
}

func publicIPValue(ip *armnetwork.PublicIPAddress) string {
	if ip.Properties == nil {
		return ""
	}

	return azureString(ip.Properties.IPAddress)
}

func publicIPAllocation(ip *armnetwork.PublicIPAddress) string {
	if ip.Properties == nil {
		return ""
	}

	return azureEnum(ip.Properties.PublicIPAllocationMethod)
}

func publicIPVersion(ip *armnetwork.PublicIPAddress) string {
	if ip.Properties == nil {
		return ""
	}

	return azureEnum(ip.Properties.PublicIPAddressVersion)
}

func publicIPState(ip *armnetwork.PublicIPAddress) string {
	if ip.Properties == nil {
		return ""
	}

	return azureEnum(ip.Properties.ProvisioningState)
}

func publicIPSKU(ip *armnetwork.PublicIPAddress) string {
	if ip.SKU == nil {
		return ""
	}

	return azureEnum(ip.SKU.Name)
}
