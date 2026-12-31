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

package slack

import (
	"context"
	"crypto/sha256"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/bot"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/crypto/cipher"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/probot"
	"go.probo.inc/probo/pkg/probot/identitybinding"
)

type (
	fakeInteractiveInstallationResolver struct {
		installation *coredata.SlackbotInstallation
		err          error
	}

	fakeInteractiveBindingGate struct {
		binding *identitybinding.Binding
		err     error
	}

	fakeInteractiveMessageResolver struct {
		message *bot.DeliveredMessage
		err     error
	}

	recordingReplyPoster struct {
		url  string
		text string
	}

	forbiddenActionCapability struct{}

	recordingActionCapability struct {
		actions []probot.Action
	}
)

func (f fakeInteractiveInstallationResolver) GetByTeamID(
	context.Context,
	string,
) (*coredata.SlackbotInstallation, error) {
	return f.installation, f.err
}

func (f fakeInteractiveBindingGate) Lookup(
	context.Context,
	identitybinding.Subject,
) (*identitybinding.Binding, error) {
	return f.binding, f.err
}

func (fakeInteractiveBindingGate) BindURL(
	context.Context,
	identitybinding.Subject,
	gid.GID,
) (string, error) {
	return "", nil
}

func (f fakeInteractiveMessageResolver) GetInitialByChannelAndTS(
	context.Context,
	gid.GID,
	string,
	string,
) (*bot.DeliveredMessage, error) {
	return f.message, f.err
}

func (r *recordingReplyPoster) PostEphemeralReply(
	_ context.Context,
	responseURL string,
	text string,
) error {
	r.url = responseURL
	r.text = text

	return nil
}

func (forbiddenActionCapability) Name() string {
	return "forbidden"
}

func (forbiddenActionCapability) ActionPrefixes() []string {
	return []string{"test."}
}

func (forbiddenActionCapability) HandleAction(
	context.Context,
	probot.Action,
) (probot.ActionResult, error) {
	return probot.ActionResult{}, probot.ErrCapabilityForbidden
}

func (recordingActionCapability) Name() string {
	return "recording"
}

func (recordingActionCapability) ActionPrefixes() []string {
	return []string{"compliance_access."}
}

func (r *recordingActionCapability) HandleAction(
	_ context.Context,
	action probot.Action,
) (probot.ActionResult, error) {
	r.actions = append(r.actions, action)

	return probot.ActionResult{Message: "ok"}, nil
}

func TestDispatch_RetriesDecryptionFailure(t *testing.T) {
	t.Parallel()

	command, _ := encryptedInteractiveCommand(t)
	h := interactiveCommandHandler{encryptionKey: cipher.EncryptionKey{4}}

	err := h.dispatch(t.Context(), &command)
	require.ErrorContains(t, err, "cannot decrypt command payload")
	assert.False(t, isPermanent(err))
}

func TestDispatch_RejectsInvalidScopeBeforeDecryption(t *testing.T) {
	t.Parallel()

	valid, _ := encryptedInteractiveCommand(t)

	tenant := *valid.TenantID
	for _, mutate := range []func(*coredata.SlackbotInteractiveCommand){
		func(c *coredata.SlackbotInteractiveCommand) { c.TenantID = nil },
		func(c *coredata.SlackbotInteractiveCommand) { c.OrganizationID = nil },
		func(c *coredata.SlackbotInteractiveCommand) { c.TenantID = new(gid.NilTenant) },
		func(c *coredata.SlackbotInteractiveCommand) { c.TenantID = new(gid.NewTenantID()) },
		func(c *coredata.SlackbotInteractiveCommand) {
			c.ID = gid.New(gid.NewTenantID(), coredata.SlackbotInteractiveCommandEntityType)
		},
		func(c *coredata.SlackbotInteractiveCommand) {
			c.ID = gid.New(gid.NilTenant, coredata.SlackbotInstallationEntityType)
		},
		func(c *coredata.SlackbotInteractiveCommand) {
			c.OrganizationID = new(gid.New(tenant, coredata.IdentityEntityType))
		},
		func(c *coredata.SlackbotInteractiveCommand) {
			c.ID = gid.New(gid.NilTenant, coredata.SlackbotInteractiveCommandEntityType)
			c.OrganizationID = new(gid.New(gid.NewTenantID(), coredata.OrganizationEntityType))
		},
	} {
		command := valid
		mutate(&command)

		h := interactiveCommandHandler{}
		err := h.dispatch(t.Context(), &command)
		require.Error(t, err)
		assert.True(t, isPermanent(err))
	}
}

