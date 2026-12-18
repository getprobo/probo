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
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	awssdk "github.com/aws/aws-sdk-go-v2/aws"
	apitypes "github.com/aws/aws-sdk-go-v2/service/apigateway/types"
	"github.com/aws/aws-sdk-go-v2/service/cloudfront/types"
	dynamotypes "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	ecstypes "github.com/aws/aws-sdk-go-v2/service/ecs/types"
	ekstypes "github.com/aws/aws-sdk-go-v2/service/eks/types"
	elbtypes "github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2/types"
	lambdatypes "github.com/aws/aws-sdk-go-v2/service/lambda/types"
	rdstypes "github.com/aws/aws-sdk-go-v2/service/rds/types"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
	"go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/cloud"
	aws "go.probo.inc/probo/pkg/cloud/aws"
	azure "go.probo.inc/probo/pkg/cloud/azure"
	gcp "go.probo.inc/probo/pkg/cloud/gcp"
	"go.probo.inc/probo/pkg/connector"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

func NewAssetSyncHandlerForTest(
	pgClient *pg.Client,
	connectors *connector.Service,
	list func(context.Context, *aws.Session) ([]AssetObservation, error),
) *assetSyncHandler {
	h := newAssetSyncHandler(pgClient, connectors, log.NewLogger(log.WithOutput(io.Discard)))
	wrapped := awsAssetLister(list)
	noop := func(context.Context, cloud.Session) ([]AssetObservation, error) {
		return nil, nil
	}

	for i := range h.kinds {
		if h.kinds[i].provider == coredata.ConnectorProviderAWS {
			h.kinds[i].list = wrapped
			continue
		}

		h.kinds[i].list = noop
	}

	return h
}

func NewAssetSyncHandlerWithListersForTest(
	pgClient *pg.Client,
	connectors *connector.Service,
	listers map[string]func(context.Context, *aws.Session) ([]AssetObservation, error),
) *assetSyncHandler {
	handler := NewAssetSyncHandlerForTest(
		pgClient,
		connectors,
		func(context.Context, *aws.Session) ([]AssetObservation, error) {
			return nil, nil
		},
	)
	SetAssetKindListersForTest(handler, listers)

	return handler
}

func SetAssetKindListersForTest(
	h *assetSyncHandler,
	listers map[string]func(context.Context, *aws.Session) ([]AssetObservation, error),
) {
	for i := range h.kinds {
		list, ok := listers[h.kinds[i].key]
		if !ok {
			continue
		}

		h.kinds[i].list = awsAssetLister(list)
	}
}

func NewAssetSyncHandlerWithAzureListersForTest(
	pgClient *pg.Client,
	connectors *connector.Service,
	listers map[string]func(context.Context, *azure.Session) ([]AssetObservation, error),
) *assetSyncHandler {
	handler := newAssetSyncHandler(pgClient, connectors, log.NewLogger(log.WithOutput(io.Discard)))
	empty := func(context.Context, *azure.Session) ([]AssetObservation, error) {
		return nil, nil
	}

	seen := make(map[string]struct{}, len(listers))

	for i := range handler.kinds {
		if handler.kinds[i].provider != coredata.ConnectorProviderAzure {
			continue
		}

		list, ok := listers[handler.kinds[i].key]
		if !ok {
			handler.kinds[i].list = azureAssetLister(empty)

			continue
		}

		handler.kinds[i].list = azureAssetLister(list)
		seen[handler.kinds[i].key] = struct{}{}
	}

	for key, list := range listers {
		if _, ok := seen[key]; ok {
			continue
		}

		handler.kinds = append(handler.kinds, assetKind{
			key:      key,
			provider: coredata.ConnectorProviderAzure,
			list:     azureAssetLister(list),
		})
	}

	return handler
}

