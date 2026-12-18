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

package itam_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	aws "go.probo.inc/probo/pkg/cloud/aws"
	"go.probo.inc/probo/pkg/itam"
)

func TestAWSListers_RejectMissingSession(t *testing.T) {
	t.Parallel()

	listers := []struct {
		name string
		list func(context.Context, *aws.Session) ([]itam.AssetObservation, error)
	}{
		{name: "rds snapshot", list: itam.ListRDSDBSnapshots},
		{name: "rds subnet group", list: itam.ListRDSDBSubnetGroups},
		{name: "rds parameter group", list: itam.ListRDSDBParameterGroups},
		{name: "rds automated backup", list: itam.ListRDSDBAutomatedBackups},
		{name: "s3", list: itam.ListS3Buckets},
		{name: "lambda", list: itam.ListLambdaFunctions},
		{name: "load balancer", list: itam.ListLoadBalancers},
		{name: "dynamodb", list: itam.ListDynamoDBTables},
		{name: "eks", list: itam.ListEKSClusters},
		{name: "ecs", list: itam.ListECSServices},
		{name: "api gateway", list: itam.ListAPIGatewayRestAPIs},
	}

	for _, item := range listers {
		t.Run(item.name, func(t *testing.T) {
			t.Parallel()

			_, err := item.list(context.Background(), (*aws.Session)(nil))

			require.Error(t, err)
			assert.ErrorContains(t, err, "missing session")
		})
	}
}

func TestEveryRegionDenied(t *testing.T) {
	t.Parallel()

	assert.True(t, itam.EveryRegionDeniedForTest(3, 0))
	assert.False(t, itam.EveryRegionDeniedForTest(3, 1))
	assert.False(t, itam.EveryRegionDeniedForTest(0, 0))
}

func TestLoadBalancerIncluded(t *testing.T) {
	t.Parallel()

	assert.True(t, itam.LoadBalancerIncludedForTest("application"))
	assert.True(t, itam.LoadBalancerIncludedForTest("network"))
	assert.False(t, itam.LoadBalancerIncludedForTest("gateway"))
	assert.False(t, itam.LoadBalancerIncludedForTest(""))
}

func TestMapS3Bucket_UsesBucketFields(t *testing.T) {
	t.Parallel()

	observed, err := itam.MapS3ForTest()
	require.NoError(t, err)

	assert.Equal(t, "arn:aws:s3:::assets", observed.ExternalID)
	assert.Equal(t, "assets", observed.Name)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "eu-west-1", *observed.Region)
	assert.Equal(t, itam.S3BucketSchemaVersion, observed.SchemaVersion)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"name": "assets",
		"region": "eu-west-1",
		"creation_date": "2024-03-04T05:06:07.123Z"
	}`, string(raw))
}

func TestMapS3Bucket_FillsAbsentFields(t *testing.T) {
	t.Parallel()

	observed, err := itam.MapS3MissingRegionForTest()
	require.NoError(t, err)

	assert.Equal(t, "arn:aws-us-gov:s3:::logs", observed.ExternalID)
	assert.Equal(t, "logs", observed.Name)
	assert.Nil(t, observed.Region)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"name": "logs",
		"region": "",
		"creation_date": ""
	}`, string(raw))
}

func TestMapS3Bucket_RejectsMissingName(t *testing.T) {
	t.Parallel()

	err := itam.MapS3MissingNameForTest()

	require.Error(t, err)
	assert.ErrorContains(t, err, "missing name")
}

func TestS3Configuration_IgnoresUnknownFields(t *testing.T) {
	t.Parallel()

	var configuration itam.S3BucketConfiguration

	err := json.Unmarshal([]byte(`{"name":"assets","unknown":1}`), &configuration)

	require.NoError(t, err)
	assert.Equal(t, "assets", configuration.Name)
	assert.Empty(t, configuration.Region)
	assert.Empty(t, configuration.CreationDate)
}