func TestDispatch_RejectsDigestMismatch(t *testing.T) {
	t.Parallel()

	command, key := encryptedInteractiveCommand(t)
	command.RequestDigest[0] ^= 1
	h := interactiveCommandHandler{encryptionKey: key}
	err := h.dispatch(t.Context(), &command)
	require.ErrorContains(t, err, "digest")
	assert.True(t, isPermanent(err))
}

func TestDispatch_RejectsChangedInstallation(t *testing.T) {
	t.Parallel()

	command, key := encryptedInteractiveCommand(t)

	original := *command.OrganizationID
	for _, mutate := range []func(*coredata.SlackbotInstallation){
		func(i *coredata.SlackbotInstallation) { i.TeamID = "T-other" },
		func(i *coredata.SlackbotInstallation) { i.Status = coredata.SlackbotInstallationStatusDisabled },
		func(i *coredata.SlackbotInstallation) { i.TenantID = gid.NewTenantID() },
		func(i *coredata.SlackbotInstallation) {
			i.OrganizationID = gid.New(i.TenantID, coredata.OrganizationEntityType)
		},
		func(i *coredata.SlackbotInstallation) {
			i.ID = gid.New(gid.NewTenantID(), coredata.SlackbotInstallationEntityType)
		},
		func(i *coredata.SlackbotInstallation) { i.ID = gid.New(i.TenantID, coredata.IdentityEntityType) },
	} {
		installation := interactiveInstallation(original)
		mutate(installation)

		replies := &recordingReplyPoster{}
		h := interactiveCommandHandler{
			encryptionKey: key,
			installations: fakeInteractiveInstallationResolver{installation: installation},
			bindings:      fakeInteractiveBindingGate{err: coredata.ErrResourceNotFound},
			messages:      fakeInteractiveMessageResolver{},
			capabilities:  probot.NewCapabilityRegistry(),
			replies:       replies,
		}
		err := h.dispatch(t.Context(), &command)
		require.ErrorContains(t, err, "installation")
		assert.True(t, isPermanent(err))
		assert.Equal(t, &original, command.OrganizationID)
		assert.Empty(t, replies.url)
	}
}

func TestInteractiveCommandOutcomeRetriesThenDeadLetters(t *testing.T) {
	t.Parallel()

	now := time.Now()
	command := coredata.SlackbotInteractiveCommand{
		AttemptCount: 1,
		MaxAttempts:  2,
	}
	applyInteractiveCommandOutcome(&command, errors.New("temporary"), now, time.Minute)
	require.NotNil(t, command.NextAttemptAt)
	assert.Equal(t, now.Add(time.Minute), *command.NextAttemptAt)
	assert.Nil(t, command.DeadLetteredAt)

	command.AttemptCount = 2
	applyInteractiveCommandOutcome(&command, errors.New("temporary"), now, time.Minute)
	assert.Nil(t, command.NextAttemptAt)
	assert.Equal(t, &now, command.DeadLetteredAt)
}

func TestInteractiveCommandDeadLettersRevokedBinding(t *testing.T) {
	t.Parallel()

	command, key := encryptedInteractiveCommand(t)
	organizationID := *command.OrganizationID
	replies := &recordingReplyPoster{}
	h := &interactiveCommandHandler{
		encryptionKey: key,
		installations: fakeInteractiveInstallationResolver{
			installation: interactiveInstallation(organizationID),
		},
		bindings:     fakeInteractiveBindingGate{err: coredata.ErrResourceNotFound},
		messages:     fakeInteractiveMessageResolver{},
		capabilities: probot.NewCapabilityRegistry(),
		replies:      replies,
		logger:       log.NewLogger(),
	}

	err := h.dispatch(t.Context(), &command)
	require.Error(t, err)
	assert.True(t, isPermanent(err))
	assert.Equal(t, &organizationID, command.OrganizationID)
	assert.Equal(t, "https://hooks.slack.com/actions/T123/1/abc", replies.url)
	assert.Equal(t, bindRequiredText, replies.text)
}

