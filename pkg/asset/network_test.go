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
	"encoding/json"
	"testing"

	awssdk "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
	route53types "github.com/aws/aws-sdk-go-v2/service/route53/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	aws "go.probo.inc/probo/pkg/cloud/aws"
)

func TestNetworkListers_RejectMissingSession(t *testing.T) {
	t.Parallel()

	listers := []struct {
		name string
		list func(context.Context, *aws.Session) ([]AssetObservation, error)
	}{
		{name: "vpc", list: ListEC2VPCs},
		{name: "subnet", list: ListEC2Subnets},
		{name: "nat gateway", list: ListEC2NatGateways},
		{name: "internet gateway", list: ListEC2InternetGateways},
		{name: "address", list: ListEC2Addresses},
		{name: "transit gateway", list: ListEC2TransitGateways},
		{name: "vpc peering connection", list: ListEC2VPCPeeringConnections},
		{name: "vpn connection", list: ListEC2VPNConnections},
		{name: "vpc endpoint", list: ListEC2VPCEndpoints},
		{name: "security group", list: ListEC2SecurityGroups},
		{name: "hosted zone", list: ListRoute53HostedZones},
	}

	for _, lister := range listers {
		t.Run(
			lister.name,
			func(t *testing.T) {
				t.Parallel()

				_, err := lister.list(context.Background(), nil)

				require.Error(t, err)
				assert.ErrorContains(t, err, "missing session")
			},
		)
	}
}

func TestMapEC2VPC_UsesVpcFields(t *testing.T) {
	t.Parallel()

	observed, err := mapEC2VPC(
		networkSession(),
		"us-east-1",
		types.Vpc{
			VpcId:     new("vpc-1"),
			CidrBlock: new("10.0.0.0/16"),
			State:     types.VpcStateAvailable,
			IsDefault: new(true),
			Tags: []types.Tag{
				{Key: new("Environment"), Value: new("prod")},
				{Key: new("Name"), Value: new("app")},
			},
		},
	)
	require.NoError(t, err)

	assert.Equal(t, "arn:aws:ec2:us-east-1:123456789012:vpc/vpc-1", observed.ExternalID)
	assert.Equal(t, "app", observed.Name)
	assert.Equal(
		t,
		[]AssetTag{
			{Key: "Environment", Value: "prod"},
			{Key: "Name", Value: "app"},
		},
		observed.Tags,
	)
	assertRegion(t, observed, "us-east-1")
	assert.Equal(t, EC2VPCSchemaVersion, observed.SchemaVersion)
	assert.JSONEq(t, `{
		"cidr": "10.0.0.0/16",
		"state": "available",
		"is_default": true
	}`, mustJSON(t, observed.Configuration))
}

func TestMapEC2VPC_FillsAbsentFields(t *testing.T) {
	t.Parallel()

	observed, err := mapEC2VPC(networkSession(), "eu-west-1", types.Vpc{VpcId: new("vpc-bare")})
	require.NoError(t, err)

	assert.Equal(t, "vpc-bare", observed.Name)
	assertRegion(t, observed, "eu-west-1")
	assert.JSONEq(t, `{
		"cidr": "",
		"state": "",
		"is_default": false
	}`, mustJSON(t, observed.Configuration))
}

func TestMapEC2VPC_RejectsMissingVPCID(t *testing.T) {
	t.Parallel()

	_, err := mapEC2VPC(networkSession(), "us-east-1", types.Vpc{})

	require.Error(t, err)
	assert.ErrorContains(t, err, "missing VPC id")
}