func TestMapLambdaFunction_UsesFunctionFields(t *testing.T) {
	t.Parallel()

	observed, err := itam.MapLambdaForTest()
	require.NoError(t, err)

	assert.Equal(t, "arn:aws:lambda:us-east-1:123456789012:function:api", observed.ExternalID)
	assert.Equal(t, "api", observed.Name)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "us-east-1", *observed.Region)
	assert.Equal(t, itam.LambdaFunctionSchemaVersion, observed.SchemaVersion)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"runtime": "python3.12",
		"memory": 256,
		"timeout": 15,
		"last_modified": "2024-03-04T05:06:07.000+0000"
	}`, string(raw))
}

func TestMapLambdaFunction_FillsAbsentFields(t *testing.T) {
	t.Parallel()

	observed, err := itam.MapLambdaMissingOptionalFieldsForTest()
	require.NoError(t, err)

	assert.Equal(t, "bare", observed.Name)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "eu-west-1", *observed.Region)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"runtime": "",
		"memory": 0,
		"timeout": 0,
		"last_modified": ""
	}`, string(raw))
}

func TestMapLambdaFunction_RejectsMissingARN(t *testing.T) {
	t.Parallel()

	err := itam.MapLambdaMissingARNForTest()

	require.Error(t, err)
	assert.ErrorContains(t, err, "missing ARN")
}

func TestMapLambdaFunction_RejectsMissingName(t *testing.T) {
	t.Parallel()

	err := itam.MapLambdaMissingNameForTest()

	require.Error(t, err)
	assert.ErrorContains(t, err, "missing name")
}

func TestLambdaConfiguration_IgnoresUnknownFields(t *testing.T) {
	t.Parallel()

	var configuration itam.LambdaFunctionConfiguration

	err := json.Unmarshal([]byte(`{"runtime":"python3.12","unknown":1}`), &configuration)

	require.NoError(t, err)
	assert.Equal(t, "python3.12", configuration.Runtime)
	assert.Zero(t, configuration.Memory)
	assert.Empty(t, configuration.LastModified)
}

func TestMapLoadBalancer_UsesBalancerFields(t *testing.T) {
	t.Parallel()

	observed, err := itam.MapLoadBalancerForTest()
	require.NoError(t, err)

	assert.Equal(
		t,
		"arn:aws:elasticloadbalancing:us-east-1:123456789012:loadbalancer/app/web/abc",
		observed.ExternalID,
	)
	assert.Equal(t, "web", observed.Name)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "us-east-1", *observed.Region)
	assert.Equal(t, itam.LoadBalancerSchemaVersion, observed.SchemaVersion)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"type": "application",
		"scheme": "internet-facing",
		"dns_name": "web.us-east-1.elb.amazonaws.com",
		"state": "active"
	}`, string(raw))
}

func TestMapLoadBalancer_FillsAbsentFields(t *testing.T) {
	t.Parallel()

	observed, err := itam.MapLoadBalancerMissingOptionalFieldsForTest()
	require.NoError(t, err)

	assert.Equal(t, "bare", observed.Name)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "eu-west-1", *observed.Region)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"type": "network",
		"scheme": "",
		"dns_name": "",
		"state": ""
	}`, string(raw))
}

func TestMapLoadBalancer_RejectsMissingARN(t *testing.T) {
	t.Parallel()

	err := itam.MapLoadBalancerMissingARNForTest()

	require.Error(t, err)
	assert.ErrorContains(t, err, "missing ARN")
}

func TestMapLoadBalancer_RejectsMissingName(t *testing.T) {
	t.Parallel()

	err := itam.MapLoadBalancerMissingNameForTest()

	require.Error(t, err)
	assert.ErrorContains(t, err, "missing name")
}

func TestLoadBalancerConfiguration_IgnoresUnknownFields(t *testing.T) {
	t.Parallel()

	var configuration itam.LoadBalancerConfiguration

	err := json.Unmarshal([]byte(`{"type":"application","unknown":1}`), &configuration)

	require.NoError(t, err)
	assert.Equal(t, "application", configuration.Type)
	assert.Empty(t, configuration.DNSName)
	assert.Empty(t, configuration.State)
}

