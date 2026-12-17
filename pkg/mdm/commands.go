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

package mdm

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/micromdm/nanomdm/mdm"
	"go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

const (
	challengeDigits      = 8
	lockPINDigits        = 6
	challengeTTL         = 10 * time.Minute
	maxChallengeAttempts = 5
	messageMaxRunes      = 200

	defaultLockMessage = "This Mac was locked by your organization."
)

type (
	RequestCommandRequest struct {
		DeviceID   gid.GID
		Kind       coredata.MDMCommandKind
		Message    string
		IdentityID gid.GID
	}

	CommandResult struct {
		Command *coredata.MDMCommand
		LockPIN string
	}
)

func (e *Engine) RequestCommand(
	ctx context.Context,
	scope coredata.Scoper,
	req RequestCommandRequest,
) (*coredata.MDMCommand, error) {
	if !req.Kind.IsValid() {
		return nil, invalidInput("invalid MDM command")
	}

	message := strings.TrimSpace(req.Message)
	if len([]rune(message)) > messageMaxRunes {
		return nil, invalidInput("MDM command message is too long")
	}

	if req.Kind == coredata.MDMCommandKindLock && message == "" {
		message = defaultLockMessage
	}

	command := &coredata.MDMCommand{}

	err := e.pg.WithTx(
		ctx,
		func(ctx context.Context, conn pg.Tx) error {
			device := &coredata.Device{}
			if err := device.LoadByIDForUpdate(ctx, conn, scope, req.DeviceID); err != nil {
				return fmt.Errorf("cannot load device: %w", err)
			}

			if err := macReadyForCommand(device); err != nil {
				return err
			}

			now := time.Now()
			if err := coredata.ExpireAwaitingChallenges(ctx, conn, scope, device.ID, now); err != nil {
				return err
			}

			waiting, err := coredata.CountAwaitingChallenges(ctx, conn, scope, device.ID)
			if err != nil {
				return err
			}

			if waiting > 0 {
				return ErrChallengePending
			}

			identity := &coredata.Identity{}
			if err := identity.LoadByID(ctx, conn, req.IdentityID); err != nil {
				return fmt.Errorf("cannot load identity: %w", err)
			}

			if !identity.EmailAddressVerified {
				return ErrEmailUnverified
			}

			code, err := numericCode(challengeDigits)
			if err != nil {
				return err
			}

			expiresAt := now.Add(challengeTTL)
			command = &coredata.MDMCommand{
				ID:                    gid.New(scope.GetTenantID(), coredata.MDMCommandEntityType),
				TenantID:              scope.GetTenantID(),
				OrganizationID:        device.OrganizationID,
				DeviceID:              device.ID,
				Kind:                  req.Kind,
				State:                 coredata.MDMCommandStateAwaitingEmail,
				Message:               &message,
				ChallengeHash:         challengeHash(code, e.key),
				ChallengeExpiresAt:    &expiresAt,
				RequestedByIdentityID: identity.ID,
				CreatedAt:             now,
				UpdatedAt:             now,
			}

			if err := command.Insert(ctx, conn, scope); err != nil {
				return err
			}

			email := coredata.NewEmail(
				identity.FullName,
				identity.EmailAddress,
				confirmationSubject(req.Kind),
				confirmationBody(req.Kind, device, code),
				nil,
				nil,
			)
			if err := email.Insert(ctx, conn); err != nil {
				return fmt.Errorf("cannot insert confirmation email: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return command, nil
}

func (e *Engine) ConfirmCommand(
	ctx context.Context,
	scope coredata.Scoper,
	commandID gid.GID,
	code string,
) (*CommandResult, error) {
	command := &coredata.MDMCommand{}

	var (
		enrollmentID string
		rawCommand   *mdm.Command
		lockPIN      string
	)

	err := e.pg.WithTx(
		ctx,
		func(ctx context.Context, conn pg.Tx) error {
			if err := command.LoadByIDForUpdate(ctx, conn, scope, commandID); err != nil {
				return fmt.Errorf("cannot load MDM command: %w", err)
			}

			if command.State != coredata.MDMCommandStateAwaitingEmail {
				return ErrCommandNotConfirmable
			}

			now := time.Now()

			expired := command.ChallengeExpiresAt == nil || !now.Before(*command.ChallengeExpiresAt)
			if expired || !challengeMatches(code, command.ChallengeHash, e.key) {
				command.UpdatedAt = now
				if expired || command.ChallengeAttempts+1 >= maxChallengeAttempts {
					command.State = coredata.MDMCommandStateExpired
				} else {
					command.ChallengeAttempts++
				}

				if err := command.Update(ctx, conn, scope); err != nil {
					if errors.Is(err, coredata.ErrResourceNotFound) {
						return ErrCommandNotConfirmable
					}

					return err
				}

				return pg.NoRollback(ErrChallengeInvalid)
			}

			device := &coredata.Device{}
			if err := device.LoadByID(ctx, conn, scope, command.DeviceID); err != nil {
				return fmt.Errorf("cannot load device: %w", err)
			}

			if err := macReadyForCommand(device); err != nil {
				return err
			}

			var err error

			rawCommand, lockPIN, err = e.commandPlist(command)
			if err != nil {
				return err
			}

			enrollmentID, err = deviceEnrollmentID(ctx, conn, strings.TrimSpace(*device.SerialNumber))
			if err != nil {
				return err
			}

			if err := enqueueCommand(ctx, conn, enrollmentID, rawCommand); err != nil {
				return err
			}

			now = time.Now()
			commandUUID := rawCommand.CommandUUID
			command.CommandUUID = &commandUUID
			command.State = coredata.MDMCommandStateQueued
			command.UpdatedAt = now

			if lockPIN != "" {
				encryptedPIN, err := encryptString(lockPIN, e.key)
				if err != nil {
					return err
				}

				command.EncryptedPIN = encryptedPIN
			}

			if err := command.Update(ctx, conn, scope); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return ErrCommandNotConfirmable
				}

				return err
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	if _, err := e.push.Push(ctx, []string{enrollmentID}); err != nil {
		e.logger.ErrorCtx(ctx, "cannot push MDM command", log.Error(err))
	}

	result := &CommandResult{Command: command}
	if command.Kind == coredata.MDMCommandKindLock {
		result.LockPIN = lockPIN
	}

	return result, nil
}

func (e *Engine) GetCommand(
	ctx context.Context,
	scope coredata.Scoper,
	commandID gid.GID,
) (*CommandResult, error) {
	command := &coredata.MDMCommand{}

	err := e.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := command.LoadByID(ctx, conn, scope, commandID); err != nil {
				return fmt.Errorf("cannot load MDM command: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	result := &CommandResult{Command: command}
	if command.Kind != coredata.MDMCommandKindLock || len(command.EncryptedPIN) == 0 {
		return result, nil
	}

	pin, err := decryptString(command.EncryptedPIN, e.key)
	if err != nil {
		return nil, err
	}

	result.LockPIN = pin

	return result, nil
}

func (e *Engine) commandPlist(command *coredata.MDMCommand) (*mdm.Command, string, error) {
	switch command.Kind {
	case coredata.MDMCommandKindLock:
		pin, err := numericCode(lockPINDigits)
		if err != nil {
			return nil, "", err
		}

		message := ""
		if command.Message != nil {
			message = *command.Message
		}

		raw, err := DeviceLockPlist(pin, message)
		if err != nil {
			return nil, "", err
		}

		return raw, pin, nil
	case coredata.MDMCommandKindErase:
		raw, err := EraseDevicePlist()
		if err != nil {
			return nil, "", err
		}

		return raw, "", nil
	default:
		return nil, "", fmt.Errorf("invalid MDM command")
	}
}

func macReadyForCommand(device *coredata.Device) error {
	if device.State == coredata.DeviceStateRevoked {
		return ErrDeviceRevoked
	}

	if device.Platform == nil || *device.Platform != coredata.DevicePlatformDarwin {
		return ErrNotMac
	}

	if device.SerialNumber == nil || strings.TrimSpace(*device.SerialNumber) == "" {
		return ErrSerialRequired
	}

	return nil
}

func confirmationSubject(kind coredata.MDMCommandKind) string {
	if kind == coredata.MDMCommandKindErase {
		return "Confirm erasing a Mac"
	}

	return "Confirm locking a Mac"
}

func confirmationBody(kind coredata.MDMCommandKind, device *coredata.Device, code string) string {
	action := "lock"
	if kind == coredata.MDMCommandKindErase {
		action = "erase"
	}

	target := "your organization's Mac"
	if device.Hostname != nil && strings.TrimSpace(*device.Hostname) != "" {
		target = *device.Hostname
	} else if device.SerialNumber != nil && *device.SerialNumber != "" {
		target = "the Mac with serial " + *device.SerialNumber
	}

	return fmt.Sprintf(
		"Enter this code to confirm the request to %s %s.\n\n%s\n\nThe code expires in %d minutes.\n",
		action,
		target,
		code,
		int(challengeTTL/time.Minute),
	)
}
