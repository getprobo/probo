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

package probo

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/validator"
)

type (
	AiFeatureSettingService struct {
		svc *Service
	}

	// AiFeatureAvailability is what the server configuration provides for
	// an AI feature. Model is empty when the feature is not available.
	AiFeatureAvailability struct {
		Available bool
		Model     string
	}

	// AiFeatureCatalog is the server's AI features, built from its
	// configuration at startup.
	AiFeatureCatalog map[coredata.AiFeature]AiFeatureAvailability

	// AiFeatureState is one AI feature as an organization sees it: whether
	// the server provides it, and what the organization chose. UpdatedAt is
	// nil until someone changes the feature, which leaves it on.
	AiFeatureState struct {
		Feature            coredata.AiFeature
		AvailableOnServer  bool
		Model              string
		Configurable       bool
		Enabled            bool
		UpdatedAt          *time.Time
		UpdatedByProfileID *gid.GID
	}

	UpdateAiFeatureSettingRequest struct {
		OrganizationID gid.GID
		Feature        coredata.AiFeature
		Enabled        bool
		// IdentityID is who changes the setting. Their profile in the
		// organization is stored with it.
		IdentityID gid.GID
	}
)

// ConfigurableAiFeatures are the features an organization can turn off.
// The others are configured for the whole server.
func ConfigurableAiFeatures() []coredata.AiFeature {
	return []coredata.AiFeature{
		coredata.AiFeatureThirdPartyVetting,
		coredata.AiFeatureEvidenceDescription,
	}
}

func isConfigurableAiFeature(feature coredata.AiFeature) bool {
	return slices.Contains(ConfigurableAiFeatures(), feature)
}

func (req UpdateAiFeatureSettingRequest) Validate() error {
	v := validator.New()

	v.Check(req.OrganizationID, "organization_id", validator.Required(), validator.GID(coredata.OrganizationEntityType))
	v.Check(req.Feature, "feature", validator.Required(), validator.OneOfSlice(ConfigurableAiFeatures()))

	return v.Error()
}

// List returns one state per AI feature, in AiFeatures order.
func (s AiFeatureSettingService) List(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
) ([]AiFeatureState, error) {
	var settings coredata.AiFeatureSettings

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return settings.LoadByOrganizationID(ctx, conn, scope, organizationID)
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot list ai feature settings: %w", err)
	}

	stored := make(map[coredata.AiFeature]*coredata.AiFeatureSetting, len(settings))
	for _, setting := range settings {
		stored[setting.Feature] = setting
	}

	states := make([]AiFeatureState, 0, len(coredata.AiFeatures()))
	for _, feature := range coredata.AiFeatures() {
		states = append(states, s.state(feature, stored[feature]))
	}

	return states, nil
}

func (s AiFeatureSettingService) Update(
	ctx context.Context,
	scope coredata.Scoper,
	req UpdateAiFeatureSettingRequest,
) (*AiFeatureState, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	setting := &coredata.AiFeatureSetting{}

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			organization := &coredata.Organization{}
			if err := organization.LoadByID(ctx, tx, scope, req.OrganizationID); err != nil {
				return fmt.Errorf("cannot load organization: %w", err)
			}

			var updatedBy *gid.GID

			profile := &coredata.MembershipProfile{}

			err := profile.LoadByIdentityIDAndOrganizationID(ctx, tx, scope, req.IdentityID, req.OrganizationID)
			if err == nil {
				updatedBy = &profile.ID
			} else if !errors.Is(err, coredata.ErrResourceNotFound) {
				return fmt.Errorf("cannot load profile: %w", err)
			}

			now := time.Now()
			setting = &coredata.AiFeatureSetting{
				OrganizationID:     req.OrganizationID,
				Feature:            req.Feature,
				Enabled:            req.Enabled,
				UpdatedByProfileID: updatedBy,
				CreatedAt:          now,
				UpdatedAt:          now,
			}

			return setting.Upsert(ctx, tx, scope)
		},
	)
	if err != nil {
		return nil, err
	}

	state := s.state(setting.Feature, setting)

	return &state, nil
}

func (s AiFeatureSettingService) state(
	feature coredata.AiFeature,
	setting *coredata.AiFeatureSetting,
) AiFeatureState {
	availability := s.svc.aiFeatures[feature]

	state := AiFeatureState{
		Feature:           feature,
		AvailableOnServer: availability.Available,
		Model:             availability.Model,
		Configurable:      isConfigurableAiFeature(feature),
		Enabled:           true,
	}

	if setting != nil {
		state.Enabled = setting.Enabled
		state.UpdatedAt = &setting.UpdatedAt
		state.UpdatedByProfileID = setting.UpdatedByProfileID
	}

	return state
}
