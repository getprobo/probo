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
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	awssdk "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
	"go.gearno.de/kit/worker"
	"go.probo.inc/probo/internal/test"
	"go.probo.inc/probo/pkg/accessreview/drivers"
	inventory "go.probo.inc/probo/pkg/asset"
	"go.probo.inc/probo/pkg/cloud"
	aws "go.probo.inc/probo/pkg/cloud/aws"
	cloudazure "go.probo.inc/probo/pkg/cloud/azure"
	"go.probo.inc/probo/pkg/connector"
	"go.probo.inc/probo/pkg/connectorprotocol"
	"go.probo.inc/probo/pkg/connectorprotocol/provider"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/crypto/cipher"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/identityfederation"
	"go.probo.inc/probo/pkg/mail"
	"go.probo.inc/probo/pkg/page"
)

func TestAssetSync_ImportsAWSTags(t *testing.T) {
	t.Parallel()

	seeded := seedAWSAccount(t)
	require.NoError(t, seeded.pg.WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		_, err := conn.Exec(
			ctx,
			`UPDATE connector_accounts SET name = $2 WHERE id = $1`,
			seeded.account.ID,
			"Finance",
		)

		return err
	}))

	externalID := "arn:aws:ec2:us-east-1:222222222222:instance/i-tags"
	region := "us-east-1"
	listers := map[string]func(context.Context, *aws.Session) ([]inventory.AssetObservation, error){
		inventory.EC2InstanceKind: observations(inventory.AssetObservation{
			ExternalID:    externalID,
			Name:          "web",
			Region:        &region,
			Configuration: inventory.EC2InstanceConfiguration{State: "running"},
			SchemaVersion: inventory.EC2InstanceSchemaVersion,
			Tags: []inventory.AssetTag{
				{Key: "Environment", Value: "prod"},
				{Key: "Team", Value: "web"},
			},
		}),
	}

	syncAccount(t, seeded, listers)

	asset := loadDiscovered(t, seeded, inventory.EC2InstanceKind, externalID)
	assert.ElementsMatch(
		t,
		[]string{
			"aws/Environment:prod",
			"aws/Team:web",
			"aws/region:us-east-1",
			"aws/account:222222222222",
		},
		loadAssetTagNames(t, seeded, asset.ID),
	)
	added, removed := tagChangeNames(loadAssetChangeEvents(t, seeded, asset.ID))
	assert.ElementsMatch(
		t,
		[]string{
			"aws/Environment:prod",
			"aws/Team:web",
			"aws/region:us-east-1",
			"aws/account:222222222222",
		},
		added,
	)
	assert.Empty(t, removed)
	firstEvents := loadAssetChangeEvents(t, seeded, asset.ID)
	assert.Equal(t, 1, countTagChangeEvents(firstEvents))
	assertImportedTagEvents(t, firstEvents)

	now := time.Now()
	kept := &coredata.Tag{
		ID:             gid.New(seeded.account.ID.TenantID(), coredata.TagEntityType),
		OrganizationID: seeded.account.OrganizationID,
		Name:           "kept",
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	assignment := &coredata.TagAssignment{
		ID:             gid.New(seeded.account.ID.TenantID(), coredata.TagAssignmentEntityType),
		OrganizationID: seeded.account.OrganizationID,
		ResourceID:     asset.ID,
		TagID:          kept.ID,
		CreatedAt:      now,
	}
	require.NoError(t, seeded.pg.WithTx(t.Context(), func(ctx context.Context, conn pg.Tx) error {
		if err := kept.Insert(ctx, conn, seeded.scope); err != nil {
			return err
		}

		return assignment.Insert(ctx, conn, seeded.scope)
	}))

	makeAccountDue(t, seeded)

	listers[inventory.EC2InstanceKind] = observations(inventory.AssetObservation{
		ExternalID:    externalID,
		Name:          "web",
		Region:        &region,
		Configuration: inventory.EC2InstanceConfiguration{State: "running"},
		SchemaVersion: inventory.EC2InstanceSchemaVersion,
		Tags: []inventory.AssetTag{
			{Key: "Environment", Value: "dev"},
		},
	})
	syncAccount(t, seeded, listers)

	assert.ElementsMatch(
		t,
		[]string{
			"aws/Environment:dev",
			"aws/region:us-east-1",
			"aws/account:222222222222",
			"kept",
		},
		loadAssetTagNames(t, seeded, asset.ID),
	)
	secondEvents := loadAssetChangeEvents(t, seeded, asset.ID)
	assert.Equal(t, 2, countTagChangeEvents(secondEvents))
	added, removed = tagChangeNames(secondEvents)
	assert.ElementsMatch(
		t,
		[]string{
			"aws/Environment:prod",
			"aws/Environment:dev",
			"aws/Team:web",
			"aws/region:us-east-1",
			"aws/account:222222222222",
		},
		added,
	)
	assert.ElementsMatch(t, []string{"aws/Environment:prod", "aws/Team:web"}, removed)

	var sawKept bool

	for _, event := range secondEvents {
		after := tagPayloadNames(event.After)
		if !slices.Contains(after, "aws/Environment:dev") {
			continue
		}

		before := tagPayloadNames(event.Before)
		assert.Contains(t, before, "kept")
		assert.Contains(t, after, "kept")
		assert.Contains(t, before, "aws/account:222222222222")
		assert.Contains(t, after, "aws/account:222222222222")

		sawKept = true
	}

	assert.True(t, sawKept)

	makeAccountDue(t, seeded)
	syncAccount(t, seeded, listers)

	thirdEvents := loadAssetChangeEvents(t, seeded, asset.ID)
	assert.Equal(t, 2, countTagChangeEvents(thirdEvents))
	added, removed = tagChangeNames(thirdEvents)
	assert.ElementsMatch(
		t,
		[]string{
			"aws/Environment:prod",
			"aws/Environment:dev",
			"aws/Team:web",
			"aws/region:us-east-1",
			"aws/account:222222222222",
		},
		added,
	)
	assert.ElementsMatch(t, []string{"aws/Environment:prod", "aws/Team:web"}, removed)
}

func TestAssetSync_ImportsAzureTags(t *testing.T) {
	t.Parallel()

	seeded := seedAzureAccount(t)
	region := "westeurope"
	externalID := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Compute/virtualMachines/web"
	handler := inventory.NewAssetSyncHandlerWithAzureListersForTest(
		seeded.pg,
		seeded.opener,
		map[string]func(context.Context, *cloudazure.Session) ([]inventory.AssetObservation, error){
			inventory.VirtualMachineKind: func(context.Context, *cloudazure.Session) ([]inventory.AssetObservation, error) {
				return []inventory.AssetObservation{{
					ExternalID:    externalID,
					Name:          "web",
					Region:        &region,
					Configuration: map[string]string{"vm_size": "Standard_B1s"},
					SchemaVersion: inventory.VirtualMachineSchemaVersion,
					Tags:          []inventory.AssetTag{{Key: "Environment", Value: "prod"}},
				}}, nil
			},
		},
	)
	_, err := inventory.SyncAccountForTest(handler, t.Context(), seeded.account.ID)
	require.NoError(t, err)

	asset := loadDiscovered(t, seeded, inventory.VirtualMachineKind, externalID)
	names := loadAssetTagNames(t, seeded, asset.ID)
	assert.ElementsMatch(
		t,
		[]string{
			"azure/Environment:prod",
			"azure/region:westeurope",
			"azure/account:11111111-1111-1111-1111-111111111111",
		},
		names,
	)

	for _, name := range names {
		assert.False(t, strings.HasPrefix(name, "aws/"), name)
	}
}

func TestAssetSync_GitHubRepository(t *testing.T) {
	t.Parallel()

	seeded := seedGitHubAccount(t)
	externalID := "1296269"
	handler := inventory.NewAssetSyncHandlerWithGitHubListersForTest(
		seeded.pg,
		seeded.opener,
		map[string]func(context.Context, *http.Client, string) ([]inventory.AssetObservation, error){
			inventory.GitHubRepositoryKind: func(
				_ context.Context,
				client *http.Client,
				apiBase string,
			) ([]inventory.AssetObservation, error) {
				assert.NotNil(t, client)
				assert.Equal(t, "https://api.github.com", apiBase)

				return []inventory.AssetObservation{{
					ExternalID: externalID,
					Name:       "acme/app",
					Configuration: inventory.GitHubRepositoryConfiguration{
						Visibility:        "private",
						DefaultBranch:     "main",
						Private:           true,
						ActionSecretNames: []string{"GHA_TOKEN"},
					},
					SchemaVersion: inventory.GitHubRepositorySchemaVersion,
					Tags:          []inventory.AssetTag{{Key: "topic", Value: "payments"}},
				}}, nil
			},
		},
	)
	_, err := inventory.SyncAccountForTest(handler, t.Context(), seeded.account.ID)
	require.NoError(t, err)

	asset := loadDiscovered(t, seeded, inventory.GitHubRepositoryKind, externalID)
	assert.Equal(t, "acme/app", asset.Name)
	assert.Nil(t, asset.Region)
	assert.Contains(t, string(asset.Configuration), "GHA_TOKEN")
	assert.NotContains(t, string(asset.Configuration), "value")
	names := loadAssetTagNames(t, seeded, asset.ID)
	assert.ElementsMatch(t, []string{"gh/topic:payments", "gh/account:42"}, names)

	seen := *asset.LastSeenAt

	makeAccountDue(t, seeded)
	failed := inventory.NewAssetSyncHandlerWithGitHubListersForTest(
		seeded.pg,
		seeded.opener,
		map[string]func(context.Context, *http.Client, string) ([]inventory.AssetObservation, error){
			inventory.GitHubRepositoryKind: func(context.Context, *http.Client, string) ([]inventory.AssetObservation, error) {
				return nil, fmt.Errorf("denied secret-token")
			},
		},
	)
	_, err = inventory.SyncAccountForTest(failed, t.Context(), seeded.account.ID)
	require.NoError(t, err)

	kept := loadDiscovered(t, seeded, inventory.GitHubRepositoryKind, externalID)
	sync := loadLatestSync(t, seeded)
	require.NotNil(t, kept.LastSeenAt)
	assert.True(t, kept.LastSeenAt.Equal(seen))
	assert.Equal(t, "acme/app", kept.Name)
	assert.JSONEq(t, string(asset.Configuration), string(kept.Configuration))
	assert.Equal(t, coredata.AssetSyncStatusFailed, sync.Status)
	require.NotNil(t, sync.Error)
	assert.Equal(t, inventory.AssetSyncFailureMessageForTest(), *sync.Error)
	assert.NotContains(t, *sync.Error, "secret-token")
	assert.NotContains(t, sync.CompletedKinds, inventory.GitHubRepositoryKind)
}

