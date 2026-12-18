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

	"github.com/aws/aws-sdk-go-v2/aws/arn"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
	aws "go.probo.inc/probo/pkg/cloud/aws"
)

func ListEC2VPCs(ctx context.Context, session *aws.Session) ([]AssetObservation, error) {
	return listRegionalObservations(ctx, session, "EC2 VPCs", listEC2VPCsInRegion, mapEC2VPC)
}

func ListEC2Subnets(ctx context.Context, session *aws.Session) ([]AssetObservation, error) {
	return listRegionalObservations(ctx, session, "EC2 subnets", listEC2SubnetsInRegion, mapEC2Subnet)
}

func ListEC2NatGateways(ctx context.Context, session *aws.Session) ([]AssetObservation, error) {
	return listRegionalObservations(
		ctx,
		session,
		"EC2 NAT gateways",
		listEC2NatGatewaysInRegion,
		mapEC2NatGateway,
	)
}

func ListEC2InternetGateways(ctx context.Context, session *aws.Session) ([]AssetObservation, error) {
	return listRegionalObservations(
		ctx,
		session,
		"EC2 internet gateways",
		listEC2InternetGatewaysInRegion,
		mapEC2InternetGateway,
	)
}

func ListEC2Addresses(ctx context.Context, session *aws.Session) ([]AssetObservation, error) {
	return listRegionalObservations(
		ctx,
		session,
		"EC2 addresses",
		listEC2AddressesInRegion,
		mapEC2Address,
	)
}

func ListEC2TransitGateways(ctx context.Context, session *aws.Session) ([]AssetObservation, error) {
	return listRegionalObservations(
		ctx,
		session,
		"EC2 transit gateways",
		listEC2TransitGatewaysInRegion,
		mapEC2TransitGateway,
	)
}

func ListEC2VPCPeeringConnections(
	ctx context.Context,
	session *aws.Session,
) ([]AssetObservation, error) {
	return listRegionalObservations(
		ctx,
		session,
		"EC2 VPC peering connections",
		listEC2VPCPeeringConnectionsInRegion,
		mapEC2VPCPeeringConnection,
	)
}

func ListEC2VPNConnections(ctx context.Context, session *aws.Session) ([]AssetObservation, error) {
	return listRegionalObservations(
		ctx,
		session,
		"EC2 VPN connections",
		listEC2VPNConnectionsInRegion,
		mapEC2VPNConnection,
	)
}

func ListEC2VPCEndpoints(ctx context.Context, session *aws.Session) ([]AssetObservation, error) {
	return listRegionalObservations(
		ctx,
		session,
		"EC2 VPC endpoints",
		listEC2VPCEndpointsInRegion,
		mapEC2VPCEndpoint,
	)
}

func ListEC2SecurityGroups(ctx context.Context, session *aws.Session) ([]AssetObservation, error) {
	return listRegionalObservations(
		ctx,
		session,
		"EC2 security groups",
		listEC2SecurityGroupsInRegion,
		mapEC2SecurityGroup,
	)
}

func listRegionalObservations[T any](
	ctx context.Context,
	session *aws.Session,
	label string,
	list func(context.Context, *aws.Session, string) ([]T, error),
	mapItem func(*aws.Session, string, T) (AssetObservation, error),
) ([]AssetObservation, error) {
	if session == nil {
		return nil, fmt.Errorf("cannot list %s: missing session", label)
	}

	regions, err := enabledRegions(ctx, session)
	if err != nil {
		return nil, err
	}

	listed, err := listByRegion(
		ctx,
		regions,
		func(ctx context.Context, region string) ([]T, error) {
			items, err := list(ctx, session, region)
			if err != nil {
				return nil, fmt.Errorf("cannot list %s in %s: %w", label, region, err)
			}

			return items, nil
		},
	)
	if err != nil {
		return nil, err
	}

	if everyRegionDenied(len(regions), len(listed)) {
		return nil, fmt.Errorf("cannot list %s: access denied", label)
	}

	observed := make([]AssetObservation, 0)

	for _, page := range listed {
		for _, item := range page.items {
			mapped, err := mapItem(session, page.region, item)
			if err != nil {
				return nil, err
			}

			observed = append(observed, mapped)
		}
	}

	return observed, nil
}

