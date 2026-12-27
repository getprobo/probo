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

	"github.com/aws/aws-sdk-go-v2/service/rds"
	"github.com/aws/aws-sdk-go-v2/service/rds/types"
	aws "go.probo.inc/probo/pkg/cloud/aws"
)

func ListRDSDBAutomatedBackups(
	ctx context.Context,
	session *aws.Session,
) ([]AssetObservation, error) {
	if session == nil {
		return nil, fmt.Errorf("cannot list RDS automated backups: missing session")
	}

	regions, err := enabledRegions(ctx, session)
	if err != nil {
		return nil, err
	}

	listed, err := listByRegion(
		ctx,
		regions,
		func(ctx context.Context, region string) ([]types.DBInstanceAutomatedBackup, error) {
			backups, err := listRDSDBAutomatedBackupsInRegion(ctx, session, region)
			if err != nil {
				return nil, fmt.Errorf("cannot list RDS automated backups in %s: %w", region, err)
			}

			return backups, nil
		},
	)
	if err != nil {
		return nil, err
	}

	if everyRegionDenied(len(regions), len(listed)) {
		return nil, fmt.Errorf("cannot list RDS automated backups: access denied")
	}

	observed := make([]AssetObservation, 0)

	for _, page := range listed {
		for _, backup := range page.items {
			item, err := mapRDSDBAutomatedBackup(page.region, backup)
			if err != nil {
				return nil, err
			}

			observed = append(observed, item)
		}
	}

	return observed, nil
}

func listRDSDBAutomatedBackupsInRegion(
	ctx context.Context,
	session *aws.Session,
	region string,
) ([]types.DBInstanceAutomatedBackup, error) {
	client := rds.NewFromConfig(session.Config(), func(options *rds.Options) {
		options.Region = region
	})

	return collectPages(
		ctx,
		maxAssetListPages,
		func(ctx context.Context, marker *string) ([]types.DBInstanceAutomatedBackup, bool, *string, error) {
			out, err := client.DescribeDBInstanceAutomatedBackups(
				ctx,
				&rds.DescribeDBInstanceAutomatedBackupsInput{Marker: marker},
			)
			if err != nil {
				return nil, false, nil, fmt.Errorf("cannot list RDS automated backups: %w", err)
			}

			if out == nil {
				return nil, false, nil, nil
			}

			truncated, next := pageToken(out.Marker)

			return out.DBInstanceAutomatedBackups, truncated, next, nil
		},
	)
}

func mapRDSDBAutomatedBackup(
	region string,
	item types.DBInstanceAutomatedBackup,
) (AssetObservation, error) {
	if item.DBInstanceAutomatedBackupsArn == nil || *item.DBInstanceAutomatedBackupsArn == "" {
		return AssetObservation{}, fmt.Errorf("cannot map RDS automated backup: missing ARN")
	}

	if item.DBInstanceIdentifier == nil || *item.DBInstanceIdentifier == "" {
		return AssetObservation{}, fmt.Errorf("cannot map RDS automated backup: missing identifier")
	}

	return AssetObservation{
		ExternalID: *item.DBInstanceAutomatedBackupsArn,
		Name:       *item.DBInstanceIdentifier,
		Region:     new(region),
		Configuration: RDSDBAutomatedBackupConfiguration{
			Engine:                stringOrEmpty(item.Engine),
			EngineVersion:         stringOrEmpty(item.EngineVersion),
			Status:                stringOrEmpty(item.Status),
			BackupRetentionPeriod: int32OrZero(item.BackupRetentionPeriod),
			AllocatedStorage:      int32OrZero(item.AllocatedStorage),
			Encrypted:             boolOrFalse(item.Encrypted),
			DBInstanceIdentifier:  stringOrEmpty(item.DBInstanceIdentifier),
		},
		SchemaVersion: RDSDBAutomatedBackupSchemaVersion,
		Tags:          rdsAssetTags(item.TagList),
	}, nil
}