func TestAssetSync_RecordsDiscoveredRow(t *testing.T) {
	t.Parallel()

	seeded := seedAWSAccount(t)
	externalID := "arn:aws:cloudfront::222222222222:distribution/E1"
	region := "us-east-1"

	syncAccount(
		t,
		seeded,
		map[string]func(context.Context, *aws.Session) ([]inventory.AssetObservation, error){
			inventory.CloudFrontDistributionKind: observations(
				inventory.AssetObservation{
					ExternalID: externalID,
					Name:       "cdn",
					Region:     &region,
					Configuration: inventory.CloudFrontDistributionConfiguration{
						DomainName:         "d.cloudfront.net",
						Enabled:            true,
						Status:             "Deployed",
						PriceClass:         "PriceClass_100",
						DefaultCertificate: true,
					},
					SchemaVersion: inventory.CloudFrontDistributionSchemaVersion,
				},
			),
		},
	)

	asset := loadDiscovered(t, seeded, inventory.CloudFrontDistributionKind, externalID)
	sync := loadLatestSync(t, seeded)

	assert.Equal(t, 1, asset.Amount)
	assert.Equal(t, coredata.AssetTypeVirtual, asset.AssetType)
	assert.Equal(t, coredata.AssetStatusActive, asset.Status)
	require.NotNil(t, asset.ConnectorID)
	assert.Equal(t, seeded.account.ConnectorID, *asset.ConnectorID)
	assert.NotEqual(t, seeded.account.ID, *asset.ConnectorID)
	require.NotNil(t, asset.ConnectorAccountID)
	assert.Equal(t, seeded.account.ID, *asset.ConnectorAccountID)
	assert.Nil(t, asset.OwnerID)
	assert.Nil(t, asset.DataTypesStored)
	assert.Equal(t, "cdn", asset.Name)
	require.NotNil(t, asset.DisplayName)
	assert.Equal(t, "cdn", *asset.DisplayName)
	require.NotNil(t, asset.Kind)
	assert.Equal(t, inventory.CloudFrontDistributionKind, *asset.Kind)
	require.NotNil(t, asset.LastSeenAt)
	assert.Equal(t, coredata.AssetSyncStatusSucceeded, sync.Status)
	assert.Nil(t, sync.Error)
	assert.Equal(t, awsSyncKinds(), sync.CompletedKinds)
	assert.Contains(t, string(asset.Configuration), "d.cloudfront.net")
}

func TestAssetSync_RefreshKeepsManualFields(t *testing.T) {
	t.Parallel()

	seeded := seedAWSAccount(t)
	externalID := "arn:aws:ec2:us-east-1:222222222222:instance/i-1"
	region := "us-east-1"
	listers := map[string]func(context.Context, *aws.Session) ([]inventory.AssetObservation, error){
		inventory.EC2InstanceKind: observations(inventory.AssetObservation{
			ExternalID:    externalID,
			Name:          "web",
			Region:        &region,
			Configuration: inventory.EC2InstanceConfiguration{InstanceType: "t3.micro", State: "running"},
			SchemaVersion: inventory.EC2InstanceSchemaVersion,
		}),
	}

	syncAccount(t, seeded, listers)

	asset := loadDiscovered(t, seeded, inventory.EC2InstanceKind, externalID)
	ownerID := insertOwner(t, seeded)
	dataTypes := "customer records"
	seen := time.Now().Add(-time.Hour).UTC().Truncate(time.Microsecond)
	setManualFields(t, seeded, asset.ID, ownerID, 4, dataTypes, coredata.AssetStatusDeactivated, seen)
	makeAccountDue(t, seeded)

	listers[inventory.EC2InstanceKind] = observations(inventory.AssetObservation{
		ExternalID:    externalID,
		Name:          "web-renamed",
		Region:        &region,
		Configuration: inventory.EC2InstanceConfiguration{InstanceType: "t3.small", State: "running"},
		SchemaVersion: inventory.EC2InstanceSchemaVersion,
	})
	syncAccount(t, seeded, listers)

	refreshed := loadDiscovered(t, seeded, inventory.EC2InstanceKind, externalID)

	assert.Equal(t, asset.ID, refreshed.ID)
	assert.Equal(t, 4, refreshed.Amount)
	require.NotNil(t, refreshed.OwnerID)
	assert.Equal(t, ownerID, *refreshed.OwnerID)
	require.NotNil(t, refreshed.DataTypesStored)
	assert.Equal(t, dataTypes, *refreshed.DataTypesStored)
	assert.Equal(t, coredata.AssetStatusDeactivated, refreshed.Status)
	assert.Equal(t, "web-renamed", refreshed.Name)
	require.NotNil(t, refreshed.DisplayName)
	assert.Equal(t, "web-renamed", *refreshed.DisplayName)
	require.NotNil(t, refreshed.LastSeenAt)
	assert.True(t, refreshed.LastSeenAt.After(seen))
	assert.Contains(t, string(refreshed.Configuration), "t3.small")
}

func TestAssetSync_RenameSetsDisplayName(t *testing.T) {
	t.Parallel()

	seeded := seedAWSAccount(t)
	externalID := "arn:aws:ec2:us-east-1:222222222222:instance/i-display-name"
	region := "us-east-1"
	syncAccount(t, seeded, map[string]func(context.Context, *aws.Session) ([]inventory.AssetObservation, error){
		inventory.EC2InstanceKind: observations(inventory.AssetObservation{
			ExternalID:    externalID,
			Name:          "web",
			Region:        &region,
			Configuration: inventory.EC2InstanceConfiguration{InstanceType: "t3.micro", State: "running"},
			SchemaVersion: inventory.EC2InstanceSchemaVersion,
		}),
	})

	discovered := loadDiscovered(t, seeded, inventory.EC2InstanceKind, externalID)
	assert.Equal(t, "web", discovered.Name)
	require.NotNil(t, discovered.DisplayName)
	assert.Equal(t, "web", *discovered.DisplayName)

	same := updateAsset(t, seeded, discovered.ID, inventory.UpdateAssetRequest{
		Name:   new("web"),
		Amount: new(4),
	})
	assert.Equal(t, "web", same.Name)
	require.NotNil(t, same.DisplayName)
	assert.Equal(t, "web", *same.DisplayName)
	assert.Equal(t, 4, same.Amount)

	renamed := updateAsset(t, seeded, discovered.ID, inventory.UpdateAssetRequest{
		Name: new("Web server"),
	})
	assert.Equal(t, "web", renamed.Name)
	require.NotNil(t, renamed.DisplayName)
	assert.Equal(t, "Web server", *renamed.DisplayName)

	reloaded := loadDiscovered(t, seeded, inventory.EC2InstanceKind, externalID)
	assert.Equal(t, "web", reloaded.Name)
	require.NotNil(t, reloaded.DisplayName)
	assert.Equal(t, "Web server", *reloaded.DisplayName)

	again := updateAsset(t, seeded, discovered.ID, inventory.UpdateAssetRequest{
		Name: new("Web server"),
	})
	require.NotNil(t, again.DisplayName)
	assert.Equal(t, "Web server", *again.DisplayName)
	assert.Equal(t, "web", again.Name)

	replaced := updateAsset(t, seeded, discovered.ID, inventory.UpdateAssetRequest{
		Name: new("web"),
	})
	assert.Equal(t, "web", replaced.Name)
	require.NotNil(t, replaced.DisplayName)
	assert.Equal(t, "web", *replaced.DisplayName)
}