func NewAssetSyncHandlerWithGitHubListersForTest(
	pgClient *pg.Client,
	connectors *connector.Service,
	listers map[string]func(context.Context, *http.Client, string) ([]AssetObservation, error),
) *assetSyncHandler {
	handler := newAssetSyncHandler(pgClient, connectors, log.NewLogger(log.WithOutput(io.Discard)))
	empty := func(context.Context, *http.Client, string) ([]AssetObservation, error) {
		return nil, nil
	}
	handler.githubLists = make(map[string]githubListFunc, len(handler.kinds)+len(listers))

	seen := make(map[string]struct{}, len(listers))

	for i := range handler.kinds {
		if handler.kinds[i].provider != coredata.ConnectorProviderGitHub {
			continue
		}

		list, ok := listers[handler.kinds[i].key]
		if !ok {
			handler.githubLists[handler.kinds[i].key] = empty

			continue
		}

		handler.githubLists[handler.kinds[i].key] = list
		seen[handler.kinds[i].key] = struct{}{}
	}

	for key, list := range listers {
		if _, ok := seen[key]; ok {
			continue
		}

		handler.kinds = append(handler.kinds, assetKind{
			key:      key,
			provider: coredata.ConnectorProviderGitHub,
		})
		handler.githubLists[key] = list
	}

	return handler
}

func SetGCPAssetKindListersForTest(
	h *assetSyncHandler,
	listers map[string]func(context.Context, *gcp.Session) ([]AssetObservation, error),
) {
	for i := range h.kinds {
		list, ok := listers[h.kinds[i].key]
		if !ok {
			continue
		}

		h.kinds[i].list = gcpAssetLister(list)
	}
}

func SetAssetSyncAccountForTest(h *assetSyncHandler, id gid.GID) {
	h.onlyAccount = &id
}

func SyncAccountForTest(
	h *assetSyncHandler,
	ctx context.Context,
	accountID gid.GID,
) (coredata.AssetSync, error) {
	h.onlyAccount = &accountID

	sync, err := h.Claim(ctx)
	if err != nil {
		return coredata.AssetSync{}, err
	}

	if err := h.Process(ctx, sync); err != nil {
		return sync, err
	}

	return sync, nil
}

func ClaimAssetSyncForTest(
	h *assetSyncHandler,
	ctx context.Context,
	accountID gid.GID,
) (coredata.AssetSync, error) {
	h.onlyAccount = &accountID

	return h.Claim(ctx)
}

func RecoverStaleAssetSyncsForTest(h *assetSyncHandler, ctx context.Context) error {
	return h.RecoverStale(ctx)
}

func AssetSyncFailureMessageForTest() string {
	return assetSyncFailureMessage
}

func AssetSyncStaleMessageForTest() string {
	return assetSyncStaleMessage
}

func BackdateAssetSyncForTest(
	ctx context.Context,
	pgClient *pg.Client,
	id gid.GID,
	startedAt time.Time,
) error {
	return pgClient.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		_, err := conn.Exec(
			ctx,
			`UPDATE asset_syncs SET started_at = $1, completed_at = CASE WHEN completed_at IS NULL THEN completed_at ELSE $1 END WHERE id = $2`,
			startedAt,
			id,
		)
		if err != nil {
			return fmt.Errorf("cannot backdate asset sync: %w", err)
		}

		return nil
	})
}

func CollectPageLimitForTest(limit int) (int, error) {
	calls := 0
	_, err := collectPages(
		context.Background(),
		limit,
		func(context.Context, *string) ([]int, bool, *string, error) {
			calls++
			next := fmt.Sprintf("page-%d", calls)

			return []int{calls}, true, &next, nil
		},
	)

	return calls, err
}

func CollectSinglePageForTest() ([]int, error) {
	return collectPages(
		context.Background(),
		5,
		func(context.Context, *string) ([]int, bool, *string, error) {
			return []int{1, 2}, false, nil, nil
		},
	)
}