func listEC2Pages[T any](
	ctx context.Context,
	session *aws.Session,
	region string,
	fetch func(context.Context, *ec2.Client, *string) ([]T, *string, error),
) ([]T, error) {
	client := ec2.NewFromConfig(session.Config(), func(options *ec2.Options) {
		options.Region = region
	})

	return collectPages(
		ctx,
		maxAssetListPages,
		func(ctx context.Context, token *string) ([]T, bool, *string, error) {
			items, next, err := fetch(ctx, client, token)
			if err != nil {
				return nil, false, nil, err
			}

			truncated, marker := pageToken(next)

			return items, truncated, marker, nil
		},
	)
}

func listEC2VPCsInRegion(
	ctx context.Context,
	session *aws.Session,
	region string,
) ([]types.Vpc, error) {
	return listEC2Pages(
		ctx,
		session,
		region,
		func(ctx context.Context, client *ec2.Client, token *string) ([]types.Vpc, *string, error) {
			out, err := client.DescribeVpcs(ctx, &ec2.DescribeVpcsInput{NextToken: token})
			if err != nil {
				return nil, nil, fmt.Errorf("cannot list EC2 VPCs: %w", err)
			}

			if out == nil {
				return nil, nil, nil
			}

			return out.Vpcs, out.NextToken, nil
		},
	)
}

func listEC2SubnetsInRegion(
	ctx context.Context,
	session *aws.Session,
	region string,
) ([]types.Subnet, error) {
	return listEC2Pages(
		ctx,
		session,
		region,
		func(ctx context.Context, client *ec2.Client, token *string) ([]types.Subnet, *string, error) {
			out, err := client.DescribeSubnets(ctx, &ec2.DescribeSubnetsInput{NextToken: token})
			if err != nil {
				return nil, nil, fmt.Errorf("cannot list EC2 subnets: %w", err)
			}

			if out == nil {
				return nil, nil, nil
			}

			return out.Subnets, out.NextToken, nil
		},
	)
}

func listEC2NatGatewaysInRegion(
	ctx context.Context,
	session *aws.Session,
	region string,
) ([]types.NatGateway, error) {
	return listEC2Pages(
		ctx,
		session,
		region,
		func(ctx context.Context, client *ec2.Client, token *string) ([]types.NatGateway, *string, error) {
			out, err := client.DescribeNatGateways(ctx, &ec2.DescribeNatGatewaysInput{NextToken: token})
			if err != nil {
				return nil, nil, fmt.Errorf("cannot list EC2 NAT gateways: %w", err)
			}

			if out == nil {
				return nil, nil, nil
			}

			return out.NatGateways, out.NextToken, nil
		},
	)
}

func listEC2InternetGatewaysInRegion(
	ctx context.Context,
	session *aws.Session,
	region string,
) ([]types.InternetGateway, error) {
	return listEC2Pages(
		ctx,
		session,
		region,
		func(
			ctx context.Context,
			client *ec2.Client,
			token *string,
		) ([]types.InternetGateway, *string, error) {
			out, err := client.DescribeInternetGateways(
				ctx,
				&ec2.DescribeInternetGatewaysInput{NextToken: token},
			)
			if err != nil {
				return nil, nil, fmt.Errorf("cannot list EC2 internet gateways: %w", err)
			}

			if out == nil {
				return nil, nil, nil
			}

			return out.InternetGateways, out.NextToken, nil
		},
	)
}