func TestMapEC2Subnet_UsesSubnetFields(t *testing.T) {
	t.Parallel()

	observed, err := mapEC2Subnet(
		networkSession(),
		"us-east-1",
		types.Subnet{
			SubnetId:         new("subnet-1"),
			VpcId:            new("vpc-1"),
			CidrBlock:        new("10.0.1.0/24"),
			AvailabilityZone: new("us-east-1a"),
			Tags:             []types.Tag{{Key: new("Name"), Value: new("private")}},
		},
	)
	require.NoError(t, err)

	assert.Equal(t, "arn:aws:ec2:us-east-1:123456789012:subnet/subnet-1", observed.ExternalID)
	assert.Equal(t, "private", observed.Name)
	assert.Equal(t, []AssetTag{{Key: "Name", Value: "private"}}, observed.Tags)
	assertRegion(t, observed, "us-east-1")
	assert.Equal(t, EC2SubnetSchemaVersion, observed.SchemaVersion)
	assert.JSONEq(t, `{
		"vpc_id": "vpc-1",
		"cidr": "10.0.1.0/24",
		"availability_zone": "us-east-1a"
	}`, mustJSON(t, observed.Configuration))
}

func TestMapEC2Subnet_UsesProvidedARN(t *testing.T) {
	t.Parallel()

	observed, err := mapEC2Subnet(
		networkSession(),
		"us-east-1",
		types.Subnet{
			SubnetId:  new("subnet-1"),
			SubnetArn: new("arn:aws:ec2:us-east-1:999999999999:subnet/subnet-1"),
		},
	)
	require.NoError(t, err)

	assert.Equal(t, "arn:aws:ec2:us-east-1:999999999999:subnet/subnet-1", observed.ExternalID)
}

func TestMapEC2Subnet_FillsAbsentFields(t *testing.T) {
	t.Parallel()

	observed, err := mapEC2Subnet(networkSession(), "eu-west-1", types.Subnet{SubnetId: new("subnet-bare")})
	require.NoError(t, err)

	assert.Equal(t, "subnet-bare", observed.Name)
	assert.JSONEq(t, `{
		"vpc_id": "",
		"cidr": "",
		"availability_zone": ""
	}`, mustJSON(t, observed.Configuration))
}

func TestMapEC2Subnet_RejectsMissingSubnetID(t *testing.T) {
	t.Parallel()

	_, err := mapEC2Subnet(networkSession(), "us-east-1", types.Subnet{})

	require.Error(t, err)
	assert.ErrorContains(t, err, "missing subnet id")
}

func TestMapEC2NatGateway_UsesPrimaryAddress(t *testing.T) {
	t.Parallel()

	observed, err := mapEC2NatGateway(
		networkSession(),
		"us-east-1",
		types.NatGateway{
			NatGatewayId: new("nat-1"),
			VpcId:        new("vpc-1"),
			SubnetId:     new("subnet-1"),
			State:        types.NatGatewayStateAvailable,
			Tags:         []types.Tag{{Key: new("Name"), Value: new("egress")}},
			NatGatewayAddresses: []types.NatGatewayAddress{
				{PublicIp: new("203.0.113.1"), IsPrimary: new(false)},
				{PublicIp: new(""), IsPrimary: new(true)},
				{PublicIp: new("203.0.113.2"), IsPrimary: new(true)},
			},
		},
	)
	require.NoError(t, err)

	assert.Equal(t, "arn:aws:ec2:us-east-1:123456789012:natgateway/nat-1", observed.ExternalID)
	assert.Equal(t, "egress", observed.Name)
	assert.Equal(t, []AssetTag{{Key: "Name", Value: "egress"}}, observed.Tags)
	assertRegion(t, observed, "us-east-1")
	assert.Equal(t, EC2NatGatewaySchemaVersion, observed.SchemaVersion)
	assert.JSONEq(t, `{
		"vpc_id": "vpc-1",
		"subnet_id": "subnet-1",
		"state": "available",
		"public_address": "203.0.113.2"
	}`, mustJSON(t, observed.Configuration))
}

func TestMapEC2NatGateway_UsesFirstAddressWhenNoneIsPrimary(t *testing.T) {
	t.Parallel()

	observed, err := mapEC2NatGateway(
		networkSession(),
		"eu-west-1",
		types.NatGateway{
			NatGatewayId: new("nat-bare"),
			NatGatewayAddresses: []types.NatGatewayAddress{
				{PublicIp: new("198.51.100.1")},
				{PublicIp: new("198.51.100.2"), IsPrimary: new(false)},
			},
		},
	)
	require.NoError(t, err)

	assert.Equal(t, "nat-bare", observed.Name)
	assert.JSONEq(t, `{
		"vpc_id": "",
		"subnet_id": "",
		"state": "",
		"public_address": "198.51.100.1"
	}`, mustJSON(t, observed.Configuration))
}

