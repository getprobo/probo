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

package itam

import (
	"context"

	aws "go.probo.inc/probo/pkg/cloud/aws"
	gcp "go.probo.inc/probo/pkg/cloud/gcp"
	"go.probo.inc/probo/pkg/coredata"
)

const (
	CloudFrontDistributionKind          = "aws.cloudfront.distribution"
	CloudFrontDistributionSchemaVersion = 1

	EC2InstanceKind          = "aws.ec2.instance"
	EC2InstanceSchemaVersion = 1

	RDSDBInstanceKind          = "aws.rds.db_instance"
	RDSDBInstanceSchemaVersion = 1

	RDSDBSnapshotKind          = "aws.rds.db_snapshot"
	RDSDBSnapshotSchemaVersion = 1

	RDSDBSubnetGroupKind          = "aws.rds.db_subnet_group"
	RDSDBSubnetGroupSchemaVersion = 1

	RDSDBParameterGroupKind          = "aws.rds.db_parameter_group"
	RDSDBParameterGroupSchemaVersion = 1

	RDSDBAutomatedBackupKind          = "aws.rds.db_automated_backup"
	RDSDBAutomatedBackupSchemaVersion = 1

	S3BucketKind          = "aws.s3.bucket"
	S3BucketSchemaVersion = 1

	LambdaFunctionKind          = "aws.lambda.function"
	LambdaFunctionSchemaVersion = 1

	LoadBalancerKind          = "aws.elasticloadbalancing.load_balancer"
	LoadBalancerSchemaVersion = 1

	DynamoDBTableKind          = "aws.dynamodb.table"
	DynamoDBTableSchemaVersion = 1

	EKSClusterKind          = "aws.eks.cluster"
	EKSClusterSchemaVersion = 1

	ECSServiceKind          = "aws.ecs.service"
	ECSServiceSchemaVersion = 1

	APIGatewayRestAPIKind          = "aws.apigateway.rest_api"
	APIGatewayRestAPISchemaVersion = 1

	EC2VPCKind          = "aws.ec2.vpc"
	EC2VPCSchemaVersion = 1

	EC2SubnetKind          = "aws.ec2.subnet"
	EC2SubnetSchemaVersion = 1

	EC2NatGatewayKind          = "aws.ec2.nat_gateway"
	EC2NatGatewaySchemaVersion = 1

	EC2InternetGatewayKind          = "aws.ec2.internet_gateway"
	EC2InternetGatewaySchemaVersion = 1

	EC2AddressKind          = "aws.ec2.address"
	EC2AddressSchemaVersion = 1

	EC2TransitGatewayKind          = "aws.ec2.transit_gateway"
	EC2TransitGatewaySchemaVersion = 1

	EC2VPCPeeringConnectionKind          = "aws.ec2.vpc_peering_connection"
	EC2VPCPeeringConnectionSchemaVersion = 1

	EC2VPNConnectionKind          = "aws.ec2.vpn_connection"
	EC2VPNConnectionSchemaVersion = 1

	EC2VPCEndpointKind          = "aws.ec2.vpc_endpoint"
	EC2VPCEndpointSchemaVersion = 1

	EC2SecurityGroupKind          = "aws.ec2.security_group"
	EC2SecurityGroupSchemaVersion = 1

	Route53HostedZoneKind          = "aws.route53.hosted_zone"
	Route53HostedZoneSchemaVersion = 1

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

	// CloudFront's control plane answers in us-east-1.
	cloudFrontRegion = "us-east-1"

	// maxAssetListPages is the same cap as
	// accessreview/drivers.maxPaginationPages. That constant is unexported.
	maxAssetListPages = 500
)