func TestInteractiveCommandDeadLettersAuthorizationError(t *testing.T) {
	t.Parallel()

	command, key := encryptedInteractiveCommand(t)
	organizationID := *command.OrganizationID
	tenantID := organizationID.TenantID()
	registry := probot.NewCapabilityRegistry()
	require.NoError(t, registry.Register(forbiddenActionCapability{}))

	replies := &recordingReplyPoster{}
	h := &interactiveCommandHandler{
		encryptionKey: key,
		installations: fakeInteractiveInstallationResolver{
			installation: interactiveInstallation(organizationID),
		},
		bindings: fakeInteractiveBindingGate{
			binding: &identitybinding.Binding{
				IdentityID: gid.New(gid.NilTenant, coredata.IdentityEntityType),
			},
		},
		messages: fakeInteractiveMessageResolver{
			message: &bot.DeliveredMessage{
				Message: bot.Message{
					ID:             gid.New(tenantID, coredata.SlackbotMessageEntityType),
					OrganizationID: organizationID,
					Type:           "test-message",
				},
			},
		},
		capabilities: registry,
		replies:      replies,
		logger:       log.NewLogger(),
	}

	err := h.dispatch(t.Context(), &command)
	require.Error(t, err)
	assert.True(t, isPermanent(err))
	assert.ErrorIs(t, err, probot.ErrCapabilityForbidden)
	assert.Equal(t, "https://hooks.slack.com/actions/T123/1/abc", replies.url)
	assert.Equal(t, interactiveForbiddenText, replies.text)
}

func TestInteractiveCommandDispatchesApproveAllWithoutValue(t *testing.T) {
	t.Parallel()

	const raw = `{"team":{"id":"T123"},"user":{"id":"U123"},"response_url":"https://hooks.slack.com/actions/T123/1/abc","container":{"channel_id":"C123","message_ts":"123.456"},"actions":[{"action_id":"compliance_access.approve_all","action_ts":"123.789"}]}`

	command, key := encryptedInteractiveCommandWithPayload(t, raw)
	organizationID := *command.OrganizationID
	tenantID := organizationID.TenantID()
	ring, err := cipher.NewKeyring(map[string]cipher.Backend{"v1": key}, "v1")
	require.NoError(t, err)

	legacy := command.EncryptedPayload
	command.EncryptedPayload, err = ring.Encrypt(
		t.Context(),
		tenantID,
		[]byte(raw),
	)
	require.NoError(t, err)

	recorder := &recordingActionCapability{}
	registry := probot.NewCapabilityRegistry()
	require.NoError(t, registry.Register(recorder))

	h := &interactiveCommandHandler{
		encryptionKey: ring,
		installations: fakeInteractiveInstallationResolver{
			installation: interactiveInstallation(organizationID),
		},
		bindings: fakeInteractiveBindingGate{
			binding: &identitybinding.Binding{
				IdentityID: gid.New(gid.NilTenant, coredata.IdentityEntityType),
			},
		},
		messages: fakeInteractiveMessageResolver{
			message: &bot.DeliveredMessage{
				Message: bot.Message{
					ID:             gid.New(tenantID, coredata.SlackbotMessageEntityType),
					OrganizationID: organizationID,
					Type:           "test-message",
				},
			},
		},
		capabilities: registry,
		logger:       log.NewLogger(),
	}

	require.NoError(t, h.dispatch(t.Context(), &command))
	require.Len(t, recorder.actions, 1)
	assert.Equal(t, "compliance_access.approve_all", recorder.actions[0].ID)
	assert.Empty(t, recorder.actions[0].Value)

	// Older workers assigned the organization after creating an unscoped GID.
	command.ID = gid.New(gid.NilTenant, coredata.SlackbotInteractiveCommandEntityType)
	command.EncryptedPayload = legacy
	require.NoError(t, h.dispatch(t.Context(), &command))
	require.Len(t, recorder.actions, 2)
	assert.Equal(t, recorder.actions[0], recorder.actions[1])
}

func interactiveInstallation(org gid.GID) *coredata.SlackbotInstallation {
	installation := coredata.NewSlackbotInstallation(coredata.NewScopeFromObjectID(org), org)
	installation.TeamID = "T123"

	return installation
}

func encryptedInteractiveCommand(
	t *testing.T,
) (coredata.SlackbotInteractiveCommand, cipher.EncryptionKey) {
	t.Helper()

	return encryptedInteractiveCommandWithPayload(
		t,
		`{"team":{"id":"T123"},"user":{"id":"U123"},"response_url":"https://hooks.slack.com/actions/T123/1/abc","container":{"channel_id":"C123","message_ts":"123.456"},"actions":[{"action_id":"test.approve","action_ts":"123.789","value":"resource-id"}]}`,
	)
}

func encryptedInteractiveCommandWithPayload(
	t *testing.T,
	raw string,
) (coredata.SlackbotInteractiveCommand, cipher.EncryptionKey) {
	t.Helper()

	org := gid.New(gid.NewTenantID(), coredata.OrganizationEntityType)
	key := testEncryptionKey()
	encrypted, err := cipher.Encrypt([]byte(raw), key)
	require.NoError(t, err)

	digest := sha256.Sum256([]byte(raw))

	return *coredata.NewSlackbotInteractiveCommand(coredata.NewScopeFromObjectID(org), org, digest[:], encrypted), key
}