func TestMapDynamoDBTable_UsesTableFields(t *testing.T) {
	t.Parallel()

	observed, err := itam.MapDynamoDBForTest()
	require.NoError(t, err)

	assert.Equal(t, "arn:aws:dynamodb:us-east-1:123456789012:table/orders", observed.ExternalID)
	assert.Equal(t, "orders", observed.Name)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "us-east-1", *observed.Region)
	assert.Equal(t, itam.DynamoDBTableSchemaVersion, observed.SchemaVersion)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"status": "ACTIVE",
		"billing_mode": "PAY_PER_REQUEST",
		"item_count": 42
	}`, string(raw))
}

func TestMapDynamoDBTable_FillsAbsentFields(t *testing.T) {
	t.Parallel()

	observed, err := itam.MapDynamoDBMissingOptionalFieldsForTest()
	require.NoError(t, err)

	assert.Equal(t, "bare", observed.Name)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "eu-west-1", *observed.Region)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"status": "",
		"billing_mode": "PROVISIONED",
		"item_count": 0
	}`, string(raw))
}

func TestMapDynamoDBTable_RejectsMissingARN(t *testing.T) {
	t.Parallel()

	err := itam.MapDynamoDBMissingARNForTest()

	require.Error(t, err)
	assert.ErrorContains(t, err, "missing ARN")
}

func TestMapDynamoDBTable_RejectsMissingName(t *testing.T) {
	t.Parallel()

	err := itam.MapDynamoDBMissingNameForTest()

	require.Error(t, err)
	assert.ErrorContains(t, err, "missing name")
}

func TestDynamoDBConfiguration_IgnoresUnknownFields(t *testing.T) {
	t.Parallel()

	var configuration itam.DynamoDBTableConfiguration

	err := json.Unmarshal([]byte(`{"status":"ACTIVE","unknown":1}`), &configuration)

	require.NoError(t, err)
	assert.Equal(t, "ACTIVE", configuration.Status)
	assert.Empty(t, configuration.BillingMode)
	assert.Zero(t, configuration.ItemCount)
}

func TestMapEKSCluster_UsesClusterFields(t *testing.T) {
	t.Parallel()

	observed, err := itam.MapEKSForTest()
	require.NoError(t, err)

	assert.Equal(t, "arn:aws:eks:us-east-1:123456789012:cluster/prod", observed.ExternalID)
	assert.Equal(t, "prod", observed.Name)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "us-east-1", *observed.Region)
	assert.Equal(t, itam.EKSClusterSchemaVersion, observed.SchemaVersion)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"version": "1.31",
		"status": "ACTIVE",
		"endpoint_public_access": true
	}`, string(raw))
}

func TestMapEKSCluster_FillsAbsentFields(t *testing.T) {
	t.Parallel()

	observed, err := itam.MapEKSMissingOptionalFieldsForTest()
	require.NoError(t, err)

	assert.Equal(t, "bare", observed.Name)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "eu-west-1", *observed.Region)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"version": "",
		"status": "",
		"endpoint_public_access": false
	}`, string(raw))
}

func TestMapEKSCluster_RejectsMissingARN(t *testing.T) {
	t.Parallel()

	err := itam.MapEKSMissingARNForTest()

	require.Error(t, err)
	assert.ErrorContains(t, err, "missing ARN")
}

func TestMapEKSCluster_RejectsMissingName(t *testing.T) {
	t.Parallel()

	err := itam.MapEKSMissingNameForTest()

	require.Error(t, err)
	assert.ErrorContains(t, err, "missing name")
}

func TestEKSConfiguration_IgnoresUnknownFields(t *testing.T) {
	t.Parallel()

	var configuration itam.EKSClusterConfiguration

	err := json.Unmarshal([]byte(`{"version":"1.31","unknown":1}`), &configuration)

	require.NoError(t, err)
	assert.Equal(t, "1.31", configuration.Version)
	assert.False(t, configuration.EndpointPublicAccess)
	assert.Empty(t, configuration.Status)
}

