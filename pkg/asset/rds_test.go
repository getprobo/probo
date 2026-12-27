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

package asset_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/asset"
)

func TestMapRDSInstance_UsesInstanceFields(t *testing.T) {
	t.Parallel()

	observed, err := asset.MapRDSForTest()
	require.NoError(t, err)

	assert.Equal(t, "arn:aws:rds:us-east-1:123456789012:db:app", observed.ExternalID)
	assert.Equal(t, "app", observed.Name)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "us-east-1", *observed.Region)
	assert.Equal(t, asset.RDSDBInstanceSchemaVersion, observed.SchemaVersion)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"engine": "postgres",
		"engine_version": "16.3",
		"class": "db.t3.micro",
		"status": "available",
		"publicly_accessible": true,
		"storage_encrypted": true,
		"multi_az": true,
		"endpoint_host": "app.example.us-east-1.rds.amazonaws.com"
	}`, string(raw))
}

func TestMapRDSInstance_FillsAbsentFields(t *testing.T) {
	t.Parallel()

	observed, err := asset.MapRDSMissingOptionalFieldsForTest()
	require.NoError(t, err)

	assert.Equal(t, "bare", observed.Name)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "eu-west-1", *observed.Region)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"engine": "",
		"engine_version": "",
		"class": "",
		"status": "",
		"publicly_accessible": false,
		"storage_encrypted": false,
		"multi_az": false,
		"endpoint_host": ""
	}`, string(raw))
}

func TestMapRDSInstance_RejectsMissingARN(t *testing.T) {
	t.Parallel()

	err := asset.MapRDSMissingARNForTest()

	require.Error(t, err)
	assert.ErrorContains(t, err, "missing ARN")
}

func TestMapRDSInstance_RejectsMissingIdentifier(t *testing.T) {
	t.Parallel()

	err := asset.MapRDSMissingIdentifierForTest()

	require.Error(t, err)
	assert.ErrorContains(t, err, "missing identifier")
}

func TestMapRDSSnapshot_UsesSnapshotFields(t *testing.T) {
	t.Parallel()

	observed, err := asset.MapRDSSnapshotForTest()
	require.NoError(t, err)

	assert.Equal(t, "arn:aws:rds:us-east-1:123456789012:snapshot:probo-audit", observed.ExternalID)
	assert.Equal(t, "probo-audit", observed.Name)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "us-east-1", *observed.Region)
	assert.Equal(t, asset.RDSDBSnapshotSchemaVersion, observed.SchemaVersion)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"engine": "postgres",
		"engine_version": "16.3",
		"status": "available",
		"snapshot_type": "manual",
		"allocated_storage": 20,
		"encrypted": true,
		"db_instance_identifier": "seed-app",
		"snapshot_create_time": "2026-03-01T12:00:00.123Z"
	}`, string(raw))
}

func TestMapRDSSnapshot_FillsAbsentFields(t *testing.T) {
	t.Parallel()

	observed, err := asset.MapRDSSnapshotMissingOptionalFieldsForTest()
	require.NoError(t, err)

	assert.Equal(t, "bare", observed.Name)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "eu-west-1", *observed.Region)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"engine": "",
		"engine_version": "",
		"status": "",
		"snapshot_type": "",
		"allocated_storage": 0,
		"encrypted": false,
		"db_instance_identifier": "",
		"snapshot_create_time": ""
	}`, string(raw))
}

func TestMapRDSSnapshot_RejectsMissingARN(t *testing.T) {
	t.Parallel()

	err := asset.MapRDSSnapshotMissingARNForTest()

	require.Error(t, err)
	assert.ErrorContains(t, err, "missing ARN")
}

func TestMapRDSSnapshot_RejectsMissingIdentifier(t *testing.T) {
	t.Parallel()

	err := asset.MapRDSSnapshotMissingIdentifierForTest()

	require.Error(t, err)
	assert.ErrorContains(t, err, "missing identifier")
}

func TestMapRDSSubnetGroup_UsesGroupFields(t *testing.T) {
	t.Parallel()

	observed, err := asset.MapRDSSubnetGroupForTest()
	require.NoError(t, err)

	assert.Equal(t, "arn:aws:rds:us-east-1:123456789012:subgrp:probo-audit", observed.ExternalID)
	assert.Equal(t, "probo-audit", observed.Name)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "us-east-1", *observed.Region)
	assert.Equal(t, asset.RDSDBSubnetGroupSchemaVersion, observed.SchemaVersion)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"description": "probo-audit",
		"status": "Complete",
		"vpc_id": "vpc-abc",
		"subnet_ids": ["subnet-aaa", "subnet-bbb"]
	}`, string(raw))
}

func TestMapRDSSubnetGroup_FillsAbsentFields(t *testing.T) {
	t.Parallel()

	observed, err := asset.MapRDSSubnetGroupMissingOptionalFieldsForTest()
	require.NoError(t, err)

	assert.Equal(t, "bare", observed.Name)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "eu-west-1", *observed.Region)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"description": "",
		"status": "",
		"vpc_id": "",
		"subnet_ids": []
	}`, string(raw))
}

func TestMapRDSSubnetGroup_RejectsMissingARN(t *testing.T) {
	t.Parallel()

	err := asset.MapRDSSubnetGroupMissingARNForTest()

	require.Error(t, err)
	assert.ErrorContains(t, err, "missing ARN")
}

func TestMapRDSSubnetGroup_RejectsMissingName(t *testing.T) {
	t.Parallel()

	err := asset.MapRDSSubnetGroupMissingNameForTest()

	require.Error(t, err)
	assert.ErrorContains(t, err, "missing name")
}