func MapCloudFrontForTest() (AssetObservation, error) {
	arn := "arn:aws:cloudfront::123456789012:distribution/EDFDVBD632BHDS5"
	domain := "d111111abcdef8.cloudfront.net"
	enabled := true
	status := "Deployed"
	certificate := true

	return mapCloudFrontDistribution(types.DistributionSummary{
		ARN:        &arn,
		DomainName: &domain,
		Enabled:    &enabled,
		Status:     &status,
		PriceClass: types.PriceClassPriceClass100,
		ViewerCertificate: &types.ViewerCertificate{
			CloudFrontDefaultCertificate: &certificate,
		},
	})
}

func MapCloudFrontMissingARNForTest() error {
	_, err := mapCloudFrontDistribution(types.DistributionSummary{})

	return err
}

func ListByRegionSecondErrorForTest() (int, []int, error) {
	calls := 0

	items, err := listByRegion(
		context.Background(),
		[]string{"us-east-1", "eu-west-1"},
		func(context.Context, string) ([]int, error) {
			calls++
			if calls == 2 {
				return []int{2}, errors.New("denied")
			}

			return []int{1}, nil
		},
	)
	if items == nil {
		return calls, nil, err
	}

	flat := make([]int, 0)
	for _, page := range items {
		flat = append(flat, page.items...)
	}

	return calls, flat, err
}

func ListByRegionAccessErrorKeepsEarlierForTest() ([]int, error) {
	items, err := listByRegion(
		context.Background(),
		[]string{"us-east-1", "eu-west-1", "ap-southeast-2"},
		func(_ context.Context, region string) ([]int, error) {
			if region == "eu-west-1" {
				return nil, &smithy.GenericAPIError{
					Code:    "UnauthorizedOperation",
					Message: "denied by a region SCP",
				}
			}

			if region == "ap-southeast-2" {
				return []int{3}, nil
			}

			return []int{1}, nil
		},
	)
	if err != nil {
		return nil, err
	}

	flat := make([]int, 0)
	for _, page := range items {
		flat = append(flat, page.items...)
	}

	return flat, nil
}

func EC2InstanceTerminatedForTest(state string) bool {
	name := ec2types.InstanceStateName(state)

	return ec2InstanceTerminated(ec2types.Instance{
		State: &ec2types.InstanceState{Name: name},
	})
}

func MapEC2ForTest() (AssetObservation, error) {
	session := aws.NewSessionFromConfig("123456789012", "aws", awssdk.Config{})
	instanceID := "i-abc"
	name := "web"
	imageID := "ami-1"
	vpcID := "vpc-1"
	subnetID := "subnet-1"
	publicIP := "203.0.113.10"
	profileARN := "arn:aws:iam::123456789012:instance-profile/web"
	groupID := "sg-1"
	emptyGroup := ""
	tagKey := "Name"
	environment := "Environment"
	prod := "prod"

	return mapEC2Instance(session, "us-east-1", ec2types.Instance{
		InstanceId:      &instanceID,
		InstanceType:    ec2types.InstanceType("t3.micro"),
		ImageId:         &imageID,
		VpcId:           &vpcID,
		SubnetId:        &subnetID,
		PublicIpAddress: &publicIP,
		State: &ec2types.InstanceState{
			Name: ec2types.InstanceStateName("running"),
		},
		IamInstanceProfile: &ec2types.IamInstanceProfile{Arn: &profileARN},
		SecurityGroups: []ec2types.GroupIdentifier{
			{GroupId: &groupID},
			{GroupId: &emptyGroup},
		},
		Tags: []ec2types.Tag{
			{Key: &tagKey, Value: &name},
			{Key: &environment, Value: &prod},
		},
	})
}

func MapEC2MissingOptionalFieldsForTest() (AssetObservation, error) {
	session := aws.NewSessionFromConfig("123456789012", "aws", awssdk.Config{})
	instanceID := "i-bare"

	return mapEC2Instance(session, "eu-west-1", ec2types.Instance{InstanceId: &instanceID})
}