func TestAssetSync_CloudRenameKeepsDisplayName(t *testing.T) {
	t.Parallel()

	seeded := seedAWSAccount(t)
	externalID := "arn:aws:ec2:us-east-1:222222222222:instance/i-keep-display"
	region := "us-east-1"
	listers := map[string]func(context.Context, *aws.Session) ([]inventory.AssetObservation, error){
		inventory.EC2InstanceKind: observations(inventory.AssetObservation{
			ExternalID:    externalID,
			Name:          "web",
			Region:        &region,
			Configuration: inventory.EC2InstanceConfiguration{InstanceType: "t3.micro", State: "running"},
			SchemaVersion: inventory.EC2InstanceSchemaVersion,
		}),
	}

	syncAccount(t, seeded, listers)
	discovered := loadDiscovered(t, seeded, inventory.EC2InstanceKind, externalID)
	require.NotNil(t, discovered.LastSeenAt)
	updateAsset(t, seeded, discovered.ID, inventory.UpdateAssetRequest{
		Name: new("Web server"),
	})

	makeAccountDue(t, seeded)

	nextRegion := "eu-west-1"
	listers[inventory.EC2InstanceKind] = observations(inventory.AssetObservation{
		ExternalID:    externalID,
		Name:          "web-renamed",
		Region:        &nextRegion,
		Configuration: inventory.EC2InstanceConfiguration{InstanceType: "t3.small", State: "running"},
		SchemaVersion: inventory.EC2InstanceSchemaVersion,
	})
	syncAccount(t, seeded, listers)

	refreshed := loadDiscovered(t, seeded, inventory.EC2InstanceKind, externalID)
	assert.Equal(t, discovered.ID, refreshed.ID)
	assert.Equal(t, "web-renamed", refreshed.Name)
	require.NotNil(t, refreshed.DisplayName)
	assert.Equal(t, "Web server", *refreshed.DisplayName)
	require.NotNil(t, refreshed.Region)
	assert.Equal(t, "eu-west-1", *refreshed.Region)
	assert.Contains(t, string(refreshed.Configuration), "t3.small")
	require.NotNil(t, refreshed.LastSeenAt)
	assert.True(t, refreshed.LastSeenAt.After(*discovered.LastSeenAt))

	makeAccountDue(t, seeded)

	listers[inventory.EC2InstanceKind] = observations(inventory.AssetObservation{
		ExternalID:    externalID,
		Name:          "web-renamed-again",
		Region:        &nextRegion,
		Configuration: inventory.EC2InstanceConfiguration{InstanceType: "m5.large", State: "stopped"},
		SchemaVersion: inventory.EC2InstanceSchemaVersion,
	})
	syncAccount(t, seeded, listers)

	again := loadDiscovered(t, seeded, inventory.EC2InstanceKind, externalID)
	assert.Equal(t, "web-renamed-again", again.Name)
	require.NotNil(t, again.DisplayName)
	assert.Equal(t, "Web server", *again.DisplayName)
	assert.Contains(t, string(again.Configuration), "m5.large")

	events := loadAssetChangeEvents(t, seeded, discovered.ID)

	var manual, syncRefreshes int

	for _, event := range events {
		after := string(event.After)
		if event.AssetSyncID == nil {
			manual++

			assert.Contains(t, after, `"display_name"`)
			assert.NotContains(t, after, `"name"`)

			continue
		}

		if event.ChangeType == coredata.AssetChangeTypeCreated {
			continue
		}

		if !strings.Contains(after, `"name"`) && !strings.Contains(after, "last_seen_at") {
			continue
		}

		syncRefreshes++

		assert.Contains(t, after, `"name"`)
		assert.NotContains(t, after, `"display_name"`)
		assert.Contains(t, after, "last_seen_at")
	}

	assert.Equal(t, 1, manual)
	assert.Equal(t, 2, syncRefreshes)

	matched := updateAsset(t, seeded, discovered.ID, inventory.UpdateAssetRequest{
		Name: new("web-renamed-again"),
	})
	require.NotNil(t, matched.DisplayName)
	assert.Equal(t, "web-renamed-again", matched.Name)
	assert.Equal(t, "web-renamed-again", *matched.DisplayName)

	makeAccountDue(t, seeded)

	listers[inventory.EC2InstanceKind] = observations(inventory.AssetObservation{
		ExternalID:    externalID,
		Name:          "web-final",
		Region:        &nextRegion,
		Configuration: inventory.EC2InstanceConfiguration{InstanceType: "m5.large", State: "stopped"},
		SchemaVersion: inventory.EC2InstanceSchemaVersion,
	})
	syncAccount(t, seeded, listers)

	resumed := loadDiscovered(t, seeded, inventory.EC2InstanceKind, externalID)
	assert.Equal(t, "web-final", resumed.Name)
	require.NotNil(t, resumed.DisplayName)
	assert.Equal(t, "web-final", *resumed.DisplayName)
}

func TestAssetSync_SameNameSaveStillTakesCloudName(t *testing.T) {
	t.Parallel()

	seeded := seedAWSAccount(t)
	externalID := "arn:aws:ec2:us-east-1:222222222222:instance/i-same-name"
	region := "us-east-1"
	listers := map[string]func(context.Context, *aws.Session) ([]inventory.AssetObservation, error){
		inventory.EC2InstanceKind: observations(inventory.AssetObservation{
			ExternalID:    externalID,
			Name:          "web",
			Region:        &region,
			Configuration: inventory.EC2InstanceConfiguration{InstanceType: "t3.micro", State: "running"},
			SchemaVersion: inventory.EC2InstanceSchemaVersion,
		}),
	}

	syncAccount(t, seeded, listers)
	discovered := loadDiscovered(t, seeded, inventory.EC2InstanceKind, externalID)
	saved := updateAsset(t, seeded, discovered.ID, inventory.UpdateAssetRequest{
		Name:   new("web"),
		Amount: new(4),
	})
	require.NotNil(t, saved.DisplayName)
	assert.Equal(t, "web", *saved.DisplayName)
	assert.Equal(t, 4, saved.Amount)

	makeAccountDue(t, seeded)

	listers[inventory.EC2InstanceKind] = observations(inventory.AssetObservation{
		ExternalID:    externalID,
		Name:          "web-renamed",
		Region:        &region,
		Configuration: inventory.EC2InstanceConfiguration{InstanceType: "t3.small", State: "running"},
		SchemaVersion: inventory.EC2InstanceSchemaVersion,
	})
	syncAccount(t, seeded, listers)

	refreshed := loadDiscovered(t, seeded, inventory.EC2InstanceKind, externalID)
	assert.Equal(t, "web-renamed", refreshed.Name)
	require.NotNil(t, refreshed.DisplayName)
	assert.Equal(t, "web-renamed", *refreshed.DisplayName)
	assert.Equal(t, 4, refreshed.Amount)
	assert.Contains(t, string(refreshed.Configuration), "t3.small")
}

func TestAssetSync_SecondAccountUpdatesSameConnectorRow(t *testing.T) {
	t.Parallel()

	seeded := seedAWSAccount(t)
	second := addAccount(t, seeded, "333333333333")
	externalID := "arn:aws:rds:eu-west-1:222222222222:db:app"
	region := "eu-west-1"

	syncAccount(t, seeded, map[string]func(context.Context, *aws.Session) ([]inventory.AssetObservation, error){
		inventory.RDSDBInstanceKind: observations(inventory.AssetObservation{
			ExternalID:    externalID,
			Name:          "app",
			Region:        &region,
			Configuration: inventory.RDSDBInstanceConfiguration{Engine: "postgres", Status: "available"},
			SchemaVersion: inventory.RDSDBInstanceSchemaVersion,
		}),
	})
	syncAccount(t, second, map[string]func(context.Context, *aws.Session) ([]inventory.AssetObservation, error){
		inventory.RDSDBInstanceKind: observations(inventory.AssetObservation{
			ExternalID:    externalID,
			Name:          "app-from-second-account",
			Region:        &region,
			Configuration: inventory.RDSDBInstanceConfiguration{Engine: "postgres", Status: "available"},
			SchemaVersion: inventory.RDSDBInstanceSchemaVersion,
		}),
	})

	asset := loadDiscovered(t, seeded, inventory.RDSDBInstanceKind, externalID)

	assert.Equal(t, "app-from-second-account", asset.Name)
	require.NotNil(t, asset.ConnectorID)
	assert.Equal(t, seeded.account.ConnectorID, *asset.ConnectorID)
	require.NotNil(t, asset.ConnectorAccountID)
	assert.Equal(t, seeded.account.ID, *asset.ConnectorAccountID)
}

func TestAssetSync_MissingAssetKeepsLastSeen(t *testing.T) {
	t.Parallel()

	seeded := seedAWSAccount(t)
	externalID := "arn:aws:cloudfront::222222222222:distribution/E2"

	syncAccount(t, seeded, map[string]func(context.Context, *aws.Session) ([]inventory.AssetObservation, error){
		inventory.CloudFrontDistributionKind: observations(inventory.AssetObservation{
			ExternalID:    externalID,
			Name:          "old",
			Configuration: inventory.CloudFrontDistributionConfiguration{DomainName: "old.cloudfront.net"},
			SchemaVersion: inventory.CloudFrontDistributionSchemaVersion,
		}),
	})

	asset := loadDiscovered(t, seeded, inventory.CloudFrontDistributionKind, externalID)
	seen := time.Now().Add(-2 * time.Hour).UTC().Truncate(time.Microsecond)
	setLastSeen(t, seeded, asset.ID, seen)
	makeAccountDue(t, seeded)

	syncAccount(t, seeded, map[string]func(context.Context, *aws.Session) ([]inventory.AssetObservation, error){})

	kept := loadDiscovered(t, seeded, inventory.CloudFrontDistributionKind, externalID)

	require.NotNil(t, kept.LastSeenAt)
	assert.True(t, kept.LastSeenAt.Equal(seen))
	assert.Equal(t, "old", kept.Name)
}