type (
	// CloudFrontDistributionConfiguration is schema version 1. encoding/json
	// ignores unknown fields and zero-fills missing ones.
	CloudFrontDistributionConfiguration struct {
		DomainName         string `json:"domain_name"`
		Enabled            bool   `json:"enabled"`
		Status             string `json:"status"`
		PriceClass         string `json:"price_class"`
		DefaultCertificate bool   `json:"default_certificate"`
	}

	// EC2InstanceConfiguration is schema version 1. encoding/json ignores
	// unknown fields and zero-fills missing ones.
	EC2InstanceConfiguration struct {
		InstanceType          string   `json:"instance_type"`
		State                 string   `json:"state"`
		VpcID                 string   `json:"vpc_id"`
		SubnetID              string   `json:"subnet_id"`
		PublicIP              string   `json:"public_ip"`
		ImageID               string   `json:"image_id"`
		IAMInstanceProfileARN string   `json:"iam_instance_profile_arn"`
		SecurityGroupIDs      []string `json:"security_group_ids"`
	}

	// RDSDBInstanceConfiguration is schema version 1. encoding/json ignores
	// unknown fields and zero-fills missing ones.
	RDSDBInstanceConfiguration struct {
		Engine             string `json:"engine"`
		EngineVersion      string `json:"engine_version"`
		Class              string `json:"class"`
		Status             string `json:"status"`
		PubliclyAccessible bool   `json:"publicly_accessible"`
		StorageEncrypted   bool   `json:"storage_encrypted"`
		MultiAZ            bool   `json:"multi_az"`
		EndpointHost       string `json:"endpoint_host"`
	}

	// RDSDBSnapshotConfiguration is schema version 1. encoding/json ignores
	// unknown fields and zero-fills missing ones. These are DB instance
	// snapshots, not Aurora cluster snapshots.
	RDSDBSnapshotConfiguration struct {
		Engine               string `json:"engine"`
		EngineVersion        string `json:"engine_version"`
		Status               string `json:"status"`
		SnapshotType         string `json:"snapshot_type"`
		AllocatedStorage     int    `json:"allocated_storage"`
		Encrypted            bool   `json:"encrypted"`
		DBInstanceIdentifier string `json:"db_instance_identifier"`
		SnapshotCreateTime   string `json:"snapshot_create_time"`
	}

	// RDSDBSubnetGroupConfiguration is schema version 1. encoding/json ignores
	// unknown fields and zero-fills missing ones.
	RDSDBSubnetGroupConfiguration struct {
		Description string   `json:"description"`
		Status      string   `json:"status"`
		VpcID       string   `json:"vpc_id"`
		SubnetIDs   []string `json:"subnet_ids"`
	}

	// RDSDBParameterGroupConfiguration is schema version 1. encoding/json
	// ignores unknown fields and zero-fills missing ones.
	RDSDBParameterGroupConfiguration struct {
		Family      string `json:"family"`
		Description string `json:"description"`
	}

	// RDSDBAutomatedBackupConfiguration is schema version 1. encoding/json
	// ignores unknown fields and zero-fills missing ones. These are instance
	// automated backups, not DB snapshots.
	RDSDBAutomatedBackupConfiguration struct {
		Engine                string `json:"engine"`
		EngineVersion         string `json:"engine_version"`
		Status                string `json:"status"`
		BackupRetentionPeriod int    `json:"backup_retention_period"`
		AllocatedStorage      int    `json:"allocated_storage"`
		Encrypted             bool   `json:"encrypted"`
		DBInstanceIdentifier  string `json:"db_instance_identifier"`
	}

	// S3BucketConfiguration is schema version 1. encoding/json ignores unknown
	// fields and zero-fills missing ones.
	S3BucketConfiguration struct {
		Name         string `json:"name"`
		Region       string `json:"region"`
		CreationDate string `json:"creation_date"`
	}

	// LambdaFunctionConfiguration is schema version 1. encoding/json ignores
	// unknown fields and zero-fills missing ones.
	LambdaFunctionConfiguration struct {
		Runtime      string `json:"runtime"`
		Memory       int    `json:"memory"`
		Timeout      int    `json:"timeout"`
		LastModified string `json:"last_modified"`
	}

	// LoadBalancerConfiguration is schema version 1. encoding/json ignores
	// unknown fields and zero-fills missing ones.
	LoadBalancerConfiguration struct {
		Type    string `json:"type"`
		Scheme  string `json:"scheme"`
		DNSName string `json:"dns_name"`
		State   string `json:"state"`
	}

	// DynamoDBTableConfiguration is schema version 1. encoding/json ignores
	// unknown fields and zero-fills missing ones.
	DynamoDBTableConfiguration struct {
		Status      string `json:"status"`
		BillingMode string `json:"billing_mode"`
		ItemCount   int64  `json:"item_count"`
	}

	// EKSClusterConfiguration is schema version 1. encoding/json ignores
	// unknown fields and zero-fills missing ones.
	EKSClusterConfiguration struct {
		Version              string `json:"version"`
		Status               string `json:"status"`
		EndpointPublicAccess bool   `json:"endpoint_public_access"`
	}

	// ECSServiceConfiguration is schema version 1. encoding/json ignores
	// unknown fields and zero-fills missing ones.
	ECSServiceConfiguration struct {
		Cluster      string `json:"cluster"`
		LaunchType   string `json:"launch_type"`
		DesiredCount int    `json:"desired_count"`
		RunningCount int    `json:"running_count"`
	}

	// APIGatewayRestAPIConfiguration is schema version 1. encoding/json ignores
	// unknown fields and zero-fills missing ones.
	APIGatewayRestAPIConfiguration struct {
		Name         string `json:"name"`
		Protocol     string `json:"protocol"`
		EndpointType string `json:"endpoint_type"`
	}

	// EC2VPCConfiguration is schema version 1. encoding/json ignores unknown
	// fields and zero-fills missing ones.
	EC2VPCConfiguration struct {
		CIDR      string `json:"cidr"`
		State     string `json:"state"`
		IsDefault bool   `json:"is_default"`
	}

	// EC2SubnetConfiguration is schema version 1. encoding/json ignores
	// unknown fields and zero-fills missing ones.
	EC2SubnetConfiguration struct {
		VpcID            string `json:"vpc_id"`
		CIDR             string `json:"cidr"`
		AvailabilityZone string `json:"availability_zone"`
	}

	// EC2NatGatewayConfiguration is schema version 1. encoding/json ignores
	// unknown fields and zero-fills missing ones.
	EC2NatGatewayConfiguration struct {
		VpcID         string `json:"vpc_id"`
		SubnetID      string `json:"subnet_id"`
		State         string `json:"state"`
		PublicAddress string `json:"public_address"`
	}

	// EC2InternetGatewayConfiguration is schema version 1. encoding/json
	// ignores unknown fields and zero-fills missing ones.
	EC2InternetGatewayConfiguration struct {
		VpcIDs []string `json:"vpc_ids"`
		State  string   `json:"state"`
	}

	// EC2AddressConfiguration is schema version 1. encoding/json ignores
	// unknown fields and zero-fills missing ones.
	EC2AddressConfiguration struct {
		PublicIP    string `json:"public_ip"`
		Association string `json:"association"`
		Domain      string `json:"domain"`
	}

	// EC2TransitGatewayConfiguration is schema version 1. encoding/json
	// ignores unknown fields and zero-fills missing ones.
	EC2TransitGatewayConfiguration struct {
		State         string `json:"state"`
		AmazonSideASN int64  `json:"amazon_side_asn"`
	}

	// EC2VPCPeeringConnectionConfiguration is schema version 1. encoding/json
	// ignores unknown fields and zero-fills missing ones.
	EC2VPCPeeringConnectionConfiguration struct {
		RequesterVpcID string `json:"requester_vpc_id"`
		AccepterVpcID  string `json:"accepter_vpc_id"`
		Status         string `json:"status"`
	}

	// EC2VPNConnectionConfiguration is schema version 1. encoding/json ignores
	// unknown fields and zero-fills missing ones.
	EC2VPNConnectionConfiguration struct {
		Type              string `json:"type"`
		State             string `json:"state"`
		CustomerGatewayID string `json:"customer_gateway_id"`
		TransitGatewayID  string `json:"transit_gateway_id"`
		VPNGatewayID      string `json:"vpn_gateway_id"`
	}

	// EC2VPCEndpointConfiguration is schema version 1. encoding/json ignores
	// unknown fields and zero-fills missing ones.
	EC2VPCEndpointConfiguration struct {
		ServiceName string `json:"service_name"`
		VpcID       string `json:"vpc_id"`
		Type        string `json:"type"`
		State       string `json:"state"`
	}

	// EC2SecurityGroupConfiguration is schema version 1. encoding/json ignores
	// unknown fields and zero-fills missing ones.
	EC2SecurityGroupConfiguration struct {
		VpcID       string `json:"vpc_id"`
		GroupName   string `json:"group_name"`
		Description string `json:"description"`
	}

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

	// Route53HostedZoneConfiguration is schema version 1. encoding/json
	// ignores unknown fields and zero-fills missing ones.
	Route53HostedZoneConfiguration struct {
		Name        string `json:"name"`
		Private     bool   `json:"private"`
		RecordCount int64  `json:"record_count"`
	}

	// AssetTag is one AWS tag copied onto an observation. Key and value stay
	// separate until the sync writes a Probo tag name.
	AssetTag struct {
		Key   string
		Value string
	}

	AssetObservation struct {
		ExternalID    string
		Name          string
		Region        *string
		Configuration any
		SchemaVersion int
		Tags          []AssetTag
	}

	AssetLister    func(context.Context, *aws.Session) ([]AssetObservation, error)
	GCPAssetLister func(context.Context, *gcp.Session) ([]AssetObservation, error)

	assetKind struct {
		key      string
		provider coredata.ConnectorProvider
		list     AssetLister
		listGCP  GCPAssetLister
	}
)