func MapEC2MissingInstanceIDForTest() error {
	session := aws.NewSessionFromConfig("123456789012", "aws", awssdk.Config{})
	_, err := mapEC2Instance(session, "us-east-1", ec2types.Instance{})

	return err
}

func MapRDSForTest() (AssetObservation, error) {
	arn := "arn:aws:rds:us-east-1:123456789012:db:app"
	identifier := "app"
	engine := "postgres"
	version := "16.3"
	class := "db.t3.micro"
	status := "available"
	host := "app.example.us-east-1.rds.amazonaws.com"
	yes := true

	return mapRDSDBInstance("us-east-1", rdstypes.DBInstance{
		DBInstanceArn:        &arn,
		DBInstanceIdentifier: &identifier,
		Engine:               &engine,
		EngineVersion:        &version,
		DBInstanceClass:      &class,
		DBInstanceStatus:     &status,
		PubliclyAccessible:   &yes,
		StorageEncrypted:     &yes,
		MultiAZ:              &yes,
		Endpoint:             &rdstypes.Endpoint{Address: &host},
	})
}

func MapRDSMissingOptionalFieldsForTest() (AssetObservation, error) {
	arn := "arn:aws:rds:eu-west-1:123456789012:db:bare"
	identifier := "bare"

	return mapRDSDBInstance("eu-west-1", rdstypes.DBInstance{
		DBInstanceArn:        &arn,
		DBInstanceIdentifier: &identifier,
	})
}

func MapRDSMissingARNForTest() error {
	identifier := "app"
	_, err := mapRDSDBInstance("us-east-1", rdstypes.DBInstance{DBInstanceIdentifier: &identifier})

	return err
}

func MapRDSMissingIdentifierForTest() error {
	arn := "arn:aws:rds:us-east-1:123456789012:db:app"
	_, err := mapRDSDBInstance("us-east-1", rdstypes.DBInstance{DBInstanceArn: &arn})

	return err
}

func MapRDSSnapshotForTest() (AssetObservation, error) {
	arn := "arn:aws:rds:us-east-1:123456789012:snapshot:probo-audit"
	identifier := "probo-audit"
	instance := "seed-app"
	engine := "postgres"
	version := "16.3"
	status := "available"
	snapshotType := "manual"
	storage := int32(20)
	encrypted := true
	created := time.Date(2026, 3, 1, 12, 0, 0, 123000000, time.UTC)

	return mapRDSDBSnapshot("us-east-1", rdstypes.DBSnapshot{
		DBSnapshotArn:        &arn,
		DBSnapshotIdentifier: &identifier,
		DBInstanceIdentifier: &instance,
		Engine:               &engine,
		EngineVersion:        &version,
		Status:               &status,
		SnapshotType:         &snapshotType,
		AllocatedStorage:     &storage,
		Encrypted:            &encrypted,
		SnapshotCreateTime:   &created,
	})
}

func MapRDSSnapshotMissingOptionalFieldsForTest() (AssetObservation, error) {
	arn := "arn:aws:rds:eu-west-1:123456789012:snapshot:bare"
	identifier := "bare"

	return mapRDSDBSnapshot("eu-west-1", rdstypes.DBSnapshot{
		DBSnapshotArn:        &arn,
		DBSnapshotIdentifier: &identifier,
	})
}

func MapRDSSnapshotMissingARNForTest() error {
	identifier := "probo-audit"
	_, err := mapRDSDBSnapshot("us-east-1", rdstypes.DBSnapshot{DBSnapshotIdentifier: &identifier})

	return err
}

func MapRDSSnapshotMissingIdentifierForTest() error {
	arn := "arn:aws:rds:us-east-1:123456789012:snapshot:probo-audit"
	_, err := mapRDSDBSnapshot("us-east-1", rdstypes.DBSnapshot{DBSnapshotArn: &arn})

	return err
}