func TestMapEC2NatGateway_RejectsMissingID(t *testing.T) {
	t.Parallel()

	_, err := mapEC2NatGateway(networkSession(), "us-east-1", types.NatGateway{})

	require.Error(t, err)
	assert.ErrorContains(t, err, "missing NAT gateway id")
}

func TestMapEC2InternetGateway_CollectsAttachments(t *testing.T) {
	t.Parallel()

	observed, err := mapEC2InternetGateway(
		networkSession(),
		"us-east-1",
		types.InternetGateway{
			InternetGatewayId: new("igw-1"),
			Tags:              []types.Tag{{Key: new("Name"), Value: new("public")}},
			Attachments: []types.InternetGatewayAttachment{
				{VpcId: new("")},
				{State: types.AttachmentStatusAttached, VpcId: new("vpc-1")},
				{State: types.AttachmentStatusDetaching, VpcId: new("vpc-2")},
			},
		},
	)
	require.NoError(t, err)

	assert.Equal(t, "arn:aws:ec2:us-east-1:123456789012:internet-gateway/igw-1", observed.ExternalID)
	assert.Equal(t, "public", observed.Name)
	assert.Equal(t, []AssetTag{{Key: "Name", Value: "public"}}, observed.Tags)
	assertRegion(t, observed, "us-east-1")
	assert.Equal(t, EC2InternetGatewaySchemaVersion, observed.SchemaVersion)
	assert.JSONEq(t, `{
		"vpc_ids": ["vpc-1", "vpc-2"],
		"state": "attached"
	}`, mustJSON(t, observed.Configuration))
}

func TestMapEC2InternetGateway_DetachedHasNoVPCs(t *testing.T) {
	t.Parallel()

	observed, err := mapEC2InternetGateway(
		networkSession(),
		"eu-west-1",
		types.InternetGateway{InternetGatewayId: new("igw-bare")},
	)
	require.NoError(t, err)

	assert.Equal(t, "igw-bare", observed.Name)
	assert.JSONEq(t, `{
		"vpc_ids": [],
		"state": ""
	}`, mustJSON(t, observed.Configuration))
}

func TestMapEC2InternetGateway_RejectsMissingID(t *testing.T) {
	t.Parallel()

	_, err := mapEC2InternetGateway(networkSession(), "us-east-1", types.InternetGateway{})

	require.Error(t, err)
	assert.ErrorContains(t, err, "missing internet gateway id")
}

func TestMapEC2Address_UsesAllocation(t *testing.T) {
	t.Parallel()

	observed, err := mapEC2Address(
		networkSession(),
		"us-east-1",
		types.Address{
			PublicIp:      new("203.0.113.10"),
			AllocationId:  new("eipalloc-1"),
			AssociationId: new("eipassoc-1"),
			Domain:        types.DomainTypeVpc,
			Tags:          []types.Tag{{Key: new("Name"), Value: new("ingress")}},
		},
	)
	require.NoError(t, err)

	assert.Equal(t, "arn:aws:ec2:us-east-1:123456789012:elastic-ip/eipalloc-1", observed.ExternalID)
	assert.Equal(t, "ingress", observed.Name)
	assert.Equal(t, []AssetTag{{Key: "Name", Value: "ingress"}}, observed.Tags)
	assertRegion(t, observed, "us-east-1")
	assert.Equal(t, EC2AddressSchemaVersion, observed.SchemaVersion)
	assert.JSONEq(t, `{
		"public_ip": "203.0.113.10",
		"association": "eipassoc-1",
		"domain": "vpc"
	}`, mustJSON(t, observed.Configuration))
}

