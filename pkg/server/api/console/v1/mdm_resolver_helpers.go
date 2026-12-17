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

package console_v1

import (
	"errors"

	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/mdm"
	"go.probo.inc/probo/pkg/server/api/console/v1/types"
)

func newMDMConnection(view *mdm.ConnectionView) *types.MDMConnection {
	return &types.MDMConnection{
		ID:                   view.Connection.ID,
		OrganizationID:       view.Connection.OrganizationID,
		ApnsTopic:            view.Connection.APNsTopic,
		CheckinURL:           view.CheckinURL,
		DepConfigured:        view.DEPConfigured,
		ApnsConfigured:       view.APNsConfigured,
		IdentityCAConfigured: view.IdentityCAConfigured,
	}
}

func newMDMCommand(command *coredata.MDMCommand, lockPIN string) *types.MDMCommand {
	message := command.Message
	if message != nil && *message == "" {
		message = nil
	}

	return &types.MDMCommand{
		ID:       command.ID,
		DeviceID: command.DeviceID,
		Kind:     command.Kind,
		State:    command.State,
		Message:  message,
		LockPin:  optionalString(lockPIN),
	}
}

func optionalString(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}

func mdmInputError(err error) bool {
	return errors.Is(err, mdm.ErrChallengeInvalid) ||
		errors.Is(err, mdm.ErrChallengePending) ||
		errors.Is(err, mdm.ErrCommandNotConfirmable) ||
		errors.Is(err, mdm.ErrDeviceNotCheckedIn) ||
		errors.Is(err, mdm.ErrDeviceEnrollmentAmbiguous) ||
		errors.Is(err, mdm.ErrEmailUnverified) ||
		errors.Is(err, mdm.ErrNotMac) ||
		errors.Is(err, mdm.ErrDEPTokenMissing) ||
		errors.Is(err, mdm.ErrSerialRequired) ||
		errors.Is(err, mdm.ErrDeviceRevoked) ||
		errors.Is(err, mdm.ErrInvalidInput)
}