func MapRDSSubnetGroupForTest() (AssetObservation, error) {
	arn := "arn:aws:rds:us-east-1:123456789012:subgrp:probo-audit"
	name := "probo-audit"
	description := "probo-audit"
	status := "Complete"
	vpc := "vpc-abc"
	first := "subnet-aaa"
	second := "subnet-bbb"

	return mapRDSDBSubnetGroup("us-east-1", rdstypes.DBSubnetGroup{
		DBSubnetGroupArn:         &arn,
		DBSubnetGroupName:        &name,
		DBSubnetGroupDescription: &description,
		SubnetGroupStatus:        &status,
		VpcId:                    &vpc,
		Subnets: []rdstypes.Subnet{
			{SubnetIdentifier: &first},
			{SubnetIdentifier: &second},
		},
	})
}

func MapRDSSubnetGroupMissingOptionalFieldsForTest() (AssetObservation, error) {
	arn := "arn:aws:rds:eu-west-1:123456789012:subgrp:bare"
	name := "bare"

	return mapRDSDBSubnetGroup("eu-west-1", rdstypes.DBSubnetGroup{
		DBSubnetGroupArn:  &arn,
		DBSubnetGroupName: &name,
	})
}

func MapRDSSubnetGroupMissingARNForTest() error {
	name := "probo-audit"
	_, err := mapRDSDBSubnetGroup("us-east-1", rdstypes.DBSubnetGroup{DBSubnetGroupName: &name})

	return err
}

func MapRDSSubnetGroupMissingNameForTest() error {
	arn := "arn:aws:rds:us-east-1:123456789012:subgrp:probo-audit"
	_, err := mapRDSDBSubnetGroup("us-east-1", rdstypes.DBSubnetGroup{DBSubnetGroupArn: &arn})

	return err
}

func MapRDSParameterGroupForTest() (AssetObservation, error) {
	arn := "arn:aws:rds:us-east-1:123456789012:pg:probo-audit"
	name := "probo-audit"
	family := "postgres16"
	description := "probo-audit"

	return mapRDSDBParameterGroup("us-east-1", rdstypes.DBParameterGroup{
		DBParameterGroupArn:    &arn,
		DBParameterGroupName:   &name,
		DBParameterGroupFamily: &family,
		Description:            &description,
	})
}

func MapRDSParameterGroupMissingOptionalFieldsForTest() (AssetObservation, error) {
	arn := "arn:aws:rds:eu-west-1:123456789012:pg:bare"
	name := "bare"

	return mapRDSDBParameterGroup("eu-west-1", rdstypes.DBParameterGroup{
		DBParameterGroupArn:  &arn,
		DBParameterGroupName: &name,
	})
}

func MapRDSParameterGroupMissingARNForTest() error {
	name := "probo-audit"
	_, err := mapRDSDBParameterGroup("us-east-1", rdstypes.DBParameterGroup{DBParameterGroupName: &name})

	return err
}

func MapRDSParameterGroupMissingNameForTest() error {
	arn := "arn:aws:rds:us-east-1:123456789012:pg:probo-audit"
	_, err := mapRDSDBParameterGroup("us-east-1", rdstypes.DBParameterGroup{DBParameterGroupArn: &arn})

	return err
}

func MapRDSAutomatedBackupForTest() (AssetObservation, error) {
	arn := "arn:aws:rds:us-east-1:123456789012:auto-backup:ab-probo"
	instance := "seed-app"
	engine := "postgres"
	version := "16.3"
	status := "active"
	retention := int32(7)
	storage := int32(20)
	encrypted := true

	return mapRDSDBAutomatedBackup("us-east-1", rdstypes.DBInstanceAutomatedBackup{
		DBInstanceAutomatedBackupsArn: &arn,
		DBInstanceIdentifier:          &instance,
		Engine:                        &engine,
		EngineVersion:                 &version,
		Status:                        &status,
		BackupRetentionPeriod:         &retention,
		AllocatedStorage:              &storage,
		Encrypted:                     &encrypted,
	})
}