func TestMapEC2Address_UsesPublicIPWithoutAllocation(t *testing.T) {
	t.Parallel()

	observed, err := mapEC2Address(
		networkSession(),
		"eu-west-1",
		types.Address{
			PublicIp: new("198.51.100.8"),
			Domain:   types.DomainTypeStandard,
		},
	)
	require.NoError(t, err)

	assert.Equal(t, "arn:aws:ec2:eu-west-1:123456789012:elastic-ip/198.51.100.8", observed.ExternalID)
	assert.Equal(t, "198.51.100.8", observed.Name)
	assert.JSONEq(t, `{
		"public_ip": "198.51.100.8",
		"association": "",
		"domain": "standard"
	}`, mustJSON(t, observed.Configuration))
}

func TestMapEC2Address_RejectsMissingPublicIP(t *testing.T) {
	t.Parallel()

	_, err := mapEC2Address(networkSession(), "us-east-1", types.Address{AllocationId: new("eipalloc-1")})

	require.Error(t, err)
	assert.ErrorContains(t, err, "missing public IP")
}

func TestMapEC2TransitGateway_UsesOptions(t *testing.T) {
	t.Parallel()

	observed, err := mapEC2TransitGateway(
		networkSession(),
		"us-east-1",
		types.TransitGateway{
			TransitGatewayId: new("tgw-1"),
			State:            types.TransitGatewayStateAvailable,
			Options:          &types.TransitGatewayOptions{AmazonSideAsn: new(int64(64512))},
			Tags:             []types.Tag{{Key: new("Name"), Value: new("hub")}},
		},
	)
	require.NoError(t, err)

	assert.Equal(t, "arn:aws:ec2:us-east-1:123456789012:transit-gateway/tgw-1", observed.ExternalID)
	assert.Equal(t, "hub", observed.Name)
	assert.Equal(t, []AssetTag{{Key: "Name", Value: "hub"}}, observed.Tags)
	assertRegion(t, observed, "us-east-1")
	assert.Equal(t, EC2TransitGatewaySchemaVersion, observed.SchemaVersion)
	assert.JSONEq(t, `{
		"state": "available",
		"amazon_side_asn": 64512
	}`, mustJSON(t, observed.Configuration))
}

func TestMapEC2TransitGateway_UsesProvidedARN(t *testing.T) {
	t.Parallel()

	observed, err := mapEC2TransitGateway(
		networkSession(),
		"us-east-1",
		types.TransitGateway{
			TransitGatewayId:  new("tgw-1"),
			TransitGatewayArn: new("arn:aws:ec2:us-east-1:999999999999:transit-gateway/tgw-1"),
		},
	)
	require.NoError(t, err)

	assert.Equal(t, "arn:aws:ec2:us-east-1:999999999999:transit-gateway/tgw-1", observed.ExternalID)
	assert.JSONEq(t, `{
		"state": "",
		"amazon_side_asn": 0
	}`, mustJSON(t, observed.Configuration))
}

func TestMapEC2TransitGateway_RejectsMissingID(t *testing.T) {
	t.Parallel()

	_, err := mapEC2TransitGateway(networkSession(), "us-east-1", types.TransitGateway{})

	require.Error(t, err)
	assert.ErrorContains(t, err, "missing transit gateway id")
}

func TestMapEC2VPCPeeringConnection_UsesBothVPCs(t *testing.T) {
	t.Parallel()

	observed, err := mapEC2VPCPeeringConnection(
		networkSession(),
		"us-east-1",
		types.VpcPeeringConnection{
			VpcPeeringConnectionId: new("pcx-1"),
			RequesterVpcInfo:       &types.VpcPeeringConnectionVpcInfo{VpcId: new("vpc-1")},
			AccepterVpcInfo:        &types.VpcPeeringConnectionVpcInfo{VpcId: new("vpc-2")},
			Status: &types.VpcPeeringConnectionStateReason{
				Code: types.VpcPeeringConnectionStateReasonCodeActive,
			},
			Tags: []types.Tag{{Key: new("Name"), Value: new("peer")}},
		},
	)
	require.NoError(t, err)

	assert.Equal(t, "arn:aws:ec2:us-east-1:123456789012:vpc-peering-connection/pcx-1", observed.ExternalID)
	assert.Equal(t, "peer", observed.Name)
	assert.Equal(t, []AssetTag{{Key: "Name", Value: "peer"}}, observed.Tags)
	assertRegion(t, observed, "us-east-1")
	assert.Equal(t, EC2VPCPeeringConnectionSchemaVersion, observed.SchemaVersion)
	assert.JSONEq(t, `{
		"requester_vpc_id": "vpc-1",
		"accepter_vpc_id": "vpc-2",
		"status": "active"
	}`, mustJSON(t, observed.Configuration))
}

