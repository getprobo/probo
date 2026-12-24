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

	NetworkInterfaceKind          = "azure.network.network_interface"
	NetworkInterfaceSchemaVersion = 1

	PrivateEndpointKind          = "azure.network.private_endpoint"
	PrivateEndpointSchemaVersion = 1

	ManagedDiskKind          = "azure.compute.disk"
	ManagedDiskSchemaVersion = 1

	StorageAccountKind          = "azure.storage.storage_account"
	StorageAccountSchemaVersion = 1

	SQLServerKind          = "azure.sql.server"
	SQLServerSchemaVersion = 1

	ManagedClusterKind          = "azure.containerservice.managed_cluster"
	ManagedClusterSchemaVersion = 1

	DNSZoneKind          = "azure.network.dns_zone"
	DNSZoneSchemaVersion = 1

	AzureLoadBalancerKind          = "azure.network.load_balancer"
	AzureLoadBalancerSchemaVersion = 1

	BackendAddressPoolKind          = "azure.network.backend_address_pool"
	BackendAddressPoolSchemaVersion = 1

	PostgreSQLFlexibleServerKind          = "azure.dbforpostgresql.flexible_server"
	PostgreSQLFlexibleServerSchemaVersion = 1

	KeyVaultKind          = "azure.keyvault.vault"
	KeyVaultSchemaVersion = 1

	RedisCacheKind          = "azure.cache.redis"
	RedisCacheSchemaVersion = 1

	RedisEnterpriseClusterKind          = "azure.cache.redis_enterprise"
	RedisEnterpriseClusterSchemaVersion = 1
)