func MapRDSAutomatedBackupMissingOptionalFieldsForTest() (AssetObservation, error) {
	arn := "arn:aws:rds:eu-west-1:123456789012:auto-backup:ab-bare"
	instance := "bare"

	return mapRDSDBAutomatedBackup("eu-west-1", rdstypes.DBInstanceAutomatedBackup{
		DBInstanceAutomatedBackupsArn: &arn,
		DBInstanceIdentifier:          &instance,
	})
}

func MapRDSAutomatedBackupMissingARNForTest() error {
	instance := "seed-app"
	_, err := mapRDSDBAutomatedBackup("us-east-1", rdstypes.DBInstanceAutomatedBackup{
		DBInstanceIdentifier: &instance,
	})

	return err
}

func MapRDSAutomatedBackupMissingIdentifierForTest() error {
	arn := "arn:aws:rds:us-east-1:123456789012:auto-backup:ab-probo"
	_, err := mapRDSDBAutomatedBackup("us-east-1", rdstypes.DBInstanceAutomatedBackup{
		DBInstanceAutomatedBackupsArn: &arn,
	})

	return err
}

func EveryRegionDeniedForTest(regions, listed int) bool {
	return everyRegionDenied(regions, listed)
}

func LoadBalancerIncludedForTest(kind string) bool {
	return applicationOrNetworkLoadBalancer(elbtypes.LoadBalancerTypeEnum(kind))
}

func MapS3ForTest() (AssetObservation, error) {
	session := aws.NewSessionFromConfig("123456789012", "aws", awssdk.Config{})
	name := "assets"
	region := "eu-west-1"
	created := time.Date(2024, 3, 4, 5, 6, 7, 123000000, time.UTC)

	return mapS3Bucket(session, s3types.Bucket{
		Name:         &name,
		BucketRegion: &region,
		CreationDate: &created,
	})
}

func MapS3MissingRegionForTest() (AssetObservation, error) {
	session := aws.NewSessionFromConfig("123456789012", "aws-us-gov", awssdk.Config{})
	name := "logs"

	return mapS3Bucket(session, s3types.Bucket{Name: &name})
}

func MapS3MissingNameForTest() error {
	session := aws.NewSessionFromConfig("123456789012", "aws", awssdk.Config{})
	_, err := mapS3Bucket(session, s3types.Bucket{})

	return err
}

func MapLambdaForTest() (AssetObservation, error) {
	functionARN := "arn:aws:lambda:us-east-1:123456789012:function:api"
	name := "api"
	modified := "2024-03-04T05:06:07.000+0000"
	memory := int32(256)
	timeout := int32(15)

	return mapLambdaFunction("us-east-1", lambdatypes.FunctionConfiguration{
		FunctionArn:  &functionARN,
		FunctionName: &name,
		Runtime:      lambdatypes.Runtime("python3.12"),
		MemorySize:   &memory,
		Timeout:      &timeout,
		LastModified: &modified,
	})
}

func MapLambdaMissingOptionalFieldsForTest() (AssetObservation, error) {
	functionARN := "arn:aws:lambda:eu-west-1:123456789012:function:bare"
	name := "bare"

	return mapLambdaFunction("eu-west-1", lambdatypes.FunctionConfiguration{
		FunctionArn:  &functionARN,
		FunctionName: &name,
	})
}

func MapLambdaMissingARNForTest() error {
	name := "api"
	_, err := mapLambdaFunction("us-east-1", lambdatypes.FunctionConfiguration{FunctionName: &name})

	return err
}

func MapLambdaMissingNameForTest() error {
	functionARN := "arn:aws:lambda:us-east-1:123456789012:function:api"
	_, err := mapLambdaFunction("us-east-1", lambdatypes.FunctionConfiguration{FunctionArn: &functionARN})

	return err
}

