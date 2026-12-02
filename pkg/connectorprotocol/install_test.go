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

package connectorprotocol_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/connectorprotocol"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/statelesstoken"
)

const installStateSecret = "install-state-signing-key"

func installStateGIDs() (organizationID gid.GID, identityID gid.GID) {
	tenantID := gid.NewTenantID()

	return gid.New(tenantID, coredata.OrganizationEntityType),
		gid.New(tenantID, coredata.IdentityEntityType)
}

func TestInstallState_RoundTrip(t *testing.T) {
	t.Parallel()

	organizationID, identityID := installStateGIDs()

	state, err := connectorprotocol.NewInstallState(
		installStateSecret,
		"CRISP",
		organizationID,
		identityID,
		"Crisp",
	)
	require.NoError(t, err)

	payload, err := connectorprotocol.ValidateInstallState(installStateSecret, state)
	require.NoError(t, err)

	assert.Equal(t, "CRISP", payload.Data.Provider)
	assert.Equal(t, organizationID, payload.Data.OrganizationID)
	assert.Equal(t, identityID, payload.Data.IdentityID)
	assert.Equal(t, "Crisp", payload.Data.Name)
	assert.NotEmpty(t, payload.Data.Nonce, "the claim ledger keys on the digest of this token")
}

// TestInstallState_NonceMakesEachMintUnique pins what the single-use claim
// ledger rests on: it keys on the SHA-256 of the whole state, so two mints with
// identical inputs have to produce different tokens. Without the nonce, a
// customer's second tab would collide with their first and be refused as a
// replay.
func TestInstallState_NonceMakesEachMintUnique(t *testing.T) {
	t.Parallel()

	organizationID, identityID := installStateGIDs()

	first, err := connectorprotocol.NewInstallState(
		installStateSecret,
		"CRISP",
		organizationID,
		identityID,
		"Crisp",
	)
	require.NoError(t, err)

	second, err := connectorprotocol.NewInstallState(
		installStateSecret,
		"CRISP",
		organizationID,
		identityID,
		"Crisp",
	)
	require.NoError(t, err)

	assert.NotEqual(t, first, second)
}

func TestInstallState_Rejects(t *testing.T) {
	t.Parallel()

	organizationID, identityID := installStateGIDs()

	valid, err := connectorprotocol.NewInstallState(
		installStateSecret,
		"CRISP",
		organizationID,
		identityID,
		"Crisp",
	)
	require.NoError(t, err)

	t.Run("another deployment's signing key", func(t *testing.T) {
		t.Parallel()

		_, err := connectorprotocol.ValidateInstallState("a-different-key", valid)
		require.Error(t, err)
	})

	// FTR: The state rides through a third party that can read and rewrite it, so a
	// forged organization or identity must not survive the signature.
	t.Run("a tampered payload", func(t *testing.T) {
		t.Parallel()

		encodedPayload, signature, found := strings.Cut(valid, ".")
		require.True(t, found)

		tampered := encodedPayload[:len(encodedPayload)-1] + "X" + "." + signature

		_, err := connectorprotocol.ValidateInstallState(installStateSecret, tampered)
		require.Error(t, err)
	})

	t.Run("a stripped signature", func(t *testing.T) {
		t.Parallel()

		encodedPayload, _, found := strings.Cut(valid, ".")
		require.True(t, found)

		_, err := connectorprotocol.ValidateInstallState(installStateSecret, encodedPayload)
		require.Error(t, err)
	})

	// FTR: Every stateless token this deployment signs shares one secret, so the
	// type is the only thing keeping a password-reset or invitation token from
	// being spent as an install state.
	t.Run("a token of another type", func(t *testing.T) {
		t.Parallel()

		foreign, err := statelesstoken.NewToken(
			installStateSecret,
			"probo/some/other/purpose",
			10*time.Minute,
			connectorprotocol.InstallState{
				Provider:       "CRISP",
				OrganizationID: organizationID,
				IdentityID:     identityID,
				Nonce:          "nonce",
			},
		)
		require.NoError(t, err)

		_, err = connectorprotocol.ValidateInstallState(installStateSecret, foreign)
		require.Error(t, err)
	})

	t.Run("an expired state", func(t *testing.T) {
		t.Parallel()

		expired, err := statelesstoken.NewToken(
			installStateSecret,
			connectorprotocol.TokenTypeConnectorInstall,
			-time.Minute,
			connectorprotocol.InstallState{
				Provider:       "CRISP",
				OrganizationID: organizationID,
				IdentityID:     identityID,
				Nonce:          "nonce",
			},
		)
		require.NoError(t, err)

		_, err = connectorprotocol.ValidateInstallState(installStateSecret, expired)
		require.Error(t, err)
	})

	t.Run("an empty state", func(t *testing.T) {
		t.Parallel()

		_, err := connectorprotocol.ValidateInstallState(installStateSecret, "")
		require.Error(t, err)
	})
}