func TestRDSSubnetGroupConfiguration_IgnoresUnknownFields(t *testing.T) {
	t.Parallel()

	var configuration asset.RDSDBSubnetGroupConfiguration

	err := json.Unmarshal([]byte(`{"vpc_id":"vpc-abc","unknown":1}`), &configuration)

	require.NoError(t, err)
	assert.Equal(t, "vpc-abc", configuration.VpcID)
	assert.Empty(t, configuration.SubnetIDs)
}

func TestMapRDSParameterGroup_UsesGroupFields(t *testing.T) {
	t.Parallel()

	observed, err := asset.MapRDSParameterGroupForTest()
	require.NoError(t, err)

	assert.Equal(t, "arn:aws:rds:us-east-1:123456789012:pg:probo-audit", observed.ExternalID)
	assert.Equal(t, "probo-audit", observed.Name)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "us-east-1", *observed.Region)
	assert.Equal(t, asset.RDSDBParameterGroupSchemaVersion, observed.SchemaVersion)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"family": "postgres16",
		"description": "probo-audit"
	}`, string(raw))
}

func TestMapRDSParameterGroup_FillsAbsentFields(t *testing.T) {
	t.Parallel()

	observed, err := asset.MapRDSParameterGroupMissingOptionalFieldsForTest()
	require.NoError(t, err)

	assert.Equal(t, "bare", observed.Name)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "eu-west-1", *observed.Region)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"family": "",
		"description": ""
	}`, string(raw))
}

func TestMapRDSParameterGroup_RejectsMissingARN(t *testing.T) {
	t.Parallel()

	err := asset.MapRDSParameterGroupMissingARNForTest()

	require.Error(t, err)
	assert.ErrorContains(t, err, "missing ARN")
}

func TestMapRDSParameterGroup_RejectsMissingName(t *testing.T) {
	t.Parallel()

	err := asset.MapRDSParameterGroupMissingNameForTest()

	require.Error(t, err)
	assert.ErrorContains(t, err, "missing name")
}

func TestRDSParameterGroupConfiguration_IgnoresUnknownFields(t *testing.T) {
	t.Parallel()

	var configuration asset.RDSDBParameterGroupConfiguration

	err := json.Unmarshal([]byte(`{"family":"postgres16","unknown":1}`), &configuration)

	require.NoError(t, err)
	assert.Equal(t, "postgres16", configuration.Family)
	assert.Empty(t, configuration.Description)
}

func TestMapRDSAutomatedBackup_UsesBackupFields(t *testing.T) {
	t.Parallel()

	observed, err := asset.MapRDSAutomatedBackupForTest()
	require.NoError(t, err)

	assert.Equal(t, "arn:aws:rds:us-east-1:123456789012:auto-backup:ab-probo", observed.ExternalID)
	assert.Equal(t, "seed-app", observed.Name)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "us-east-1", *observed.Region)
	assert.Equal(t, asset.RDSDBAutomatedBackupSchemaVersion, observed.SchemaVersion)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"engine": "postgres",
		"engine_version": "16.3",
		"status": "active",
		"backup_retention_period": 7,
		"allocated_storage": 20,
		"encrypted": true,
		"db_instance_identifier": "seed-app"
	}`, string(raw))
}

func TestMapRDSAutomatedBackup_FillsAbsentFields(t *testing.T) {
	t.Parallel()

	observed, err := asset.MapRDSAutomatedBackupMissingOptionalFieldsForTest()
	require.NoError(t, err)

	assert.Equal(t, "bare", observed.Name)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "eu-west-1", *observed.Region)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"engine": "",
		"engine_version": "",
		"status": "",
		"backup_retention_period": 0,
		"allocated_storage": 0,
		"encrypted": false,
		"db_instance_identifier": "bare"
	}`, string(raw))
}

func TestMapRDSAutomatedBackup_RejectsMissingARN(t *testing.T) {
	t.Parallel()

	err := asset.MapRDSAutomatedBackupMissingARNForTest()

	require.Error(t, err)
	assert.ErrorContains(t, err, "missing ARN")
}

func TestMapRDSAutomatedBackup_RejectsMissingIdentifier(t *testing.T) {
	t.Parallel()

	err := asset.MapRDSAutomatedBackupMissingIdentifierForTest()

	require.Error(t, err)
	assert.ErrorContains(t, err, "missing identifier")
}

func TestRDSAutomatedBackupConfiguration_IgnoresUnknownFields(t *testing.T) {
	t.Parallel()

	var configuration asset.RDSDBAutomatedBackupConfiguration

	err := json.Unmarshal([]byte(`{"status":"active","unknown":1}`), &configuration)

	require.NoError(t, err)
	assert.Equal(t, "active", configuration.Status)
	assert.False(t, configuration.Encrypted)
	assert.Empty(t, configuration.Engine)
}

func TestRDSSnapshotConfiguration_IgnoresUnknownFields(t *testing.T) {
	t.Parallel()

	var configuration asset.RDSDBSnapshotConfiguration

	err := json.Unmarshal([]byte(`{"engine":"postgres","unknown":1}`), &configuration)

	require.NoError(t, err)
	assert.Equal(t, "postgres", configuration.Engine)
	assert.False(t, configuration.Encrypted)
	assert.Empty(t, configuration.SnapshotCreateTime)
}

func TestRDSConfiguration_IgnoresUnknownFields(t *testing.T) {
	t.Parallel()

	var configuration asset.RDSDBInstanceConfiguration

	err := json.Unmarshal([]byte(`{"engine":"postgres","unknown":1}`), &configuration)

	require.NoError(t, err)
	assert.Equal(t, "postgres", configuration.Engine)
	assert.False(t, configuration.MultiAZ)
	assert.Empty(t, configuration.EndpointHost)
}