func MapLoadBalancerForTest() (AssetObservation, error) {
	balancerARN := "arn:aws:elasticloadbalancing:us-east-1:123456789012:loadbalancer/app/web/abc"
	name := "web"
	dns := "web.us-east-1.elb.amazonaws.com"

	return mapLoadBalancer("us-east-1", elbtypes.LoadBalancer{
		LoadBalancerArn:  &balancerARN,
		LoadBalancerName: &name,
		DNSName:          &dns,
		Scheme:           elbtypes.LoadBalancerSchemeEnumInternetFacing,
		Type:             elbtypes.LoadBalancerTypeEnumApplication,
		State:            &elbtypes.LoadBalancerState{Code: elbtypes.LoadBalancerStateEnumActive},
	})
}

func MapLoadBalancerMissingOptionalFieldsForTest() (AssetObservation, error) {
	balancerARN := "arn:aws:elasticloadbalancing:eu-west-1:123456789012:loadbalancer/net/bare/abc"
	name := "bare"

	return mapLoadBalancer("eu-west-1", elbtypes.LoadBalancer{
		LoadBalancerArn:  &balancerARN,
		LoadBalancerName: &name,
		Type:             elbtypes.LoadBalancerTypeEnumNetwork,
	})
}

func MapLoadBalancerMissingARNForTest() error {
	name := "web"
	_, err := mapLoadBalancer("us-east-1", elbtypes.LoadBalancer{LoadBalancerName: &name})

	return err
}

func MapLoadBalancerMissingNameForTest() error {
	balancerARN := "arn:aws:elasticloadbalancing:us-east-1:123456789012:loadbalancer/app/web/abc"
	_, err := mapLoadBalancer("us-east-1", elbtypes.LoadBalancer{LoadBalancerArn: &balancerARN})

	return err
}

func MapDynamoDBForTest() (AssetObservation, error) {
	tableARN := "arn:aws:dynamodb:us-east-1:123456789012:table/orders"
	name := "orders"
	count := int64(42)

	return mapDynamoDBTable("us-east-1", dynamotypes.TableDescription{
		TableArn:    &tableARN,
		TableName:   &name,
		TableStatus: dynamotypes.TableStatusActive,
		BillingModeSummary: &dynamotypes.BillingModeSummary{
			BillingMode: dynamotypes.BillingModePayPerRequest,
		},
		ItemCount: &count,
	})
}

func MapDynamoDBMissingOptionalFieldsForTest() (AssetObservation, error) {
	tableARN := "arn:aws:dynamodb:eu-west-1:123456789012:table/bare"
	name := "bare"

	return mapDynamoDBTable("eu-west-1", dynamotypes.TableDescription{
		TableArn:  &tableARN,
		TableName: &name,
	})
}

func MapDynamoDBMissingARNForTest() error {
	name := "orders"
	_, err := mapDynamoDBTable("us-east-1", dynamotypes.TableDescription{TableName: &name})

	return err
}

func MapDynamoDBMissingNameForTest() error {
	tableARN := "arn:aws:dynamodb:us-east-1:123456789012:table/orders"
	_, err := mapDynamoDBTable("us-east-1", dynamotypes.TableDescription{TableArn: &tableARN})

	return err
}

func MapEKSForTest() (AssetObservation, error) {
	clusterARN := "arn:aws:eks:us-east-1:123456789012:cluster/prod"
	name := "prod"
	version := "1.31"

	return mapEKSCluster("us-east-1", ekstypes.Cluster{
		Arn:     &clusterARN,
		Name:    &name,
		Version: &version,
		Status:  ekstypes.ClusterStatusActive,
		ResourcesVpcConfig: &ekstypes.VpcConfigResponse{
			EndpointPublicAccess: true,
		},
	})
}

func MapEKSMissingOptionalFieldsForTest() (AssetObservation, error) {
	clusterARN := "arn:aws:eks:eu-west-1:123456789012:cluster/bare"
	name := "bare"

	return mapEKSCluster("eu-west-1", ekstypes.Cluster{
		Arn:  &clusterARN,
		Name: &name,
	})
}