func listEC2AddressesInRegion(
	ctx context.Context,
	session *aws.Session,
	region string,
) ([]types.Address, error) {
	client := ec2.NewFromConfig(session.Config(), func(options *ec2.Options) {
		options.Region = region
	})

	out, err := client.DescribeAddresses(ctx, &ec2.DescribeAddressesInput{})
	if err != nil {
		return nil, fmt.Errorf("cannot list EC2 addresses: %w", err)
	}

	if out == nil {
		return nil, nil
	}

	return out.Addresses, nil
}

func listEC2TransitGatewaysInRegion(
	ctx context.Context,
	session *aws.Session,
	region string,
) ([]types.TransitGateway, error) {
	return listEC2Pages(
		ctx,
		session,
		region,
		func(ctx context.Context, client *ec2.Client, token *string) ([]types.TransitGateway, *string, error) {
			out, err := client.DescribeTransitGateways(
				ctx,
				&ec2.DescribeTransitGatewaysInput{NextToken: token},
			)
			if err != nil {
				return nil, nil, fmt.Errorf("cannot list EC2 transit gateways: %w", err)
			}

			if out == nil {
				return nil, nil, nil
			}

			return out.TransitGateways, out.NextToken, nil
		},
	)
}

func listEC2VPCPeeringConnectionsInRegion(
	ctx context.Context,
	session *aws.Session,
	region string,
) ([]types.VpcPeeringConnection, error) {
	return listEC2Pages(
		ctx,
		session,
		region,
		func(
			ctx context.Context,
			client *ec2.Client,
			token *string,
		) ([]types.VpcPeeringConnection, *string, error) {
			out, err := client.DescribeVpcPeeringConnections(
				ctx,
				&ec2.DescribeVpcPeeringConnectionsInput{NextToken: token},
			)
			if err != nil {
				return nil, nil, fmt.Errorf("cannot list EC2 VPC peering connections: %w", err)
			}

			if out == nil {
				return nil, nil, nil
			}

			return out.VpcPeeringConnections, out.NextToken, nil
		},
	)
}

func listEC2VPNConnectionsInRegion(
	ctx context.Context,
	session *aws.Session,
	region string,
) ([]types.VpnConnection, error) {
	client := ec2.NewFromConfig(session.Config(), func(options *ec2.Options) {
		options.Region = region
	})

	out, err := client.DescribeVpnConnections(ctx, &ec2.DescribeVpnConnectionsInput{})
	if err != nil {
		return nil, fmt.Errorf("cannot list EC2 VPN connections: %w", err)
	}

	if out == nil {
		return nil, nil
	}

	return out.VpnConnections, nil
}

func listEC2VPCEndpointsInRegion(
	ctx context.Context,
	session *aws.Session,
	region string,
) ([]types.VpcEndpoint, error) {
	return listEC2Pages(
		ctx,
		session,
		region,
		func(ctx context.Context, client *ec2.Client, token *string) ([]types.VpcEndpoint, *string, error) {
			out, err := client.DescribeVpcEndpoints(ctx, &ec2.DescribeVpcEndpointsInput{NextToken: token})
			if err != nil {
				return nil, nil, fmt.Errorf("cannot list EC2 VPC endpoints: %w", err)
			}

			if out == nil {
				return nil, nil, nil
			}

			return out.VpcEndpoints, out.NextToken, nil
		},
	)
}

func listEC2SecurityGroupsInRegion(
	ctx context.Context,
	session *aws.Session,
	region string,
) ([]types.SecurityGroup, error) {
	return listEC2Pages(
		ctx,
		session,
		region,
		func(ctx context.Context, client *ec2.Client, token *string) ([]types.SecurityGroup, *string, error) {
			out, err := client.DescribeSecurityGroups(ctx, &ec2.DescribeSecurityGroupsInput{NextToken: token})
			if err != nil {
				return nil, nil, fmt.Errorf("cannot list EC2 security groups: %w", err)
			}

			if out == nil {
				return nil, nil, nil
			}

			return out.SecurityGroups, out.NextToken, nil
		},
	)
}