func TestAssetSync_FailedKindDoesNotMoveLastSeen(t *testing.T) {
	t.Parallel()

	seeded := seedAWSAccount(t)
	distributionID := "arn:aws:cloudfront::222222222222:distribution/E3"
	instanceID := "arn:aws:ec2:us-east-1:222222222222:instance/i-2"
	region := "us-east-1"

	syncAccount(t, seeded, map[string]func(context.Context, *aws.Session) ([]inventory.AssetObservation, error){
		inventory.CloudFrontDistributionKind: observations(inventory.AssetObservation{
			ExternalID:    distributionID,
			Name:          "cdn",
			Configuration: inventory.CloudFrontDistributionConfiguration{DomainName: "cdn.cloudfront.net"},
			SchemaVersion: inventory.CloudFrontDistributionSchemaVersion,
		}),
		inventory.EC2InstanceKind: observations(inventory.AssetObservation{
			ExternalID:    instanceID,
			Name:          "web",
			Region:        &region,
			Configuration: inventory.EC2InstanceConfiguration{State: "running"},
			SchemaVersion: inventory.EC2InstanceSchemaVersion,
		}),
	})

	distribution := loadDiscovered(t, seeded, inventory.CloudFrontDistributionKind, distributionID)
	instance := loadDiscovered(t, seeded, inventory.EC2InstanceKind, instanceID)
	seen := time.Now().Add(-3 * time.Hour).UTC().Truncate(time.Microsecond)
	setLastSeen(t, seeded, distribution.ID, seen)
	setLastSeen(t, seeded, instance.ID, seen)
	makeAccountDue(t, seeded)

	syncAccount(t, seeded, map[string]func(context.Context, *aws.Session) ([]inventory.AssetObservation, error){
		inventory.CloudFrontDistributionKind: failingLister(fmt.Errorf("denied secret-token")),
		inventory.EC2InstanceKind: observations(inventory.AssetObservation{
			ExternalID:    instanceID,
			Name:          "web-renamed",
			Region:        &region,
			Configuration: inventory.EC2InstanceConfiguration{State: "stopped"},
			SchemaVersion: inventory.EC2InstanceSchemaVersion,
		}),
	})

	kept := loadDiscovered(t, seeded, inventory.CloudFrontDistributionKind, distributionID)
	moved := loadDiscovered(t, seeded, inventory.EC2InstanceKind, instanceID)
	sync := loadLatestSync(t, seeded)

	require.NotNil(t, kept.LastSeenAt)
	assert.True(t, kept.LastSeenAt.Equal(seen))
	assert.Equal(t, "cdn", kept.Name)
	require.NotNil(t, moved.LastSeenAt)
	assert.True(t, moved.LastSeenAt.After(seen))
	assert.Equal(t, "web-renamed", moved.Name)
	assert.Equal(t, coredata.AssetSyncStatusFailed, sync.Status)
	require.NotNil(t, sync.Error)
	assert.Equal(t, inventory.AssetSyncFailureMessageForTest(), *sync.Error)
	assert.NotContains(t, *sync.Error, "secret-token")
	assert.Equal(t, awsSyncKinds(inventory.CloudFrontDistributionKind), sync.CompletedKinds)
	assert.Equal(t, 2, countAssetChangeEvents(t, seeded, distribution.ID))

	instanceEvents := loadAssetChangeEvents(t, seeded, instance.ID)
	require.Len(t, instanceEvents, 3)
	assert.Equal(t, 1, countTagChangeEvents(instanceEvents))

	added, removed := tagChangeNames(instanceEvents)
	assert.ElementsMatch(t, []string{"aws/region:us-east-1", "aws/account:222222222222"}, added)
	assert.Empty(t, removed)

	renamed := false

	for _, event := range instanceEvents {
		if event.ChangeType == coredata.AssetChangeTypeCreated {
			continue
		}

		var payload map[string]any
		if json.Unmarshal(event.After, &payload) != nil {
			continue
		}

		if payload["name"] == "web-renamed" {
			renamed = true
		}
	}

	assert.True(t, renamed)

	_, err := inventory.ClaimAssetSyncForTest(
		inventory.NewAssetSyncHandlerWithListersForTest(seeded.pg, seeded.opener, nil),
		t.Context(),
		seeded.account.ID,
	)
	require.ErrorIs(t, err, worker.ErrNoTask)
}

func TestAssetSync_StaleFailureRetriesThenWaits(t *testing.T) {
	t.Parallel()

	seeded := seedAWSAccount(t)
	handler := inventory.NewAssetSyncHandlerWithListersForTest(seeded.pg, seeded.opener, nil)

	first, err := inventory.ClaimAssetSyncForTest(handler, t.Context(), seeded.account.ID)
	require.NoError(t, err)
	assert.Equal(t, 1, first.AttemptNumber)
	backdateSync(t, seeded, first.ID, time.Now().Add(-20*time.Minute))
	require.NoError(t, inventory.RecoverStaleAssetSyncsForTest(handler, t.Context()))

	failed := loadLatestSync(t, seeded)
	assert.Equal(t, coredata.AssetSyncStatusFailed, failed.Status)
	assert.Equal(t, 0, countOrganizationChangeEvents(t, seeded))
	require.NotNil(t, failed.Error)
	assert.Equal(t, inventory.AssetSyncStaleMessageForTest(), *failed.Error)

	second, err := inventory.ClaimAssetSyncForTest(handler, t.Context(), seeded.account.ID)
	require.NoError(t, err)
	assert.Equal(t, 2, second.AttemptNumber)
	backdateSync(t, seeded, second.ID, time.Now().Add(-20*time.Minute))
	require.NoError(t, inventory.RecoverStaleAssetSyncsForTest(handler, t.Context()))

	third, err := inventory.ClaimAssetSyncForTest(handler, t.Context(), seeded.account.ID)
	require.NoError(t, err)
	assert.Equal(t, 3, third.AttemptNumber)
	backdateSync(t, seeded, third.ID, time.Now().Add(-20*time.Minute))
	require.NoError(t, inventory.RecoverStaleAssetSyncsForTest(handler, t.Context()))

	_, err = inventory.ClaimAssetSyncForTest(handler, t.Context(), seeded.account.ID)
	require.ErrorIs(t, err, worker.ErrNoTask)

	backdateSync(t, seeded, third.ID, time.Now().Add(-25*time.Hour))

	retried, err := inventory.ClaimAssetSyncForTest(handler, t.Context(), seeded.account.ID)
	require.NoError(t, err)
	assert.Equal(t, seeded.account.ID, retried.ConnectorAccountID)
}

func TestAssetSync_SkipsOrganizationWhenInventoryDisabled(t *testing.T) {
	t.Parallel()

	seeded := seedAWSAccount(t)
	handler := inventory.NewAssetSyncHandlerWithListersForTest(seeded.pg, seeded.opener, nil)

	setAssetInventoryEnabled(t, seeded, false)

	_, err := inventory.ClaimAssetSyncForTest(handler, t.Context(), seeded.account.ID)
	require.ErrorIs(t, err, worker.ErrNoTask)

	setAssetInventoryEnabled(t, seeded, true)

	claimed, err := inventory.ClaimAssetSyncForTest(handler, t.Context(), seeded.account.ID)
	require.NoError(t, err)
	assert.Equal(t, seeded.account.ID, claimed.ConnectorAccountID)
}