func MapEKSMissingARNForTest() error {
	name := "prod"
	_, err := mapEKSCluster("us-east-1", ekstypes.Cluster{Name: &name})

	return err
}

func MapEKSMissingNameForTest() error {
	clusterARN := "arn:aws:eks:us-east-1:123456789012:cluster/prod"
	_, err := mapEKSCluster("us-east-1", ekstypes.Cluster{Arn: &clusterARN})

	return err
}

func MapECSForTest() (AssetObservation, error) {
	serviceARN := "arn:aws:ecs:us-east-1:123456789012:service/web/api"
	name := "api"
	cluster := "arn:aws:ecs:us-east-1:123456789012:cluster/web"

	return mapECSService("us-east-1", ecstypes.Service{
		ServiceArn:   &serviceARN,
		ServiceName:  &name,
		ClusterArn:   &cluster,
		LaunchType:   ecstypes.LaunchTypeFargate,
		DesiredCount: 2,
		RunningCount: 1,
	})
}

func MapECSMissingOptionalFieldsForTest() (AssetObservation, error) {
	serviceARN := "arn:aws:ecs:eu-west-1:123456789012:service/bare"
	name := "bare"

	return mapECSService("eu-west-1", ecstypes.Service{
		ServiceArn:  &serviceARN,
		ServiceName: &name,
	})
}

func MapECSMissingARNForTest() error {
	name := "api"
	_, err := mapECSService("us-east-1", ecstypes.Service{ServiceName: &name})

	return err
}

func MapECSMissingNameForTest() error {
	serviceARN := "arn:aws:ecs:us-east-1:123456789012:service/web/api"
	_, err := mapECSService("us-east-1", ecstypes.Service{ServiceArn: &serviceARN})

	return err
}

func MapAPIGatewayForTest() (AssetObservation, error) {
	session := aws.NewSessionFromConfig("123456789012", "aws", awssdk.Config{})
	id := "abc123"
	name := "public"

	return mapAPIGatewayRestAPI(session, "us-east-1", apitypes.RestApi{
		Id:   &id,
		Name: &name,
		EndpointConfiguration: &apitypes.EndpointConfiguration{
			Types: []apitypes.EndpointType{apitypes.EndpointTypeRegional},
		},
	})
}

func MapAPIGatewayEndpointTypesForTest() (AssetObservation, error) {
	session := aws.NewSessionFromConfig("123456789012", "aws", awssdk.Config{})
	id := "abc123"
	name := "public"

	return mapAPIGatewayRestAPI(session, "eu-west-1", apitypes.RestApi{
		Id:   &id,
		Name: &name,
		EndpointConfiguration: &apitypes.EndpointConfiguration{
			Types: []apitypes.EndpointType{
				apitypes.EndpointTypeEdge,
				"",
				apitypes.EndpointTypePrivate,
			},
		},
	})
}

func MapAPIGatewayMissingOptionalFieldsForTest() (AssetObservation, error) {
	session := aws.NewSessionFromConfig("123456789012", "aws-us-gov", awssdk.Config{})
	id := "xyz"
	name := "bare"

	return mapAPIGatewayRestAPI(session, "us-gov-west-1", apitypes.RestApi{
		Id:   &id,
		Name: &name,
	})
}

func MapAPIGatewayMissingIDForTest() error {
	session := aws.NewSessionFromConfig("123456789012", "aws", awssdk.Config{})
	name := "public"
	_, err := mapAPIGatewayRestAPI(session, "us-east-1", apitypes.RestApi{Name: &name})

	return err
}

func MapAPIGatewayMissingNameForTest() error {
	session := aws.NewSessionFromConfig("123456789012", "aws", awssdk.Config{})
	id := "abc123"
	_, err := mapAPIGatewayRestAPI(session, "us-east-1", apitypes.RestApi{Id: &id})

	return err
}