func mapEC2VPC(session *aws.Session, region string, item types.Vpc) (AssetObservation, error) {
	vpcID := stringOrEmpty(item.VpcId)
	if vpcID == "" {
		return AssetObservation{}, fmt.Errorf("cannot map EC2 VPC: missing VPC id")
	}

	return AssetObservation{
		ExternalID: ec2ARN(session, region, "vpc/"+vpcID),
		Name:       ec2Name(item.Tags, vpcID),
		Region:     new(region),
		Configuration: EC2VPCConfiguration{
			CIDR:      stringOrEmpty(item.CidrBlock),
			State:     string(item.State),
			IsDefault: boolOrFalse(item.IsDefault),
		},
		SchemaVersion: EC2VPCSchemaVersion,
		Tags:          ec2AssetTags(item.Tags),
	}, nil
}

func mapEC2Subnet(session *aws.Session, region string, item types.Subnet) (AssetObservation, error) {
	subnetID := stringOrEmpty(item.SubnetId)
	if subnetID == "" {
		return AssetObservation{}, fmt.Errorf("cannot map EC2 subnet: missing subnet id")
	}

	externalID := stringOrEmpty(item.SubnetArn)
	if externalID == "" {
		externalID = ec2ARN(session, region, "subnet/"+subnetID)
	}

	return AssetObservation{
		ExternalID: externalID,
		Name:       ec2Name(item.Tags, subnetID),
		Region:     new(region),
		Configuration: EC2SubnetConfiguration{
			VpcID:            stringOrEmpty(item.VpcId),
			CIDR:             stringOrEmpty(item.CidrBlock),
			AvailabilityZone: stringOrEmpty(item.AvailabilityZone),
		},
		SchemaVersion: EC2SubnetSchemaVersion,
		Tags:          ec2AssetTags(item.Tags),
	}, nil
}

func mapEC2NatGateway(
	session *aws.Session,
	region string,
	item types.NatGateway,
) (AssetObservation, error) {
	natGatewayID := stringOrEmpty(item.NatGatewayId)
	if natGatewayID == "" {
		return AssetObservation{}, fmt.Errorf("cannot map EC2 NAT gateway: missing NAT gateway id")
	}

	return AssetObservation{
		ExternalID: ec2ARN(session, region, "natgateway/"+natGatewayID),
		Name:       ec2Name(item.Tags, natGatewayID),
		Region:     new(region),
		Configuration: EC2NatGatewayConfiguration{
			VpcID:         stringOrEmpty(item.VpcId),
			SubnetID:      stringOrEmpty(item.SubnetId),
			State:         string(item.State),
			PublicAddress: natGatewayPublicAddress(item.NatGatewayAddresses),
		},
		SchemaVersion: EC2NatGatewaySchemaVersion,
		Tags:          ec2AssetTags(item.Tags),
	}, nil
}

func mapEC2InternetGateway(
	session *aws.Session,
	region string,
	item types.InternetGateway,
) (AssetObservation, error) {
	gatewayID := stringOrEmpty(item.InternetGatewayId)
	if gatewayID == "" {
		return AssetObservation{}, fmt.Errorf("cannot map EC2 internet gateway: missing internet gateway id")
	}

	vpcIDs, state := internetGatewayAttachment(item.Attachments)

	return AssetObservation{
		ExternalID: ec2ARN(session, region, "internet-gateway/"+gatewayID),
		Name:       ec2Name(item.Tags, gatewayID),
		Region:     new(region),
		Configuration: EC2InternetGatewayConfiguration{
			VpcIDs: vpcIDs,
			State:  state,
		},
		SchemaVersion: EC2InternetGatewaySchemaVersion,
		Tags:          ec2AssetTags(item.Tags),
	}, nil
}

