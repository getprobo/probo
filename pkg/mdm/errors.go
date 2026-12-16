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

import "errors"

var (
	ErrChallengeInvalid          = errors.New("confirmation code is invalid")
	ErrChallengePending          = errors.New("a confirmation code is already waiting")
	ErrCommandNotConfirmable     = errors.New("command is not waiting for confirmation")
	ErrDeviceNotCheckedIn        = errors.New("device has not checked in to MDM")
	ErrDeviceEnrollmentAmbiguous = errors.New("multiple MDM enrollments for this device")
	ErrEmailUnverified           = errors.New("email address is not verified")
	ErrNotMac                    = errors.New("only a Mac can be locked or erased")
	ErrDEPTokenMissing           = errors.New("the Apple Business Manager token is not configured")
	ErrSerialRequired            = errors.New("device serial number is required")
	ErrDeviceRevoked             = errors.New("device is revoked")
	ErrInvalidInput              = errors.New("invalid MDM input")
)