func TestMapEC2VPCPeeringConnection_FillsAbsentFields(t *testing.T) {
	t.Parallel()

	observed, err := mapEC2VPCPeeringConnection(
		networkSession(),
		"eu-west-1",
		types.VpcPeeringConnection{VpcPeeringConnectionId: new("pcx-bare")},
	)
	require.NoError(t, err)

	assert.Equal(t, "pcx-bare", observed.Name)
	assert.JSONEq(t, `{
		"requester_vpc_id": "",
		"accepter_vpc_id": "",
		"status": ""
	}`, mustJSON(t, observed.Configuration))
}

func TestMapEC2VPCPeeringConnection_RejectsMissingID(t *testing.T) {
	t.Parallel()

	_, err := mapEC2VPCPeeringConnection(networkSession(), "us-east-1", types.VpcPeeringConnection{})

	require.Error(t, err)
	assert.ErrorContains(t, err, "missing peering connection id")
}

func TestMapEC2VPNConnection_UsesTransitGateway(t *testing.T) {
	t.Parallel()

	observed, err := mapEC2VPNConnection(
		networkSession(),
		"us-east-1",
		types.VpnConnection{
			VpnConnectionId:   new("vpn-1"),
			Type:              types.GatewayTypeIpsec1,
			State:             types.VpnStateAvailable,
			CustomerGatewayId: new("cgw-1"),
			TransitGatewayId:  new("tgw-1"),
			Tags:              []types.Tag{{Key: new("Name"), Value: new("office")}},
		},
	)
	require.NoError(t, err)

	assert.Equal(t, "arn:aws:ec2:us-east-1:123456789012:vpn-connection/vpn-1", observed.ExternalID)
	assert.Equal(t, "office", observed.Name)
	assert.Equal(t, []AssetTag{{Key: "Name", Value: "office"}}, observed.Tags)
	assertRegion(t, observed, "us-east-1")
	assert.Equal(t, EC2VPNConnectionSchemaVersion, observed.SchemaVersion)
	assert.JSONEq(t, `{
		"type": "ipsec.1",
		"state": "available",
		"customer_gateway_id": "cgw-1",
		"transit_gateway_id": "tgw-1",
		"vpn_gateway_id": ""
	}`, mustJSON(t, observed.Configuration))
}

func TestMapEC2VPNConnection_UsesVPNGateway(t *testing.T) {
	t.Parallel()

	observed, err := mapEC2VPNConnection(
		networkSession(),
		"eu-west-1",
		types.VpnConnection{
			VpnConnectionId: new("vpn-2"),
			VpnGatewayId:    new("vgw-1"),
		},
	)
	require.NoError(t, err)

	assert.Equal(t, "vpn-2", observed.Name)
	assert.JSONEq(t, `{
		"type": "",
		"state": "",
		"customer_gateway_id": "",
		"transit_gateway_id": "",
		"vpn_gateway_id": "vgw-1"
	}`, mustJSON(t, observed.Configuration))
}

func TestMapEC2VPNConnection_RejectsMissingID(t *testing.T) {
	t.Parallel()

	_, err := mapEC2VPNConnection(networkSession(), "us-east-1", types.VpnConnection{})

	require.Error(t, err)
	assert.ErrorContains(t, err, "missing VPN connection id")
}