func mapEC2Address(session *aws.Session, region string, item types.Address) (AssetObservation, error) {
	publicIP := stringOrEmpty(item.PublicIp)
	if publicIP == "" {
		return AssetObservation{}, fmt.Errorf("cannot map EC2 address: missing public IP")
	}

	resourceID := stringOrEmpty(item.AllocationId)
	if resourceID == "" {
		resourceID = publicIP
	}

	return AssetObservation{
		ExternalID: ec2ARN(session, region, "elastic-ip/"+resourceID),
		Name:       ec2Name(item.Tags, publicIP),
		Region:     new(region),
		Configuration: EC2AddressConfiguration{
			PublicIP:    publicIP,
			Association: stringOrEmpty(item.AssociationId),
			Domain:      string(item.Domain),
		},
		SchemaVersion: EC2AddressSchemaVersion,
		Tags:          ec2AssetTags(item.Tags),
	}, nil
}

func mapEC2TransitGateway(
	session *aws.Session,
	region string,
	item types.TransitGateway,
) (AssetObservation, error) {
	transitGatewayID := stringOrEmpty(item.TransitGatewayId)
	if transitGatewayID == "" {
		return AssetObservation{}, fmt.Errorf("cannot map EC2 transit gateway: missing transit gateway id")
	}

	externalID := stringOrEmpty(item.TransitGatewayArn)
	if externalID == "" {
		externalID = ec2ARN(session, region, "transit-gateway/"+transitGatewayID)
	}

	asn := int64(0)
	if item.Options != nil {
		asn = int64OrZero(item.Options.AmazonSideAsn)
	}

	return AssetObservation{
		ExternalID: externalID,
		Name:       ec2Name(item.Tags, transitGatewayID),
		Region:     new(region),
		Configuration: EC2TransitGatewayConfiguration{
			State:         string(item.State),
			AmazonSideASN: asn,
		},
		SchemaVersion: EC2TransitGatewaySchemaVersion,
		Tags:          ec2AssetTags(item.Tags),
	}, nil
}

func mapEC2VPCPeeringConnection(
	session *aws.Session,
	region string,
	item types.VpcPeeringConnection,
) (AssetObservation, error) {
	peeringID := stringOrEmpty(item.VpcPeeringConnectionId)
	if peeringID == "" {
		return AssetObservation{}, fmt.Errorf("cannot map EC2 VPC peering connection: missing peering connection id")
	}

	configuration := EC2VPCPeeringConnectionConfiguration{}
	if item.RequesterVpcInfo != nil {
		configuration.RequesterVpcID = stringOrEmpty(item.RequesterVpcInfo.VpcId)
	}

	if item.AccepterVpcInfo != nil {
		configuration.AccepterVpcID = stringOrEmpty(item.AccepterVpcInfo.VpcId)
	}

	if item.Status != nil {
		configuration.Status = string(item.Status.Code)
	}

	return AssetObservation{
		ExternalID:    ec2ARN(session, region, "vpc-peering-connection/"+peeringID),
		Name:          ec2Name(item.Tags, peeringID),
		Region:        new(region),
		Configuration: configuration,
		SchemaVersion: EC2VPCPeeringConnectionSchemaVersion,
		Tags:          ec2AssetTags(item.Tags),
	}, nil
}

func mapEC2VPNConnection(
	session *aws.Session,
	region string,
	item types.VpnConnection,
) (AssetObservation, error) {
	connectionID := stringOrEmpty(item.VpnConnectionId)
	if connectionID == "" {
		return AssetObservation{}, fmt.Errorf("cannot map EC2 VPN connection: missing VPN connection id")
	}

	return AssetObservation{
		ExternalID: ec2ARN(session, region, "vpn-connection/"+connectionID),
		Name:       ec2Name(item.Tags, connectionID),
		Region:     new(region),
		Configuration: EC2VPNConnectionConfiguration{
			Type:              string(item.Type),
			State:             string(item.State),
			CustomerGatewayID: stringOrEmpty(item.CustomerGatewayId),
			TransitGatewayID:  stringOrEmpty(item.TransitGatewayId),
			VPNGatewayID:      stringOrEmpty(item.VpnGatewayId),
		},
		SchemaVersion: EC2VPNConnectionSchemaVersion,
		Tags:          ec2AssetTags(item.Tags),
	}, nil
}