func TestAssetSync_RequestClaimsBeforeInterval(t *testing.T) {
	t.Parallel()

	seeded := seedAWSAccount(t)
	handler := inventory.NewAssetSyncHandlerWithListersForTest(seeded.pg, seeded.opener, nil)

	first, err := inventory.ClaimAssetSyncForTest(handler, t.Context(), seeded.account.ID)
	require.NoError(t, err)
	finishAssetSync(t, seeded, &first, coredata.AssetSyncStatusSucceeded)

	_, err = inventory.ClaimAssetSyncForTest(handler, t.Context(), seeded.account.ID)
	require.ErrorIs(t, err, worker.ErrNoTask)

	counts := requestAssetSyncs(t, seeded)
	assert.Equal(t, 1, counts.Requested)
	assert.Equal(t, 0, counts.AlreadyQueued)
	assert.Equal(t, 0, counts.AlreadyRunning)
	queued := loadLatestSync(t, seeded)
	assert.NotEqual(t, first.ID, queued.ID)
	assert.Equal(t, coredata.AssetSyncStatusQueued, queued.Status)
	assert.Equal(t, 1, queued.AttemptNumber)
	assert.Equal(t, 2, countAssetSyncs(t, seeded, ""))

	counts = requestAssetSyncs(t, seeded)
	assert.Equal(t, 0, counts.Requested)
	assert.Equal(t, 1, counts.AlreadyQueued)
	assert.Equal(t, 0, counts.AlreadyRunning)
	assert.Equal(t, queued.ID, loadLatestSync(t, seeded).ID)
	assert.Equal(t, 2, countAssetSyncs(t, seeded, ""))

	backdateSync(t, seeded, queued.ID, time.Now().Add(-20*time.Minute))
	require.NoError(t, inventory.RecoverStaleAssetSyncsForTest(handler, t.Context()))
	assert.Equal(t, coredata.AssetSyncStatusQueued, loadLatestSync(t, seeded).Status)

	second, err := inventory.ClaimAssetSyncForTest(handler, t.Context(), seeded.account.ID)
	require.NoError(t, err)
	assert.Equal(t, queued.ID, second.ID)
	assert.Equal(t, coredata.AssetSyncStatusRunning, second.Status)
	assert.Equal(t, 1, second.AttemptNumber)
	assert.True(t, second.StartedAt.After(queued.StartedAt))
	assert.Equal(t, 1, countAssetSyncs(t, seeded, coredata.AssetSyncStatusRunning))
	assert.Equal(t, 2, countAssetSyncs(t, seeded, ""))

	_, err = inventory.ClaimAssetSyncForTest(handler, t.Context(), seeded.account.ID)
	require.ErrorIs(t, err, worker.ErrNoTask)
	assert.Equal(t, 1, countAssetSyncs(t, seeded, coredata.AssetSyncStatusRunning))
	assert.Equal(t, 2, countAssetSyncs(t, seeded, ""))

	counts = requestAssetSyncs(t, seeded)
	assert.Equal(t, 0, counts.Requested)
	assert.Equal(t, 0, counts.AlreadyQueued)
	assert.Equal(t, 1, counts.AlreadyRunning)
	assert.Equal(t, 2, countAssetSyncs(t, seeded, ""))

	_, err = inventory.ClaimAssetSyncForTest(handler, t.Context(), seeded.account.ID)
	require.ErrorIs(t, err, worker.ErrNoTask)
	assert.Equal(t, 2, countAssetSyncs(t, seeded, ""))
}

func TestAssetSync_RequestQueuesEveryEligibleAccount(t *testing.T) {
	t.Parallel()

	seeded := seedAWSAccount(t)
	other := addAccount(t, seeded, "333333333333")

	counts := requestAssetSyncs(t, seeded)
	assert.Equal(t, 2, counts.Requested)
	assert.Equal(t, 0, counts.AlreadyQueued)
	assert.Equal(t, 0, counts.AlreadyRunning)
	assert.Equal(t, 1, countAssetSyncs(t, seeded, coredata.AssetSyncStatusQueued))
	assert.Equal(t, 1, countAssetSyncs(t, other, coredata.AssetSyncStatusQueued))
	assert.Equal(t, 1, loadLatestSync(t, seeded).AttemptNumber)
	assert.Equal(t, 1, loadLatestSync(t, other).AttemptNumber)

	counts = requestAssetSyncs(t, seeded)
	assert.Equal(t, 0, counts.Requested)
	assert.Equal(t, 2, counts.AlreadyQueued)
	assert.Equal(t, 0, counts.AlreadyRunning)
	assert.Equal(t, 1, countAssetSyncs(t, seeded, ""))
	assert.Equal(t, 1, countAssetSyncs(t, other, ""))
}

func TestAssetSync_RequestIgnoredWhenInventoryDisabled(t *testing.T) {
	t.Parallel()

	seeded := seedAWSAccount(t)
	handler := inventory.NewAssetSyncHandlerWithListersForTest(seeded.pg, seeded.opener, nil)
	setAssetInventoryEnabled(t, seeded, false)

	counts := requestAssetSyncs(t, seeded)
	assert.Equal(t, 1, counts.Requested)
	queued := loadLatestSync(t, seeded)
	assert.Equal(t, coredata.AssetSyncStatusQueued, queued.Status)
	assert.Equal(t, 1, countAssetSyncs(t, seeded, ""))

	_, err := inventory.ClaimAssetSyncForTest(handler, t.Context(), seeded.account.ID)
	require.ErrorIs(t, err, worker.ErrNoTask)
	assert.Equal(t, coredata.AssetSyncStatusQueued, loadLatestSync(t, seeded).Status)

	setAssetInventoryEnabled(t, seeded, true)

	claimed, err := inventory.ClaimAssetSyncForTest(handler, t.Context(), seeded.account.ID)
	require.NoError(t, err)
	assert.Equal(t, queued.ID, claimed.ID)
	assert.Equal(t, seeded.account.ID, claimed.ConnectorAccountID)
	assert.Equal(t, coredata.AssetSyncStatusRunning, claimed.Status)
	assert.Equal(t, 1, claimed.AttemptNumber)
	assert.Equal(t, 1, countAssetSyncs(t, seeded, ""))
}