func TestMapEC2VPCEndpoint_UsesEndpointFields(t *testing.T) {
	t.Parallel()

	observed, err := mapEC2VPCEndpoint(
		networkSession(),
		"us-east-1",
		types.VpcEndpoint{
			VpcEndpointId:   new("vpce-1"),
			ServiceName:     new("com.amazonaws.us-east-1.s3"),
			VpcId:           new("vpc-1"),
			VpcEndpointType: types.VpcEndpointTypeGateway,
			State:           types.StateAvailable,
			Tags:            []types.Tag{{Key: new("Name"), Value: new("s3")}},
		},
	)
	require.NoError(t, err)

	assert.Equal(t, "arn:aws:ec2:us-east-1:123456789012:vpc-endpoint/vpce-1", observed.ExternalID)
	assert.Equal(t, "s3", observed.Name)
	assert.Equal(t, []AssetTag{{Key: "Name", Value: "s3"}}, observed.Tags)
	assertRegion(t, observed, "us-east-1")
	assert.Equal(t, EC2VPCEndpointSchemaVersion, observed.SchemaVersion)
	assert.JSONEq(t, `{
		"service_name": "com.amazonaws.us-east-1.s3",
		"vpc_id": "vpc-1",
		"type": "Gateway",
		"state": "Available"
	}`, mustJSON(t, observed.Configuration))
}

func TestMapEC2VPCEndpoint_FillsAbsentFields(t *testing.T) {
	t.Parallel()

	observed, err := mapEC2VPCEndpoint(
		networkSession(),
		"eu-west-1",
		types.VpcEndpoint{
			VpcEndpointId: new("vpce-bare"),
		},
	)
	require.NoError(t, err)

	assert.Equal(t, "vpce-bare", observed.Name)
	assert.JSONEq(t, `{
		"service_name": "",
		"vpc_id": "",
		"type": "",
		"state": ""
	}`, mustJSON(t, observed.Configuration))
}

func TestMapEC2VPCEndpoint_RejectsMissingID(t *testing.T) {
	t.Parallel()

	_, err := mapEC2VPCEndpoint(networkSession(), "us-east-1", types.VpcEndpoint{})

	require.Error(t, err)
	assert.ErrorContains(t, err, "missing VPC endpoint id")
}

func TestMapEC2SecurityGroup_UsesGroupFields(t *testing.T) {
	t.Parallel()

	observed, err := mapEC2SecurityGroup(
		networkSession(),
		"us-east-1",
		types.SecurityGroup{
			GroupId:     new("sg-1"),
			GroupName:   new("web"),
			Description: new("web servers"),
			VpcId:       new("vpc-1"),
			Tags:        []types.Tag{{Key: new("Name"), Value: new("web")}},
		},
	)
	require.NoError(t, err)

	assert.Equal(t, "arn:aws:ec2:us-east-1:123456789012:security-group/sg-1", observed.ExternalID)
	assert.Equal(t, "web", observed.Name)
	assert.Equal(t, []AssetTag{{Key: "Name", Value: "web"}}, observed.Tags)
	assertRegion(t, observed, "us-east-1")
	assert.Equal(t, EC2SecurityGroupSchemaVersion, observed.SchemaVersion)
	assert.JSONEq(t, `{
		"vpc_id": "vpc-1",
		"group_name": "web",
		"description": "web servers"
	}`, mustJSON(t, observed.Configuration))
}

func TestMapEC2SecurityGroup_UsesProvidedARN(t *testing.T) {
	t.Parallel()

	observed, err := mapEC2SecurityGroup(
		networkSession(),
		"us-east-1",
		types.SecurityGroup{
			GroupId:          new("sg-1"),
			SecurityGroupArn: new("arn:aws:ec2:us-east-1:999999999999:security-group/sg-1"),
		},
	)
	require.NoError(t, err)

	assert.Equal(t, "arn:aws:ec2:us-east-1:999999999999:security-group/sg-1", observed.ExternalID)
}