func mapEC2SecurityGroup(
	session *aws.Session,
	region string,
	item types.SecurityGroup,
) (AssetObservation, error) {
	groupID := stringOrEmpty(item.GroupId)
	if groupID == "" {
		return AssetObservation{}, fmt.Errorf("cannot map EC2 security group: missing security group id")
	}

	externalID := stringOrEmpty(item.SecurityGroupArn)
	if externalID == "" {
		externalID = ec2ARN(session, region, "security-group/"+groupID)
	}

	return AssetObservation{
		ExternalID: externalID,
		Name:       ec2Name(item.Tags, groupID),
		Region:     new(region),
		Configuration: EC2SecurityGroupConfiguration{
			VpcID:       stringOrEmpty(item.VpcId),
			GroupName:   stringOrEmpty(item.GroupName),
			Description: stringOrEmpty(item.Description),
		},
		SchemaVersion: EC2SecurityGroupSchemaVersion,
		Tags:          ec2AssetTags(item.Tags),
	}, nil
}

func mapEC2VPCEndpoint(
	session *aws.Session,
	region string,
	item types.VpcEndpoint,
) (AssetObservation, error) {
	endpointID := stringOrEmpty(item.VpcEndpointId)
	if endpointID == "" {
		return AssetObservation{}, fmt.Errorf("cannot map EC2 VPC endpoint: missing VPC endpoint id")
	}

	return AssetObservation{
		ExternalID: ec2ARN(session, region, "vpc-endpoint/"+endpointID),
		Name:       ec2Name(item.Tags, endpointID),
		Region:     new(region),
		Configuration: EC2VPCEndpointConfiguration{
			ServiceName: stringOrEmpty(item.ServiceName),
			VpcID:       stringOrEmpty(item.VpcId),
			Type:        string(item.VpcEndpointType),
			State:       string(item.State),
		},
		SchemaVersion: EC2VPCEndpointSchemaVersion,
		Tags:          ec2AssetTags(item.Tags),
	}, nil
}

func ec2ARN(session *aws.Session, region, resource string) string {
	return arn.ARN{
		Partition: session.Partition(),
		Service:   "ec2",
		Region:    region,
		AccountID: session.AccountID(),
		Resource:  resource,
	}.String()
}

func ec2AssetTags(tags []types.Tag) []AssetTag {
	return pointerTags(
		tags,
		func(tag types.Tag) (*string, *string) {
			return tag.Key, tag.Value
		},
	)
}

func ec2Name(tags []types.Tag, fallback string) string {
	for _, tag := range tags {
		if tag.Key == nil || *tag.Key != "Name" || tag.Value == nil || *tag.Value == "" {
			continue
		}

		return *tag.Value
	}

	return fallback
}

func natGatewayPublicAddress(addresses []types.NatGatewayAddress) string {
	fallback := ""

	for _, address := range addresses {
		publicIP := stringOrEmpty(address.PublicIp)
		if publicIP == "" {
			continue
		}

		if address.IsPrimary != nil && *address.IsPrimary {
			return publicIP
		}

		if fallback == "" {
			fallback = publicIP
		}
	}

	return fallback
}

func internetGatewayAttachment(attachments []types.InternetGatewayAttachment) ([]string, string) {
	vpcIDs := make([]string, 0, len(attachments))
	state := ""

	for _, attachment := range attachments {
		if vpcID := stringOrEmpty(attachment.VpcId); vpcID != "" {
			vpcIDs = append(vpcIDs, vpcID)
		}

		if state == "" && attachment.State != "" {
			state = string(attachment.State)
		}
	}

	return vpcIDs, state
}