func TestAssetSync_ExistingListOmitsDiscoveredRows(t *testing.T) {
	t.Parallel()

	seeded := seedAWSAccount(t)
	now := time.Now().UTC()
	manual := &coredata.Asset{
		ID:             gid.New(seeded.account.ID.TenantID(), coredata.AssetEntityType),
		Name:           "Laptop",
		Amount:         1,
		OrganizationID: seeded.account.OrganizationID,
		AssetType:      coredata.AssetTypePhysical,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	require.NoError(t, seeded.pg.WithTx(t.Context(), func(ctx context.Context, tx pg.Tx) error {
		return manual.Insert(ctx, tx, seeded.scope)
	}))

	externalID := "arn:aws:cloudfront::222222222222:distribution/EHIDE"
	region := "us-east-1"
	syncAccount(
		t,
		seeded,
		map[string]func(context.Context, *aws.Session) ([]inventory.AssetObservation, error){
			inventory.CloudFrontDistributionKind: observations(
				inventory.AssetObservation{
					ExternalID: externalID,
					Name:       "cdn",
					Region:     &region,
					Configuration: inventory.CloudFrontDistributionConfiguration{
						DomainName:         "d.cloudfront.net",
						Enabled:            true,
						Status:             "Deployed",
						PriceClass:         "PriceClass_100",
						DefaultCertificate: true,
					},
					SchemaVersion: inventory.CloudFrontDistributionSchemaVersion,
				},
			),
		},
	)

	visible := listOrganizationAssets(t, seeded)
	assert.Equal(t, []string{"Laptop"}, assetNames(visible))
	assert.Equal(t, 1, countOrganizationAssets(t, seeded))

	setAssetInventoryEnabled(t, seeded, false)

	hidden := listOrganizationAssets(t, seeded)
	assert.Equal(t, []string{"Laptop"}, assetNames(hidden))
	assert.Equal(t, 1, countOrganizationAssets(t, seeded))

	kept := loadDiscovered(t, seeded, inventory.CloudFrontDistributionKind, externalID)
	assert.Equal(t, "cdn", kept.Name)
}

type seededAWS struct {
	pg        *pg.Client
	scope     coredata.Scoper
	connector *coredata.Connector
	account   *coredata.ConnectorAccount
	opener    *connector.Service
}

func seedAWSAccount(t *testing.T) seededAWS {
	t.Helper()

	pgClient := test.PGClient(t)
	tenantID := gid.NewTenantID()
	scope := coredata.NewScope(tenantID, gid.Nil)
	now := time.Now().UTC()
	organizationID := gid.New(tenantID, coredata.OrganizationEntityType)

	var key cipher.EncryptionKey

	cnnctr := &coredata.Connector{
		ID:             gid.New(tenantID, coredata.ConnectorEntityType),
		OrganizationID: organizationID,
		Provider:       coredata.ConnectorProviderAWS,
		Protocol:       coredata.ConnectorProtocolWorkloadIdentity,
		Name:           "AWS",
		Connection:     &connectorprotocol.WorkloadIdentityConnection{},
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	account := &coredata.ConnectorAccount{
		ID:                gid.New(tenantID, coredata.ConnectorAccountEntityType),
		OrganizationID:    organizationID,
		ConnectorID:       cnnctr.ID,
		ExternalAccountID: "222222222222",
		Name:              "222222222222",
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	require.NoError(t, pgClient.WithTx(t.Context(), func(ctx context.Context, tx pg.Tx) error {
		org := &coredata.Organization{
			ID:                    organizationID,
			TenantID:              tenantID,
			Name:                  "Asset sync test",
			AssetInventoryEnabled: true,
			CreatedAt:             now,
			UpdatedAt:             now,
		}
		if err := org.Insert(ctx, tx); err != nil {
			return err
		}

		if err := cnnctr.Insert(ctx, tx, scope, key); err != nil {
			return err
		}

		_, err := account.Upsert(ctx, tx, scope)

		return err
	}))

	opener := connector.NewService(
		pgClient,
		key,
		connectorprotocol.NewConnectorRegistry(),
		awsRegistry(t),
		log.NewLogger(log.WithName("asset-sync-test")),
	)

	return seededAWS{
		pg:        pgClient,
		scope:     scope,
		connector: cnnctr,
		account:   account,
		opener:    opener,
	}
}

func addAccount(t *testing.T, seeded seededAWS, externalID string) seededAWS {
	t.Helper()

	now := time.Now().UTC()
	account := &coredata.ConnectorAccount{
		ID:                gid.New(seeded.account.ID.TenantID(), coredata.ConnectorAccountEntityType),
		OrganizationID:    seeded.account.OrganizationID,
		ConnectorID:       seeded.connector.ID,
		ExternalAccountID: externalID,
		Name:              externalID,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	require.NoError(t, seeded.pg.WithTx(t.Context(), func(ctx context.Context, tx pg.Tx) error {
		_, err := account.Upsert(ctx, tx, seeded.scope)

		return err
	}))

	copy := seeded
	copy.account = account

	return copy
}

func seedAzureAccount(t *testing.T) seededAWS {
	t.Helper()

	pgClient := test.PGClient(t)
	tenantID := gid.NewTenantID()
	scope := coredata.NewScope(tenantID, gid.Nil)
	now := time.Now().UTC()
	organizationID := gid.New(tenantID, coredata.OrganizationEntityType)
	subscriptionID := "11111111-1111-1111-1111-111111111111"

	var key cipher.EncryptionKey

	cnnctr := &coredata.Connector{
		ID:             gid.New(tenantID, coredata.ConnectorEntityType),
		OrganizationID: organizationID,
		Provider:       coredata.ConnectorProviderAzure,
		Protocol:       coredata.ConnectorProtocolWorkloadIdentity,
		Name:           "Azure",
		Connection:     &connectorprotocol.WorkloadIdentityConnection{},
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	account := &coredata.ConnectorAccount{
		ID:                gid.New(tenantID, coredata.ConnectorAccountEntityType),
		OrganizationID:    organizationID,
		ConnectorID:       cnnctr.ID,
		ExternalAccountID: subscriptionID,
		Name:              subscriptionID,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	require.NoError(t, pgClient.WithTx(t.Context(), func(ctx context.Context, tx pg.Tx) error {
		org := &coredata.Organization{
			ID:                    organizationID,
			TenantID:              tenantID,
			Name:                  "Asset sync test",
			AssetInventoryEnabled: true,
			CreatedAt:             now,
			UpdatedAt:             now,
		}
		if err := org.Insert(ctx, tx); err != nil {
			return err
		}

		if err := cnnctr.Insert(ctx, tx, scope, key); err != nil {
			return err
		}

		_, err := account.Upsert(ctx, tx, scope)

		return err
	}))

	opener := connector.NewService(
		pgClient,
		key,
		connectorprotocol.NewConnectorRegistry(),
		azureRegistry(t, subscriptionID),
		log.NewLogger(log.WithName("asset-sync-test")),
	)

	return seededAWS{
		pg:        pgClient,
		scope:     scope,
		connector: cnnctr,
		account:   account,
		opener:    opener,
	}
}

func azureRegistry(t *testing.T, subscriptionID string) *provider.Registry {
	t.Helper()

	registries := provider.NewRegistry()
	err := registries.Register(&provider.Registration{
		Provider:    coredata.ConnectorProviderAzure,
		DisplayName: "Microsoft Azure",
		InitialAccountFunc: func(*coredata.Connector) (string, string, error) {
			return subscriptionID, subscriptionID, nil
		},
		WorkloadIdentity: &provider.WorkloadIdentityConfig{
			NewSession: func(
				context.Context,
				*identityfederation.Issuer,
				*coredata.Connector,
				string,
			) (cloud.Session, error) {
				return cloudazure.NewSessionFromToken(subscriptionID, "token"), nil
			},
			NewDriver: func(
				context.Context,
				cloud.Session,
				*coredata.Connector,
				*log.Logger,
			) (drivers.Driver, error) {
				return nil, nil
			},
		},
	})
	require.NoError(t, err)

	return registries
}

func seedGitHubAccount(t *testing.T) seededAWS {
	t.Helper()

	pgClient := test.PGClient(t)
	tenantID := gid.NewTenantID()
	scope := coredata.NewScope(tenantID, gid.Nil)
	now := time.Now().UTC()
	organizationID := gid.New(tenantID, coredata.OrganizationEntityType)

	var key cipher.EncryptionKey

	cnnctr := &coredata.Connector{
		ID:             gid.New(tenantID, coredata.ConnectorEntityType),
		OrganizationID: organizationID,
		Provider:       coredata.ConnectorProviderGitHub,
		Protocol:       coredata.ConnectorProtocolAPIKey,
		Name:           "GitHub",
		Connection:     &connectorprotocol.APIKeyConnection{APIKey: "token"},
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	account := &coredata.ConnectorAccount{
		ID:                gid.New(tenantID, coredata.ConnectorAccountEntityType),
		OrganizationID:    organizationID,
		ConnectorID:       cnnctr.ID,
		ExternalAccountID: "42",
		Name:              "acme",
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	require.NoError(t, pgClient.WithTx(t.Context(), func(ctx context.Context, tx pg.Tx) error {
		org := &coredata.Organization{
			ID:                    organizationID,
			TenantID:              tenantID,
			Name:                  "Asset sync test",
			AssetInventoryEnabled: true,
			CreatedAt:             now,
			UpdatedAt:             now,
		}
		if err := org.Insert(ctx, tx); err != nil {
			return err
		}

		if err := cnnctr.Insert(ctx, tx, scope, key); err != nil {
			return err
		}

		_, err := account.Upsert(ctx, tx, scope)

		return err
	}))

	opener := connector.NewService(
		pgClient,
		key,
		connectorprotocol.NewConnectorRegistry(),
		githubRegistry(t),
		log.NewLogger(log.WithName("asset-sync-test")),
	)

	return seededAWS{
		pg:        pgClient,
		scope:     scope,
		connector: cnnctr,
		account:   account,
		opener:    opener,
	}
}

func githubRegistry(t *testing.T) *provider.Registry {
	t.Helper()

	registries := provider.NewRegistry()
	err := registries.Register(&provider.Registration{
		Provider:    coredata.ConnectorProviderGitHub,
		DisplayName: "GitHub",
		Endpoints:   provider.Endpoints{APIBase: "https://api.github.com"},
	})
	require.NoError(t, err)

	return registries
}

func awsRegistry(t *testing.T) *provider.Registry {
	t.Helper()

	registries := provider.NewRegistry()
	err := registries.Register(&provider.Registration{
		Provider:    coredata.ConnectorProviderAWS,
		DisplayName: "Amazon Web Services",
		InitialAccountFunc: func(*coredata.Connector) (string, string, error) {
			return "111111111111", "111111111111", nil
		},
		WorkloadIdentity: &provider.WorkloadIdentityConfig{
			NewSession: func(
				context.Context,
				*identityfederation.Issuer,
				*coredata.Connector,
				string,
			) (cloud.Session, error) {
				return aws.NewSessionFromConfig("222222222222", "aws", awssdk.Config{}), nil
			},
			NewDriver: func(
				context.Context,
				cloud.Session,
				*coredata.Connector,
				*log.Logger,
			) (drivers.Driver, error) {
				return nil, nil
			},
		},
	})
	require.NoError(t, err)

	return registries
}

func awsSyncKinds(skip ...string) coredata.AssetSyncCompletedKinds {
	kinds := coredata.AssetSyncCompletedKinds{
		inventory.CloudFrontDistributionKind,
		inventory.EC2InstanceKind,
		inventory.RDSDBInstanceKind,
		inventory.RDSDBSnapshotKind,
		inventory.RDSDBSubnetGroupKind,
		inventory.RDSDBParameterGroupKind,
		inventory.RDSDBAutomatedBackupKind,
		inventory.S3BucketKind,
		inventory.LambdaFunctionKind,
		inventory.LoadBalancerKind,
		inventory.DynamoDBTableKind,
		inventory.EKSClusterKind,
		inventory.ECSServiceKind,
		inventory.APIGatewayRestAPIKind,
		inventory.EC2VPCKind,
		inventory.EC2SubnetKind,
		inventory.EC2NatGatewayKind,
		inventory.EC2InternetGatewayKind,
		inventory.EC2AddressKind,
		inventory.EC2TransitGatewayKind,
		inventory.EC2VPCPeeringConnectionKind,
		inventory.EC2VPNConnectionKind,
		inventory.EC2VPCEndpointKind,
		inventory.EC2SecurityGroupKind,
		inventory.Route53HostedZoneKind,
	}

	if len(skip) == 0 {
		return kinds
	}

	skipped := make(map[string]struct{}, len(skip))
	for _, kind := range skip {
		skipped[kind] = struct{}{}
	}

	kept := make(coredata.AssetSyncCompletedKinds, 0, len(kinds))
	for _, kind := range kinds {
		if _, ok := skipped[kind]; ok {
			continue
		}

		kept = append(kept, kind)
	}

	return kept
}

func observations(items ...inventory.AssetObservation) func(context.Context, *aws.Session) ([]inventory.AssetObservation, error) {
	return func(context.Context, *aws.Session) ([]inventory.AssetObservation, error) {
		return items, nil
	}
}

func failingLister(err error) func(context.Context, *aws.Session) ([]inventory.AssetObservation, error) {
	return func(context.Context, *aws.Session) ([]inventory.AssetObservation, error) {
		return nil, err
	}
}

func syncAccount(t *testing.T, seeded seededAWS, listers map[string]func(context.Context, *aws.Session) ([]inventory.AssetObservation, error)) {
	t.Helper()

	handler := inventory.NewAssetSyncHandlerWithListersForTest(seeded.pg, seeded.opener, listers)
	_, err := inventory.SyncAccountForTest(handler, t.Context(), seeded.account.ID)
	require.NoError(t, err)
}

func TestAssetSync_UnchangedListWritesChangeEvent(t *testing.T) {
	t.Parallel()

	seeded := seedAWSAccount(t)
	externalID := "arn:aws:cloudfront::222222222222:distribution/E9"
	region := "us-east-1"
	observation := inventory.AssetObservation{
		ExternalID: externalID,
		Name:       "cdn",
		Region:     &region,
		Configuration: inventory.CloudFrontDistributionConfiguration{
			DomainName: "d.cloudfront.net",
		},
		SchemaVersion: inventory.CloudFrontDistributionSchemaVersion,
	}
	listers := map[string]func(context.Context, *aws.Session) ([]inventory.AssetObservation, error){
		inventory.CloudFrontDistributionKind: observations(observation),
	}

	syncAccount(t, seeded, listers)
	asset := loadDiscovered(t, seeded, inventory.CloudFrontDistributionKind, externalID)
	makeAccountDue(t, seeded)
	syncAccount(t, seeded, listers)

	events := loadAssetChangeEvents(t, seeded, asset.ID)
	require.Len(t, events, 3)

	var created int

	var refreshes int

	for _, event := range events {
		if event.ChangeType == coredata.AssetChangeTypeCreated {
			created++

			continue
		}

		if !payloadHas(event.After, "last_seen_at") {
			continue
		}

		refreshes++

		assert.False(t, payloadHas(event.After, "name"))
	}

	assert.Equal(t, 1, created)
	assert.Equal(t, 1, refreshes)

	added, removed := tagChangeNames(events)
	assert.ElementsMatch(t, []string{"aws/region:us-east-1", "aws/account:222222222222"}, added)
	assert.Empty(t, removed)
}

func tagChangeNames(events coredata.AssetChangeEvents) (added []string, removed []string) {
	for _, event := range events {
		before := tagPayloadNames(event.Before)
		after := tagPayloadNames(event.After)
		beforeSet := make(map[string]struct{}, len(before))

		for _, name := range before {
			beforeSet[name] = struct{}{}
		}

		afterSet := make(map[string]struct{}, len(after))

		for _, name := range after {
			afterSet[name] = struct{}{}
			if _, kept := beforeSet[name]; !kept {
				added = append(added, name)
			}
		}

		for _, name := range before {
			if _, kept := afterSet[name]; !kept {
				removed = append(removed, name)
			}
		}
	}

	return added, removed
}

func countTagChangeEvents(events coredata.AssetChangeEvents) int {
	count := 0

	for _, event := range events {
		if len(tagPayloadNames(event.After)) == 0 && len(tagPayloadNames(event.Before)) == 0 {
			continue
		}

		count++
	}

	return count
}

func tagPayloadNames(raw json.RawMessage) []string {
	if len(raw) == 0 {
		return nil
	}

	var payload map[string]any
	if json.Unmarshal(raw, &payload) != nil {
		return nil
	}

	switch names := payload["tags"].(type) {
	case string:
		if names == "" {
			return nil
		}

		return []string{names}
	case []any:
		parsed := make([]string, 0, len(names))

		for _, name := range names {
			text, ok := name.(string)
			if !ok || text == "" {
				continue
			}

			parsed = append(parsed, text)
		}

		return parsed
	default:
		return nil
	}
}

func payloadHas(raw json.RawMessage, key string) bool {
	var payload map[string]any
	if json.Unmarshal(raw, &payload) != nil {
		return false
	}

	_, ok := payload[key]

	return ok
}

func assertImportedTagEvents(t *testing.T, events coredata.AssetChangeEvents) {
	t.Helper()

	var tagged int

	for _, event := range events {
		added := tagPayloadNames(event.After)
		removed := tagPayloadNames(event.Before)

		if len(added) == 0 && len(removed) == 0 {
			continue
		}

		tagged++

		require.NotNil(t, event.AssetSyncID)
		assert.Nil(t, event.ActorID)
		assert.Equal(t, coredata.AssetChangeTypeUpdated, event.ChangeType)
	}

	require.NotZero(t, tagged)
}

func countAssetChangeEvents(t *testing.T, seeded seededAWS, assetID gid.GID) int {
	t.Helper()

	var count int

	require.NoError(t, seeded.pg.WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		events := coredata.AssetChangeEvents{}

		var err error

		count, err = events.CountByAssetID(ctx, conn, seeded.scope, assetID)

		return err
	}))

	return count
}

func countOrganizationChangeEvents(t *testing.T, seeded seededAWS) int {
	t.Helper()

	var count int

	require.NoError(t, seeded.pg.WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		return conn.QueryRow(
			ctx,
			`SELECT COUNT(*) FROM asset_change_events WHERE organization_id = $1`,
			seeded.account.OrganizationID,
		).Scan(&count)
	}))

	return count
}

func loadAssetChangeEvents(
	t *testing.T,
	seeded seededAWS,
	assetID gid.GID,
) coredata.AssetChangeEvents {
	t.Helper()

	var events coredata.AssetChangeEvents

	require.NoError(t, seeded.pg.WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		return events.LoadByAssetID(
			ctx,
			conn,
			seeded.scope,
			assetID,
			page.NewCursor(
				50,
				nil,
				page.Head,
				page.OrderBy[coredata.AssetChangeEventOrderField]{
					Field:     coredata.AssetChangeEventOrderFieldObservedAt,
					Direction: page.OrderDirectionDesc,
				},
			),
		)
	}))

	slices.Reverse(events)

	return events
}

func loadAssetTagNames(t *testing.T, seeded seededAWS, assetID gid.GID) []string {
	t.Helper()

	var tags coredata.Tags

	require.NoError(t, seeded.pg.WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		return tags.LoadByResourceID(
			ctx,
			conn,
			seeded.scope,
			assetID,
			page.NewCursor(
				100,
				nil,
				page.Head,
				page.OrderBy[coredata.TagOrderField]{
					Field:     coredata.TagOrderFieldName,
					Direction: page.OrderDirectionAsc,
				},
			),
		)
	}))

	names := make([]string, len(tags))
	for i, tag := range tags {
		names[i] = tag.Name
	}

	return names
}