type (
	// PrivateEndpointConfiguration is schema version 1. Connection state
	// is useful for inventory, but request and approval messages are not.
	PrivateEndpointConfiguration struct {
		ProvisioningState string                      `json:"provisioning_state"`
		SubnetID          string                      `json:"subnet_id"`
		Connections       []PrivateEndpointConnection `json:"connections"`
		ResourceGroup     string                      `json:"resource_group"`
	}

	PrivateEndpointConnection struct {
		ServiceID string   `json:"service_id"`
		GroupIDs  []string `json:"group_ids"`
		Status    string   `json:"status"`
		Manual    bool     `json:"manual"`
	}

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

	// NetworkInterfaceConfiguration is schema version 1. encoding/json
	// ignores unknown fields and zero-fills missing ones.
	NetworkInterfaceConfiguration struct {
		ProvisioningState      string   `json:"provisioning_state"`
		MacAddress             string   `json:"mac_address"`
		VirtualMachineID       string   `json:"virtual_machine_id"`
		NetworkSecurityGroupID string   `json:"network_security_group_id"`
		PrivateIPAddresses     []string `json:"private_ip_addresses"`
		ResourceGroup          string   `json:"resource_group"`
	}

	// ManagedDiskConfiguration is schema version 1. encoding/json ignores
	// unknown fields and zero-fills missing ones.
	ManagedDiskConfiguration struct {
		SKU           string `json:"sku"`
		SizeGB        int64  `json:"size_gb"`
		DiskState     string `json:"disk_state"`
		OSType        string `json:"os_type"`
		ResourceGroup string `json:"resource_group"`
	}

	// StorageAccountConfiguration is schema version 1. encoding/json ignores
	// unknown fields and zero-fills missing ones.
	StorageAccountConfiguration struct {
		Kind              string `json:"kind"`
		SKU               string `json:"sku"`
		AccessTier        string `json:"access_tier"`
		ProvisioningState string `json:"provisioning_state"`
		ResourceGroup     string `json:"resource_group"`
	}

	// SQLServerConfiguration is schema version 1. encoding/json ignores
	// unknown fields and zero-fills missing ones.
	SQLServerConfiguration struct {
		Version                  string `json:"version"`
		State                    string `json:"state"`
		FullyQualifiedDomainName string `json:"fully_qualified_domain_name"`
		PublicNetworkAccess      string `json:"public_network_access"`
		ResourceGroup            string `json:"resource_group"`
	}

	// ManagedClusterConfiguration is schema version 1. encoding/json ignores
	// unknown fields and zero-fills missing ones.
	ManagedClusterConfiguration struct {
		KubernetesVersion string `json:"kubernetes_version"`
		ProvisioningState string `json:"provisioning_state"`
		FQDN              string `json:"fqdn"`
		NetworkPlugin     string `json:"network_plugin"`
		PrivateCluster    bool   `json:"private_cluster"`
		ResourceGroup     string `json:"resource_group"`
	}

	// DNSZoneConfiguration is schema version 1. encoding/json ignores unknown
	// fields and zero-fills missing ones.
	DNSZoneConfiguration struct {
		ZoneType           string   `json:"zone_type"`
		NameServers        []string `json:"name_servers"`
		NumberOfRecordSets int64    `json:"number_of_record_sets"`
		ResourceGroup      string   `json:"resource_group"`
	}

	// AzureLoadBalancerConfiguration is schema version 1. encoding/json
	// ignores unknown fields and zero-fills missing ones.
	AzureLoadBalancerConfiguration struct {
		SKU               string `json:"sku"`
		ProvisioningState string `json:"provisioning_state"`
		ResourceGroup     string `json:"resource_group"`
	}

	// BackendAddressPoolConfiguration is schema version 1. encoding/json
	// ignores unknown fields and zero-fills missing ones.
	BackendAddressPoolConfiguration struct {
		LoadBalancerID      string `json:"load_balancer_id"`
		ProvisioningState   string `json:"provisioning_state"`
		BackendAddressCount int    `json:"backend_address_count"`
		ResourceGroup       string `json:"resource_group"`
	}

	// PostgreSQLFlexibleServerConfiguration is schema version 1. Administrator
	// credentials and connection details beyond the server name stay out.
	PostgreSQLFlexibleServerConfiguration struct {
		Version                  string `json:"version"`
		State                    string `json:"state"`
		SKU                      string `json:"sku"`
		FullyQualifiedDomainName string `json:"fully_qualified_domain_name"`
		StorageSizeGB            int64  `json:"storage_size_gb"`
		PublicNetworkAccess      string `json:"public_network_access"`
		BackupRetentionDays      int64  `json:"backup_retention_days"`
		HighAvailabilityMode     string `json:"high_availability_mode"`
		ResourceGroup            string `json:"resource_group"`
	}

	// KeyVaultConfiguration is schema version 1. An omitted protection flag
	// remains unknown so it can be distinguished from an explicit false.
	KeyVaultConfiguration struct {
		SKU                      string `json:"sku"`
		ProvisioningState        string `json:"provisioning_state"`
		PublicNetworkAccess      string `json:"public_network_access"`
		RBACAuthorizationEnabled *bool  `json:"rbac_authorization_enabled"`
		SoftDeleteEnabled        *bool  `json:"soft_delete_enabled"`
		PurgeProtectionEnabled   *bool  `json:"purge_protection_enabled"`
		ResourceGroup            string `json:"resource_group"`
	}

	// RedisCacheConfiguration is schema version 1. Access keys and Redis
	// configuration, which can include storage connection strings, stay out.
	RedisCacheConfiguration struct {
		SKU                 string `json:"sku"`
		SKUFamily           string `json:"sku_family"`
		SKUCapacity         int64  `json:"sku_capacity"`
		RedisVersion        string `json:"redis_version"`
		HostName            string `json:"host_name"`
		MinimumTLSVersion   string `json:"minimum_tls_version"`
		PublicNetworkAccess string `json:"public_network_access"`
		ProvisioningState   string `json:"provisioning_state"`
		ResourceGroup       string `json:"resource_group"`
	}

	// RedisEnterpriseClusterConfiguration is schema version 1. Managed Redis
	// SKUs encode size in the SKU name and omit capacity.
	RedisEnterpriseClusterConfiguration struct {
		Kind                string `json:"kind"`
		SKU                 string `json:"sku"`
		SKUCapacity         int64  `json:"sku_capacity"`
		RedisVersion        string `json:"redis_version"`
		HostName            string `json:"host_name"`
		HighAvailability    string `json:"high_availability"`
		MinimumTLSVersion   string `json:"minimum_tls_version"`
		PublicNetworkAccess string `json:"public_network_access"`
		ProvisioningState   string `json:"provisioning_state"`
		ResourceGroup       string `json:"resource_group"`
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
	{
		key:      NetworkInterfaceKind,
		provider: coredata.ConnectorProviderAzure,
		list:     azureAssetLister(ListNetworkInterfaces),
	},
	{
		key:      PrivateEndpointKind,
		provider: coredata.ConnectorProviderAzure,
		list:     azureAssetLister(ListPrivateEndpoints),
	},
	{
		key:      ManagedDiskKind,
		provider: coredata.ConnectorProviderAzure,
		list:     azureAssetLister(ListManagedDisks),
	},
	{
		key:      StorageAccountKind,
		provider: coredata.ConnectorProviderAzure,
		list:     azureAssetLister(ListStorageAccounts),
	},
	{
		key:      SQLServerKind,
		provider: coredata.ConnectorProviderAzure,
		list:     azureAssetLister(ListSQLServers),
	},
	{
		key:      ManagedClusterKind,
		provider: coredata.ConnectorProviderAzure,
		list:     azureAssetLister(ListManagedClusters),
	},
	{
		key:      DNSZoneKind,
		provider: coredata.ConnectorProviderAzure,
		list:     azureAssetLister(ListDNSZones),
	},
	{
		key:      AzureLoadBalancerKind,
		provider: coredata.ConnectorProviderAzure,
		list:     azureAssetLister(ListAzureLoadBalancers),
	},
	{
		key:      BackendAddressPoolKind,
		provider: coredata.ConnectorProviderAzure,
		list:     azureAssetLister(ListBackendAddressPools),
	},
	{
		key:      PostgreSQLFlexibleServerKind,
		provider: coredata.ConnectorProviderAzure,
		list:     azureAssetLister(ListPostgreSQLFlexibleServers),
	},
	{
		key:      KeyVaultKind,
		provider: coredata.ConnectorProviderAzure,
		list:     azureAssetLister(ListKeyVaults),
	},
	{
		key:      RedisCacheKind,
		provider: coredata.ConnectorProviderAzure,
		list:     azureAssetLister(ListRedisCaches),
	},
	{
		key:      RedisEnterpriseClusterKind,
		provider: coredata.ConnectorProviderAzure,
		list:     azureAssetLister(ListRedisEnterpriseClusters),
	},
}