func TestMapEC2SecurityGroup_FillsAbsentFields(t *testing.T) {
	t.Parallel()

	observed, err := mapEC2SecurityGroup(
		networkSession(),
		"eu-west-1",
		types.SecurityGroup{GroupId: new("sg-bare")},
	)
	require.NoError(t, err)

	assert.Equal(t, "sg-bare", observed.Name)
	assertRegion(t, observed, "eu-west-1")
	assert.JSONEq(t, `{
		"vpc_id": "",
		"group_name": "",
		"description": ""
	}`, mustJSON(t, observed.Configuration))
}

func TestMapEC2SecurityGroup_RejectsMissingID(t *testing.T) {
	t.Parallel()

	_, err := mapEC2SecurityGroup(networkSession(), "us-east-1", types.SecurityGroup{})

	require.Error(t, err)
	assert.ErrorContains(t, err, "missing security group id")
}

func TestMapRoute53HostedZone_UsesZoneFields(t *testing.T) {
	t.Parallel()

	observed, err := mapRoute53HostedZone(
		networkSession(),
		route53types.HostedZone{
			Id:                     new("/hostedzone/Z123"),
			Name:                   new("example.com."),
			ResourceRecordSetCount: new(int64(12)),
			Config:                 &route53types.HostedZoneConfig{PrivateZone: true},
		},
	)
	require.NoError(t, err)

	assert.Equal(t, "arn:aws:route53:::hostedzone/Z123", observed.ExternalID)
	assert.Equal(t, "example.com.", observed.Name)
	assert.Nil(t, observed.Region)
	assert.Equal(t, Route53HostedZoneSchemaVersion, observed.SchemaVersion)
	assert.JSONEq(t, `{
		"name": "example.com.",
		"private": true,
		"record_count": 12
	}`, mustJSON(t, observed.Configuration))
}

func TestMapRoute53HostedZone_FillsAbsentFields(t *testing.T) {
	t.Parallel()

	observed, err := mapRoute53HostedZone(
		networkSession(),
		route53types.HostedZone{
			Id:   new("ZBARE"),
			Name: new("bare.example."),
		},
	)
	require.NoError(t, err)

	assert.Equal(t, "arn:aws:route53:::hostedzone/ZBARE", observed.ExternalID)
	assert.Nil(t, observed.Region)
	assert.JSONEq(t, `{
		"name": "bare.example.",
		"private": false,
		"record_count": 0
	}`, mustJSON(t, observed.Configuration))
}

func TestMapRoute53HostedZone_RejectsMissingID(t *testing.T) {
	t.Parallel()

	_, err := mapRoute53HostedZone(networkSession(), route53types.HostedZone{Name: new("example.com.")})

	require.Error(t, err)
	assert.ErrorContains(t, err, "missing id")
}

func TestMapRoute53HostedZone_RejectsMissingName(t *testing.T) {
	t.Parallel()

	_, err := mapRoute53HostedZone(networkSession(), route53types.HostedZone{Id: new("/hostedzone/Z123")})

	require.Error(t, err)
	assert.ErrorContains(t, err, "missing name")
}