func updateAsset(
	t *testing.T,
	seeded seededAWS,
	assetID gid.GID,
	req inventory.UpdateAssetRequest,
) *coredata.Asset {
	t.Helper()

	req.ID = assetID
	updated, err := inventory.NewService(seeded.pg, nil).Update(t.Context(), seeded.scope, req)
	require.NoError(t, err)

	return updated
}

func loadDiscovered(
	t *testing.T,
	seeded seededAWS,
	kind string,
	externalID string,
) *coredata.Asset {
	t.Helper()

	asset := &coredata.Asset{}

	require.NoError(t, seeded.pg.WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		return asset.LoadByDiscoveredIdentity(
			ctx,
			conn,
			seeded.scope,
			seeded.account.ConnectorID,
			kind,
			externalID,
		)
	}))

	return asset
}

func setAssetInventoryEnabled(t *testing.T, seeded seededAWS, enabled bool) {
	t.Helper()

	require.NoError(t, seeded.pg.WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		_, err := conn.Exec(
			ctx,
			`UPDATE organizations
			 SET asset_inventory_enabled = $1
			 WHERE id = $2`,
			enabled,
			seeded.account.OrganizationID,
		)

		return err
	}))
}

func listOrganizationAssets(t *testing.T, seeded seededAWS) coredata.Assets {
	t.Helper()

	var assets coredata.Assets

	cursor := page.NewCursor(
		50,
		nil,
		page.Head,
		page.OrderBy[coredata.AssetOrderField]{
			Field:     coredata.AssetOrderFieldCreatedAt,
			Direction: page.OrderDirectionDesc,
		},
	)

	require.NoError(t, seeded.pg.WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		return assets.LoadByOrganizationID(
			ctx,
			conn,
			seeded.scope,
			seeded.account.OrganizationID,
			cursor,
		)
	}))

	return assets
}

func countOrganizationAssets(t *testing.T, seeded seededAWS) int {
	t.Helper()

	var count int

	require.NoError(t, seeded.pg.WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		var err error

		assets := coredata.Assets{}
		count, err = assets.CountByOrganizationID(
			ctx,
			conn,
			seeded.scope,
			seeded.account.OrganizationID,
		)

		return err
	}))

	return count
}

func assetNames(assets coredata.Assets) []string {
	names := make([]string, len(assets))
	for i, asset := range assets {
		names[i] = asset.Name
	}

	return names
}

func loadLatestSync(t *testing.T, seeded seededAWS) *coredata.AssetSync {
	t.Helper()

	sync := &coredata.AssetSync{}

	require.NoError(t, seeded.pg.WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		return sync.LoadLatestByConnectorAccountID(ctx, conn, seeded.scope, seeded.account.ID)
	}))

	return sync
}

