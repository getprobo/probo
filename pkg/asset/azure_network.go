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

// ListPrivateEndpoints lists Microsoft.Network/privateEndpoints in the subscription.
func ListPrivateEndpoints(ctx context.Context, session *azure.Session) ([]AssetObservation, error) {
	if err := requireAzureSubscription(session, "private endpoints"); err != nil {
		return nil, err
	}

	client, err := armnetwork.NewPrivateEndpointsClient(
		session.AccountID(),
		session.TokenCredential(),
		session.ARMClientOptions(),
	)
	if err != nil {
		return nil, fmt.Errorf("cannot list private endpoints: %w", err)
	}

	pager := client.NewListBySubscriptionPager(nil)

	listed, err := listAzurePages(
		ctx,
		"private endpoints",
		pager.More,
		func(ctx context.Context) ([]*armnetwork.PrivateEndpoint, error) {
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

	return mapAzureList(listed, mapPrivateEndpoint)
}

func mapPrivateEndpoint(endpoint *armnetwork.PrivateEndpoint) (AssetObservation, error) {
	if endpoint == nil {
		return AssetObservation{}, fmt.Errorf("cannot map private endpoint: missing resource id")
	}

	identity, err := azureIdentityFrom(
		azureString(endpoint.ID),
		endpoint.Name,
		endpoint.Location,
		endpoint.Tags,
		"private endpoint",
	)
	if err != nil {
		return AssetObservation{}, err
	}

	config := PrivateEndpointConfiguration{
		ResourceGroup: identity.group,
		Connections:   []PrivateEndpointConnection{},
	}
	if props := endpoint.Properties; props != nil {
		config.ProvisioningState = azureEnum(props.ProvisioningState)
		if props.Subnet != nil {
			config.SubnetID = azureString(props.Subnet.ID)
		}

		config.Connections = appendPrivateConnections(config.Connections, props.PrivateLinkServiceConnections, false)
		config.Connections = appendPrivateConnections(config.Connections, props.ManualPrivateLinkServiceConnections, true)
	}

	return AssetObservation{
		ExternalID:    identity.id,
		Name:          identity.name,
		Region:        identity.region,
		Configuration: config,
		SchemaVersion: PrivateEndpointSchemaVersion,
		Tags:          identity.tags,
	}, nil
}

func appendPrivateConnections(
	dst []PrivateEndpointConnection,
	connections []*armnetwork.PrivateLinkServiceConnection,
	manual bool,
) []PrivateEndpointConnection {
	for _, connection := range connections {
		if connection == nil || connection.Properties == nil {
			continue
		}

		props := connection.Properties

		item := PrivateEndpointConnection{
			ServiceID: azureString(props.PrivateLinkServiceID),
			GroupIDs:  azureStrings(props.GroupIDs),
			Manual:    manual,
		}
		if state := props.PrivateLinkServiceConnectionState; state != nil {
			item.Status = azureString(state.Status)
		}

		dst = append(dst, item)
	}

	return dst
}

// ListNetworkInterfaces lists Microsoft.Network/networkInterfaces in the
// session's subscription. Scale-set interfaces use a different list and
// are not returned here.
func ListNetworkInterfaces(ctx context.Context, session *azure.Session) ([]AssetObservation, error) {
	if err := requireAzureSubscription(session, "network interfaces"); err != nil {
		return nil, err
	}

	client, err := armnetwork.NewInterfacesClient(
		session.AccountID(),
		session.TokenCredential(),
		session.ARMClientOptions(),
	)
	if err != nil {
		return nil, fmt.Errorf("cannot list network interfaces: %w", err)
	}

	pager := client.NewListAllPager(nil)

	listed, err := listAzurePages(
		ctx,
		"network interfaces",
		pager.More,
		func(ctx context.Context) ([]*armnetwork.Interface, error) {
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

	return mapAzureList(listed, mapNetworkInterface)
}

func mapNetworkInterface(nic *armnetwork.Interface) (AssetObservation, error) {
	if nic == nil {
		return AssetObservation{}, fmt.Errorf("cannot map network interface: missing resource id")
	}

	identity, err := azureIdentityFrom(
		azureString(nic.ID),
		nic.Name,
		nic.Location,
		nic.Tags,
		"network interface",
	)
	if err != nil {
		return AssetObservation{}, err
	}

	return AssetObservation{
		ExternalID:    identity.id,
		Name:          identity.name,
		Region:        identity.region,
		Configuration: networkInterfaceConfiguration(nic, identity.group),
		SchemaVersion: NetworkInterfaceSchemaVersion,
		Tags:          identity.tags,
	}, nil
}

func networkInterfaceConfiguration(nic *armnetwork.Interface, group string) NetworkInterfaceConfiguration {
	return NetworkInterfaceConfiguration{
		ProvisioningState:      networkInterfaceState(nic),
		MacAddress:             networkInterfaceMAC(nic),
		VirtualMachineID:       networkInterfaceVM(nic),
		NetworkSecurityGroupID: networkInterfaceNSG(nic),
		PrivateIPAddresses:     networkInterfacePrivateIPs(nic),
		ResourceGroup:          group,
	}
}

func networkInterfaceState(nic *armnetwork.Interface) string {
	if nic.Properties == nil {
		return ""
	}

	return azureEnum(nic.Properties.ProvisioningState)
}

func networkInterfaceMAC(nic *armnetwork.Interface) string {
	if nic.Properties == nil {
		return ""
	}

	return azureString(nic.Properties.MacAddress)
}

func networkInterfaceVM(nic *armnetwork.Interface) string {
	if nic.Properties == nil || nic.Properties.VirtualMachine == nil {
		return ""
	}

	return azureString(nic.Properties.VirtualMachine.ID)
}

func networkInterfaceNSG(nic *armnetwork.Interface) string {
	if nic.Properties == nil || nic.Properties.NetworkSecurityGroup == nil {
		return ""
	}

	return azureString(nic.Properties.NetworkSecurityGroup.ID)
}

func networkInterfacePrivateIPs(nic *armnetwork.Interface) []string {
	ips := make([]string, 0)
	if nic.Properties == nil {
		return ips
	}

	for _, config := range nic.Properties.IPConfigurations {
		if config == nil || config.Properties == nil {
			continue
		}

		ip := azureString(config.Properties.PrivateIPAddress)
		if ip == "" {
			continue
		}

		ips = append(ips, ip)
	}

	return ips
}

// ListAzureLoadBalancers lists Microsoft.Network/loadBalancers. Backend
// pools stay on the load balancer resource and are not emitted here.
func ListAzureLoadBalancers(ctx context.Context, session *azure.Session) ([]AssetObservation, error) {
	listed, err := listAllLoadBalancers(ctx, session, "load balancers")
	if err != nil {
		return nil, err
	}

	return mapAzureList(listed, mapAzureLoadBalancer)
}

// ListBackendAddressPools lists pools by walking the same load-balancer
// pager. Pools have no subscription-wide list client of their own.
func ListBackendAddressPools(ctx context.Context, session *azure.Session) ([]AssetObservation, error) {
	listed, err := listAllLoadBalancers(ctx, session, "backend address pools")
	if err != nil {
		return nil, err
	}

	observations := make([]AssetObservation, 0)

	for _, lb := range listed {
		if lb == nil || lb.Properties == nil {
			continue
		}

		parentID := azureString(lb.ID)

		for _, pool := range lb.Properties.BackendAddressPools {
			if pool == nil {
				continue
			}

			observed, err := mapBackendAddressPool(parentID, pool)
			if err != nil {
				return nil, err
			}

			observations = append(observations, observed)
		}
	}

	return observations, nil
}

func listAllLoadBalancers(
	ctx context.Context,
	session *azure.Session,
	label string,
) ([]*armnetwork.LoadBalancer, error) {
	if err := requireAzureSubscription(session, label); err != nil {
		return nil, err
	}

	client, err := armnetwork.NewLoadBalancersClient(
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
		func(ctx context.Context) ([]*armnetwork.LoadBalancer, error) {
			page, err := pager.NextPage(ctx)
			if err != nil {
				return nil, err
			}

			return page.Value, nil
		},
	)
}

func mapAzureLoadBalancer(lb *armnetwork.LoadBalancer) (AssetObservation, error) {
	if lb == nil {
		return AssetObservation{}, fmt.Errorf("cannot map load balancer: missing resource id")
	}

	identity, err := azureIdentityFrom(
		azureString(lb.ID),
		lb.Name,
		lb.Location,
		lb.Tags,
		"load balancer",
	)
	if err != nil {
		return AssetObservation{}, err
	}

	return AssetObservation{
		ExternalID: identity.id,
		Name:       identity.name,
		Region:     identity.region,
		Configuration: AzureLoadBalancerConfiguration{
			SKU:               azureLoadBalancerSKU(lb),
			ProvisioningState: azureLoadBalancerState(lb),
			ResourceGroup:     identity.group,
		},
		SchemaVersion: AzureLoadBalancerSchemaVersion,
		Tags:          identity.tags,
	}, nil
}

func azureLoadBalancerSKU(lb *armnetwork.LoadBalancer) string {
	if lb.SKU == nil {
		return ""
	}

	return azureEnum(lb.SKU.Name)
}

func azureLoadBalancerState(lb *armnetwork.LoadBalancer) string {
	if lb.Properties == nil {
		return ""
	}

	return azureEnum(lb.Properties.ProvisioningState)
}

func mapBackendAddressPool(parentID string, pool *armnetwork.BackendAddressPool) (AssetObservation, error) {
	if pool == nil {
		return AssetObservation{}, fmt.Errorf("cannot map backend address pool: missing resource id")
	}

	identity, err := azureIdentityFrom(
		azureString(pool.ID),
		pool.Name,
		backendPoolLocation(pool),
		nil,
		"backend address pool",
	)
	if err != nil {
		return AssetObservation{}, err
	}

	return AssetObservation{
		ExternalID: identity.id,
		Name:       identity.name,
		Region:     identity.region,
		Configuration: BackendAddressPoolConfiguration{
			LoadBalancerID:      parentID,
			ProvisioningState:   backendPoolState(pool),
			BackendAddressCount: backendAddressCount(pool),
			ResourceGroup:       identity.group,
		},
		SchemaVersion: BackendAddressPoolSchemaVersion,
	}, nil
}

func backendPoolLocation(pool *armnetwork.BackendAddressPool) *string {
	if pool.Properties == nil {
		return nil
	}

	return pool.Properties.Location
}

func backendPoolState(pool *armnetwork.BackendAddressPool) string {
	if pool.Properties == nil {
		return ""
	}

	return azureEnum(pool.Properties.ProvisioningState)
}

func backendAddressCount(pool *armnetwork.BackendAddressPool) int {
	if pool.Properties == nil {
		return 0
	}

	count := 0

	for _, address := range pool.Properties.LoadBalancerBackendAddresses {
		if address == nil {
			continue
		}

		count++
	}

	for _, ip := range pool.Properties.BackendIPConfigurations {
		if ip == nil {
			continue
		}

		count++
	}

	return count
}