func TestNetworkConfiguration_IgnoresUnknownFields(t *testing.T) {
	t.Parallel()

	t.Run(
		"vpc",
		func(t *testing.T) {
			t.Parallel()

			var configuration EC2VPCConfiguration

			err := json.Unmarshal([]byte(`{"cidr":"10.0.0.0/16","unknown":1}`), &configuration)

			require.NoError(t, err)
			assert.Equal(t, "10.0.0.0/16", configuration.CIDR)
			assert.False(t, configuration.IsDefault)
		},
	)

	t.Run(
		"subnet",
		func(t *testing.T) {
			t.Parallel()

			var configuration EC2SubnetConfiguration

			err := json.Unmarshal([]byte(`{"vpc_id":"vpc-1","unknown":1}`), &configuration)

			require.NoError(t, err)
			assert.Equal(t, "vpc-1", configuration.VpcID)
			assert.Empty(t, configuration.CIDR)
		},
	)

	t.Run(
		"nat gateway",
		func(t *testing.T) {
			t.Parallel()

			var configuration EC2NatGatewayConfiguration

			err := json.Unmarshal([]byte(`{"state":"available","unknown":1}`), &configuration)

			require.NoError(t, err)
			assert.Equal(t, "available", configuration.State)
			assert.Empty(t, configuration.PublicAddress)
		},
	)

	t.Run(
		"internet gateway",
		func(t *testing.T) {
			t.Parallel()

			var configuration EC2InternetGatewayConfiguration

			err := json.Unmarshal([]byte(`{"state":"attached","unknown":1}`), &configuration)

			require.NoError(t, err)
			assert.Equal(t, "attached", configuration.State)
			assert.Empty(t, configuration.VpcIDs)
		},
	)

	t.Run(
		"address",
		func(t *testing.T) {
			t.Parallel()

			var configuration EC2AddressConfiguration

			err := json.Unmarshal([]byte(`{"public_ip":"203.0.113.10","unknown":1}`), &configuration)

			require.NoError(t, err)
			assert.Equal(t, "203.0.113.10", configuration.PublicIP)
			assert.Empty(t, configuration.Association)
		},
	)

	t.Run(
		"transit gateway",
		func(t *testing.T) {
			t.Parallel()

			var configuration EC2TransitGatewayConfiguration

			err := json.Unmarshal([]byte(`{"amazon_side_asn":64512,"unknown":1}`), &configuration)

			require.NoError(t, err)
			assert.Equal(t, int64(64512), configuration.AmazonSideASN)
			assert.Empty(t, configuration.State)
		},
	)

	t.Run(
		"vpc peering connection",
		func(t *testing.T) {
			t.Parallel()

			var configuration EC2VPCPeeringConnectionConfiguration

			err := json.Unmarshal([]byte(`{"status":"active","unknown":1}`), &configuration)

			require.NoError(t, err)
			assert.Equal(t, "active", configuration.Status)
			assert.Empty(t, configuration.RequesterVpcID)
		},
	)

	t.Run(
		"vpn connection",
		func(t *testing.T) {
			t.Parallel()

			var configuration EC2VPNConnectionConfiguration

			err := json.Unmarshal([]byte(`{"type":"ipsec.1","unknown":1}`), &configuration)

			require.NoError(t, err)
			assert.Equal(t, "ipsec.1", configuration.Type)
			assert.Empty(t, configuration.TransitGatewayID)
			assert.Empty(t, configuration.VPNGatewayID)
		},
	)

	t.Run(
		"vpc endpoint",
		func(t *testing.T) {
			t.Parallel()

			var configuration EC2VPCEndpointConfiguration

			err := json.Unmarshal([]byte(`{"service_name":"com.amazonaws.s3","unknown":1}`), &configuration)

			require.NoError(t, err)
			assert.Equal(t, "com.amazonaws.s3", configuration.ServiceName)
			assert.Empty(t, configuration.Type)
		},
	)

	t.Run(
		"security group",
		func(t *testing.T) {
			t.Parallel()

			var configuration EC2SecurityGroupConfiguration

			err := json.Unmarshal([]byte(`{"group_name":"web","unknown":1}`), &configuration)

			require.NoError(t, err)
			assert.Equal(t, "web", configuration.GroupName)
			assert.Empty(t, configuration.VpcID)
			assert.Empty(t, configuration.Description)
		},
	)

	t.Run(
		"hosted zone",
		func(t *testing.T) {
			t.Parallel()

			var configuration Route53HostedZoneConfiguration

			err := json.Unmarshal([]byte(`{"name":"example.com.","unknown":1}`), &configuration)

			require.NoError(t, err)
			assert.Equal(t, "example.com.", configuration.Name)
			assert.False(t, configuration.Private)
			assert.Zero(t, configuration.RecordCount)
		},
	)
}

func networkSession() *aws.Session {
	return aws.NewSessionFromConfig("123456789012", "aws", awssdk.Config{})
}

func assertRegion(t *testing.T, observed AssetObservation, region string) {
	t.Helper()

	require.NotNil(t, observed.Region)
	assert.Equal(t, region, *observed.Region)
}

func mustJSON(t *testing.T, value any) string {
	t.Helper()

	raw, err := json.Marshal(value)
	require.NoError(t, err)

	return string(raw)
}
