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

package coredata

import (
	"encoding"
	"fmt"
)

type (
	// ConnectorHealthCheckFailureReason is a fixed category for a failed
	// check. The provider's own error text is never stored: it can carry
	// provider-controlled content and customer hosts.
	ConnectorHealthCheckFailureReason string
)

const (
	// The provider refused the credential: revoked, expired, or a role
	// Probo can no longer assume.
	ConnectorHealthCheckFailureReasonCredentialInvalid ConnectorHealthCheckFailureReason = "CREDENTIAL_INVALID"
	// The provider took the credential and refused the operation.
	ConnectorHealthCheckFailureReasonPermissionMissing ConnectorHealthCheckFailureReason = "PERMISSION_MISSING"
	ConnectorHealthCheckFailureReasonRateLimited       ConnectorHealthCheckFailureReason = "RATE_LIMITED"
	// The provider could not be reached or answered with a server error.
	ConnectorHealthCheckFailureReasonProviderUnavailable ConnectorHealthCheckFailureReason = "PROVIDER_UNAVAILABLE"
	ConnectorHealthCheckFailureReasonUnexpectedResponse  ConnectorHealthCheckFailureReason = "UNEXPECTED_RESPONSE"
	// Probo could not run the check (configuration, decryption, storage).
	ConnectorHealthCheckFailureReasonCheckFailed ConnectorHealthCheckFailureReason = "CHECK_FAILED"
)

var (
	_ fmt.Stringer             = ConnectorHealthCheckFailureReason("")
	_ encoding.TextMarshaler   = ConnectorHealthCheckFailureReason("")
	_ encoding.TextUnmarshaler = (*ConnectorHealthCheckFailureReason)(nil)
)

func ConnectorHealthCheckFailureReasons() []ConnectorHealthCheckFailureReason {
	return []ConnectorHealthCheckFailureReason{
		ConnectorHealthCheckFailureReasonCredentialInvalid,
		ConnectorHealthCheckFailureReasonPermissionMissing,
		ConnectorHealthCheckFailureReasonRateLimited,
		ConnectorHealthCheckFailureReasonProviderUnavailable,
		ConnectorHealthCheckFailureReasonUnexpectedResponse,
		ConnectorHealthCheckFailureReasonCheckFailed,
	}
}

func (v ConnectorHealthCheckFailureReason) IsValid() bool {
	switch v {
	case ConnectorHealthCheckFailureReasonCredentialInvalid,
		ConnectorHealthCheckFailureReasonPermissionMissing,
		ConnectorHealthCheckFailureReasonRateLimited,
		ConnectorHealthCheckFailureReasonProviderUnavailable,
		ConnectorHealthCheckFailureReasonUnexpectedResponse,
		ConnectorHealthCheckFailureReasonCheckFailed:
		return true
	}

	return false
}

func (v ConnectorHealthCheckFailureReason) String() string {
	return string(v)
}

func (v ConnectorHealthCheckFailureReason) MarshalText() ([]byte, error) {
	return []byte(v.String()), nil
}

func (v *ConnectorHealthCheckFailureReason) UnmarshalText(text []byte) error {
	val := ConnectorHealthCheckFailureReason(text)
	if !val.IsValid() {
		return fmt.Errorf("invalid ConnectorHealthCheckFailureReason value: %q", string(text))
	}

	*v = val

	return nil
}