func TestMapECSService_UsesServiceFields(t *testing.T) {
	t.Parallel()

	observed, err := itam.MapECSForTest()
	require.NoError(t, err)

	assert.Equal(t, "arn:aws:ecs:us-east-1:123456789012:service/web/api", observed.ExternalID)
	assert.Equal(t, "api", observed.Name)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "us-east-1", *observed.Region)
	assert.Equal(t, itam.ECSServiceSchemaVersion, observed.SchemaVersion)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"cluster": "web",
		"launch_type": "FARGATE",
		"desired_count": 2,
		"running_count": 1
	}`, string(raw))
}

func TestMapECSService_FillsAbsentFields(t *testing.T) {
	t.Parallel()

	observed, err := itam.MapECSMissingOptionalFieldsForTest()
	require.NoError(t, err)

	assert.Equal(t, "bare", observed.Name)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "eu-west-1", *observed.Region)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"cluster": "",
		"launch_type": "",
		"desired_count": 0,
		"running_count": 0
	}`, string(raw))
}

func TestMapECSService_RejectsMissingARN(t *testing.T) {
	t.Parallel()

	err := itam.MapECSMissingARNForTest()

	require.Error(t, err)
	assert.ErrorContains(t, err, "missing ARN")
}

func TestMapECSService_RejectsMissingName(t *testing.T) {
	t.Parallel()

	err := itam.MapECSMissingNameForTest()

	require.Error(t, err)
	assert.ErrorContains(t, err, "missing name")
}

func TestECSConfiguration_IgnoresUnknownFields(t *testing.T) {
	t.Parallel()

	var configuration itam.ECSServiceConfiguration

	err := json.Unmarshal([]byte(`{"cluster":"web","unknown":1}`), &configuration)

	require.NoError(t, err)
	assert.Equal(t, "web", configuration.Cluster)
	assert.Empty(t, configuration.LaunchType)
	assert.Zero(t, configuration.DesiredCount)
}

func TestMapAPIGatewayRestAPI_UsesAPIFields(t *testing.T) {
	t.Parallel()

	observed, err := itam.MapAPIGatewayForTest()
	require.NoError(t, err)

	assert.Equal(t, "arn:aws:apigateway:us-east-1::/restapis/abc123", observed.ExternalID)
	assert.Equal(t, "public", observed.Name)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "us-east-1", *observed.Region)
	assert.Equal(t, itam.APIGatewayRestAPISchemaVersion, observed.SchemaVersion)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"name": "public",
		"protocol": "REST",
		"endpoint_type": "REGIONAL"
	}`, string(raw))
}

func TestMapAPIGatewayRestAPI_JoinsEndpointTypes(t *testing.T) {
	t.Parallel()

	observed, err := itam.MapAPIGatewayEndpointTypesForTest()
	require.NoError(t, err)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"name": "public",
		"protocol": "REST",
		"endpoint_type": "EDGE,PRIVATE"
	}`, string(raw))
}

func TestMapAPIGatewayRestAPI_FillsAbsentFields(t *testing.T) {
	t.Parallel()

	observed, err := itam.MapAPIGatewayMissingOptionalFieldsForTest()
	require.NoError(t, err)

	assert.Equal(t, "arn:aws-us-gov:apigateway:us-gov-west-1::/restapis/xyz", observed.ExternalID)
	assert.Equal(t, "bare", observed.Name)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "us-gov-west-1", *observed.Region)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"name": "bare",
		"protocol": "REST",
		"endpoint_type": ""
	}`, string(raw))
}

func TestMapAPIGatewayRestAPI_RejectsMissingID(t *testing.T) {
	t.Parallel()

	err := itam.MapAPIGatewayMissingIDForTest()

	require.Error(t, err)
	assert.ErrorContains(t, err, "missing id")
}

func TestMapAPIGatewayRestAPI_RejectsMissingName(t *testing.T) {
	t.Parallel()

	err := itam.MapAPIGatewayMissingNameForTest()

	require.Error(t, err)
	assert.ErrorContains(t, err, "missing name")
}

func TestAPIGatewayConfiguration_IgnoresUnknownFields(t *testing.T) {
	t.Parallel()

	var configuration itam.APIGatewayRestAPIConfiguration

	err := json.Unmarshal([]byte(`{"name":"public","unknown":1}`), &configuration)

	require.NoError(t, err)
	assert.Equal(t, "public", configuration.Name)
	assert.Empty(t, configuration.Protocol)
	assert.Empty(t, configuration.EndpointType)
}