func insertOwner(t *testing.T, seeded seededAWS) gid.GID {
	t.Helper()

	now := time.Now().UTC()
	profileID := gid.New(seeded.account.ID.TenantID(), coredata.MembershipProfileEntityType)
	emailAddress, err := mail.ParseAddr(fmt.Sprintf("%s@example.com", profileID))
	require.NoError(t, err)

	require.NoError(t, seeded.pg.WithTx(t.Context(), func(ctx context.Context, tx pg.Tx) error {
		identity := coredata.Identity{
			ID:                   gid.New(gid.NilTenant, coredata.IdentityEntityType),
			EmailAddress:         emailAddress,
			FullName:             "Owner",
			EmailAddressVerified: true,
			CreatedAt:            now,
			UpdatedAt:            now,
		}
		if err := identity.Insert(ctx, tx); err != nil {
			return err
		}

		membership := coredata.Membership{
			ID:             gid.New(seeded.account.ID.TenantID(), coredata.MembershipEntityType),
			IdentityID:     identity.ID,
			OrganizationID: seeded.account.OrganizationID,
			Role:           coredata.MembershipRoleOwner,
			CreatedAt:      now,
			UpdatedAt:      now,
		}
		if err := membership.Insert(ctx, tx, seeded.scope); err != nil {
			return err
		}

		profile := coredata.MembershipProfile{
			ID:             profileID,
			IdentityID:     identity.ID,
			OrganizationID: seeded.account.OrganizationID,
			Source:         coredata.ProfileSourceManual,
			State:          coredata.ProfileStateActive,
			FullName:       "Owner",
			CreatedAt:      now,
			UpdatedAt:      now,
		}

		return profile.Insert(ctx, tx, coredata.NewNoScope())
	}))

	return profileID
}

func setManualFields(
	t *testing.T,
	seeded seededAWS,
	assetID gid.GID,
	ownerID gid.GID,
	amount int,
	dataTypes string,
	status coredata.AssetStatus,
	seen time.Time,
) {
	t.Helper()

	require.NoError(t, seeded.pg.WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		_, err := conn.Exec(
			ctx,
			`
UPDATE assets
SET
    amount = $2,
    owner_profile_id = $3,
    data_types_stored = $4,
    status = $5,
    last_seen_at = $6
WHERE id = $1
`,
			assetID,
			amount,
			ownerID,
			dataTypes,
			status,
			seen,
		)

		return err
	}))
}

func setLastSeen(t *testing.T, seeded seededAWS, assetID gid.GID, seen time.Time) {
	t.Helper()

	require.NoError(t, seeded.pg.WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		_, err := conn.Exec(
			ctx,
			`UPDATE assets SET last_seen_at = $2 WHERE id = $1`,
			assetID,
			seen,
		)

		return err
	}))
}

func makeAccountDue(t *testing.T, seeded seededAWS) {
	t.Helper()

	sync := loadLatestSync(t, seeded)
	backdateSync(t, seeded, sync.ID, time.Now().Add(-25*time.Hour))
}

func finishAssetSync(
	t *testing.T,
	seeded seededAWS,
	sync *coredata.AssetSync,
	status coredata.AssetSyncStatus,
) {
	t.Helper()

	require.NoError(t, seeded.pg.WithTx(t.Context(), func(ctx context.Context, tx pg.Tx) error {
		updated, err := sync.FinishIfRunning(
			ctx,
			tx,
			seeded.scope,
			status,
			nil,
			nil,
			time.Now(),
		)
		if err != nil {
			return err
		}

		if !updated {
			return fmt.Errorf("asset sync %s was not running", sync.ID)
		}

		return nil
	}))
}

func requestAssetSyncs(t *testing.T, seeded seededAWS) coredata.AssetSyncRequestCounts {
	t.Helper()

	var counts coredata.AssetSyncRequestCounts

	require.NoError(t, seeded.pg.WithTx(t.Context(), func(ctx context.Context, tx pg.Tx) error {
		var err error

		counts, err = coredata.RequestAssetSyncs(
			ctx,
			tx,
			seeded.scope,
			seeded.account.OrganizationID,
			[]coredata.ConnectorProvider{coredata.ConnectorProviderAWS},
		)

		return err
	}))

	return counts
}

func countAssetSyncs(t *testing.T, seeded seededAWS, status coredata.AssetSyncStatus) int {
	t.Helper()

	var count int

	require.NoError(t, seeded.pg.WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		if status == "" {
			return conn.QueryRow(
				ctx,
				`SELECT COUNT(*) FROM asset_syncs WHERE connector_account_id = $1`,
				seeded.account.ID,
			).Scan(&count)
		}

		return conn.QueryRow(
			ctx,
			`SELECT COUNT(*) FROM asset_syncs WHERE connector_account_id = $1 AND status = $2`,
			seeded.account.ID,
			status,
		).Scan(&count)
	}))

	return count
}

func TestAssetSync_DeactivatedRegionStillFindsNewAssets(t *testing.T) {
	t.Parallel()

	seeded := seedAWSAccount(t)
	west := "eu-west-3"
	east := "us-east-1"
	webID := "arn:aws:ec2:eu-west-3:222222222222:instance/i-web"
	dbID := "arn:aws:ec2:eu-west-3:222222222222:instance/i-db"
	edgeID := "arn:aws:ec2:us-east-1:222222222222:instance/i-edge"
	newID := "arn:aws:ec2:eu-west-3:222222222222:instance/i-new"

	syncAccount(t, seeded, map[string]func(context.Context, *aws.Session) ([]inventory.AssetObservation, error){
		inventory.EC2InstanceKind: observations(
			ec2Observation(webID, "web", west),
			ec2Observation(dbID, "db", west),
			ec2Observation(edgeID, "edge", east),
		),
	})

	now := time.Now().UTC()
	manualID := gid.New(seeded.scope.GetTenantID(), coredata.AssetEntityType)
	manual := &coredata.Asset{
		ID:             manualID,
		Name:           "Laptop",
		Amount:         1,
		OrganizationID: seeded.account.OrganizationID,
		AssetType:      coredata.AssetTypePhysical,
		Region:         &west,
		Status:         coredata.AssetStatusActive,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	require.NoError(t, seeded.pg.WithTx(t.Context(), func(ctx context.Context, tx pg.Tx) error {
		return manual.Insert(ctx, tx, seeded.scope)
	}))

	updated, err := inventory.NewService(seeded.pg, nil).SetDiscoveredRegionStatus(
		t.Context(),
		seeded.scope,
		seeded.account.OrganizationID,
		seeded.account.ID,
		west,
		coredata.AssetStatusDeactivated,
		nil,
	)
	require.NoError(t, err)
	assert.Equal(t, 2, updated)

	web := loadDiscovered(t, seeded, inventory.EC2InstanceKind, webID)
	db := loadDiscovered(t, seeded, inventory.EC2InstanceKind, dbID)
	assert.Equal(t, coredata.AssetStatusDeactivated, web.Status)
	assert.Equal(t, coredata.AssetStatusDeactivated, db.Status)
	assert.Equal(t, coredata.AssetStatusActive, loadDiscovered(t, seeded, inventory.EC2InstanceKind, edgeID).Status)
	assert.Equal(t, coredata.AssetStatusActive, loadAsset(t, seeded, manualID).Status)

	deactivated := false

	for _, event := range loadAssetChangeEvents(t, seeded, web.ID) {
		if event.ChangeType == coredata.AssetChangeTypeDeactivated {
			deactivated = true
		}
	}

	assert.True(t, deactivated)

	makeAccountDue(t, seeded)
	syncAccount(t, seeded, map[string]func(context.Context, *aws.Session) ([]inventory.AssetObservation, error){
		inventory.EC2InstanceKind: observations(
			ec2Observation(webID, "web-renamed", west),
			ec2Observation(dbID, "db-renamed", west),
			ec2Observation(edgeID, "edge", east),
			ec2Observation(newID, "new", west),
		),
	})

	web = loadDiscovered(t, seeded, inventory.EC2InstanceKind, webID)
	db = loadDiscovered(t, seeded, inventory.EC2InstanceKind, dbID)
	added := loadDiscovered(t, seeded, inventory.EC2InstanceKind, newID)
	assert.Equal(t, coredata.AssetStatusDeactivated, web.Status)
	assert.Equal(t, "web-renamed", web.Name)
	assert.Equal(t, coredata.AssetStatusDeactivated, db.Status)
	assert.Equal(t, "db-renamed", db.Name)
	assert.Equal(t, coredata.AssetStatusActive, added.Status)
	assert.Equal(t, "new", added.Name)
	assert.Equal(t, coredata.AssetStatusActive, loadDiscovered(t, seeded, inventory.EC2InstanceKind, edgeID).Status)
	assert.Equal(t, coredata.AssetStatusActive, loadAsset(t, seeded, manualID).Status)
}

func ec2Observation(externalID string, name string, region string) inventory.AssetObservation {
	return inventory.AssetObservation{
		ExternalID:    externalID,
		Name:          name,
		Region:        &region,
		Configuration: inventory.EC2InstanceConfiguration{State: "running"},
		SchemaVersion: inventory.EC2InstanceSchemaVersion,
	}
}

func loadAsset(t *testing.T, seeded seededAWS, assetID gid.GID) *coredata.Asset {
	t.Helper()

	asset := &coredata.Asset{}

	require.NoError(t, seeded.pg.WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		return asset.LoadByID(ctx, conn, seeded.scope, assetID)
	}))

	return asset
}

func backdateSync(t *testing.T, seeded seededAWS, id gid.GID, at time.Time) {
	t.Helper()

	require.NoError(t, inventory.BackdateAssetSyncForTest(t.Context(), seeded.pg, id, at))
}
