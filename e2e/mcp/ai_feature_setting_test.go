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

package mcp_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/testutil"
)

type mcpAiFeatureSetting struct {
	Feature           string  `json:"feature"`
	AvailableOnServer bool    `json:"available_on_server"`
	Model             *string `json:"model"`
	Configurable      bool    `json:"configurable"`
	Enabled           bool    `json:"enabled"`
	UpdatedAt         *string `json:"updated_at"`
	UpdatedByID       *string `json:"updated_by_id"`
}

func TestMCP_AiFeatureSettings(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	mc := testutil.NewMCPClient(t, owner)
	orgID := owner.GetOrganizationID().String()

	var listed struct {
		AiFeatureSettings []mcpAiFeatureSetting `json:"ai_feature_settings"`
	}

	mc.CallToolInto("listAiFeatureSettings", map[string]any{"organization_id": orgID}, &listed)

	features := make(map[string]mcpAiFeatureSetting, len(listed.AiFeatureSettings))
	for _, setting := range listed.AiFeatureSettings {
		features[setting.Feature] = setting
	}

	require.Len(t, listed.AiFeatureSettings, 4)
	require.Len(t, features, 4, "each feature is listed once")

	for _, feature := range []string{"THIRD_PARTY_VETTING", "EVIDENCE_DESCRIPTION"} {
		require.Contains(t, features, feature)
		assert.True(t, features[feature].Configurable, feature)
		assert.True(t, features[feature].Enabled, feature)
	}

	for _, feature := range []string{"SLACK_ASSISTANT", "COOKIE_TRACKER_MAPPING"} {
		require.Contains(t, features, feature)
		assert.False(t, features[feature].Configurable, feature)
	}

	var updated struct {
		AiFeatureSetting mcpAiFeatureSetting `json:"ai_feature_setting"`
	}

	mc.CallToolInto(
		"updateAiFeatureSetting",
		map[string]any{
			"organization_id": orgID,
			"feature":         "EVIDENCE_DESCRIPTION",
			"enabled":         false,
		},
		&updated,
	)
	assert.Equal(t, "EVIDENCE_DESCRIPTION", updated.AiFeatureSetting.Feature)
	assert.False(t, updated.AiFeatureSetting.Enabled)
	assert.NotNil(t, updated.AiFeatureSetting.UpdatedAt)
	require.NotNil(t, updated.AiFeatureSetting.UpdatedByID)
	assert.Equal(t, owner.GetProfileID().String(), *updated.AiFeatureSetting.UpdatedByID)

	msg := mc.CallToolExpectToolError(
		"updateAiFeatureSetting",
		map[string]any{
			"organization_id": orgID,
			"feature":         "COOKIE_TRACKER_MAPPING",
			"enabled":         false,
		},
	)
	assert.Contains(t, msg, "feature must be one of: THIRD_PARTY_VETTING, EVIDENCE_DESCRIPTION")
}

func TestMCP_AiFeatureSettings_RBAC(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	viewer := testutil.NewClientInOrg(t, testutil.RoleViewer, owner)
	viewerMC := testutil.NewMCPClient(t, viewer)
	orgID := owner.GetOrganizationID().String()

	var listed struct {
		AiFeatureSettings []mcpAiFeatureSetting `json:"ai_feature_settings"`
	}

	viewerMC.CallToolInto("listAiFeatureSettings", map[string]any{"organization_id": orgID}, &listed)
	assert.Len(t, listed.AiFeatureSettings, 4)

	msg := viewerMC.CallToolExpectToolError(
		"updateAiFeatureSetting",
		map[string]any{
			"organization_id": orgID,
			"feature":         "THIRD_PARTY_VETTING",
			"enabled":         false,
		},
	)
	assert.Contains(t, msg, "permission denied")
}
