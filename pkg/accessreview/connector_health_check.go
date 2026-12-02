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

package accessreview

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/aws/smithy-go"
	"go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/connectorprotocol/provider"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/page"
	"golang.org/x/oauth2"
	"google.golang.org/api/googleapi"
)

type (
	// ConnectorHealth is what the recorded checks say about one connector.
	// LatestCheck is nil until the first check starts.
	ConnectorHealth struct {
		LatestCheck         *coredata.ConnectorHealthCheck
		LastHealthyAt       *time.Time
		LastFailedAt        *time.Time
		ConsecutiveFailures int
		NextCheckAt         time.Time
	}
)

// ConnectorHealth summarises the connector's recorded checks. The next
// check is due one interval after the latest one started, or after the
// connector was created when it was never checked.
func (s *Service) ConnectorHealth(
	ctx context.Context,
	scope coredata.Scoper,
	connectorID gid.GID,
) (*ConnectorHealth, error) {
	health := &ConnectorHealth{}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			cnnctr := &coredata.Connector{}
			if err := cnnctr.LoadMetadataByID(ctx, conn, scope, connectorID); err != nil {
				return fmt.Errorf("cannot load connector: %w", err)
			}

			summary := &coredata.ConnectorHealthSummary{}
			if err := summary.LoadByConnectorID(ctx, conn, scope, connectorID); err != nil {
				return fmt.Errorf("cannot load connector health summary: %w", err)
			}

			health.LastHealthyAt = summary.LastHealthyAt
			health.LastFailedAt = summary.LastFailedAt
			health.ConsecutiveFailures = summary.ConsecutiveFailures
			health.NextCheckAt = cnnctr.CreatedAt.Add(ConnectorHealthCheckInterval)

			latest := &coredata.ConnectorHealthCheck{}

			err := latest.LoadLatestByConnectorID(ctx, conn, scope, connectorID)
			if errors.Is(err, coredata.ErrResourceNotFound) {
				return nil
			}

			if err != nil {
				return fmt.Errorf("cannot load latest connector health check: %w", err)
			}

			health.LatestCheck = latest
			health.NextCheckAt = latest.StartedAt.Add(ConnectorHealthCheckInterval)

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return health, nil
}

func (s *Service) ListConnectorHealthChecks(
	ctx context.Context,
	scope coredata.Scoper,
	connectorID gid.GID,
	cursor *page.Cursor[coredata.ConnectorHealthCheckOrderField],
) (*page.Page[*coredata.ConnectorHealthCheck, coredata.ConnectorHealthCheckOrderField], error) {
	var checks coredata.ConnectorHealthChecks

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return checks.LoadByConnectorID(ctx, conn, scope, connectorID, cursor)
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot list connector health checks: %w", err)
	}

	return page.NewPage(checks, cursor), nil
}

func (s *Service) CountConnectorHealthChecks(
	ctx context.Context,
	scope coredata.Scoper,
	connectorID gid.GID,
) (int, error) {
	var count int

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			var err error

			checks := coredata.ConnectorHealthChecks{}
			count, err = checks.CountByConnectorID(ctx, conn, scope, connectorID)

			return err
		},
	)
	if err != nil {
		return 0, fmt.Errorf("cannot count connector health checks: %w", err)
	}

	return count, nil
}

func (s *Service) GetConnectorHealthCheck(
	ctx context.Context,
	scope coredata.Scoper,
	checkID gid.GID,
) (*coredata.ConnectorHealthCheck, error) {
	check := &coredata.ConnectorHealthCheck{}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return check.LoadByID(ctx, conn, scope, checkID)
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot load connector health check: %w", err)
	}

	return check, nil
}

// CheckConnectorHealth probes the connector the way the console's
// connectionStatus does and returns the verdict with a failure category.
// Only coredata.ErrResourceNotFound is returned as an error: every other
// failure is a verdict, and Probo's own failures are CHECK_FAILED.
func (s *Service) CheckConnectorHealth(
	ctx context.Context,
	scope coredata.Scoper,
	connectorID gid.GID,
) (coredata.ConnectorHealthCheckStatus, *coredata.ConnectorHealthCheckFailureReason, error) {
	logger := s.logger.With(log.String("connector_id", connectorID.String()))

	if err := s.ProbeConnector(ctx, scope, connectorID); err != nil {
		if errors.Is(err, coredata.ErrResourceNotFound) {
			return "", nil, err
		}

		status, reason := ConnectorHealthVerdict(err)

		// A code, not the error: probe errors wrap provider-controlled text.
		if probeErr, ok := errors.AsType[*ProbeError](err); ok && probeErr != nil {
			logger.WarnCtx(
				ctx,
				"connector health check failed",
				log.String("provider", probeErr.Provider.String()),
				log.String("probe_failure", ProbeFailureCode(err)),
				log.String("health_check_status", status.String()),
			)
		} else {
			logger.ErrorCtx(ctx, "cannot check connector health", log.Error(err))
		}

		return status, reason, nil
	}

	needsReconnect, err := s.SourceNeedsReconnect(ctx, scope, connectorID)
	if err != nil {
		if errors.Is(err, coredata.ErrResourceNotFound) {
			return "", nil, err
		}

		logger.ErrorCtx(ctx, "cannot determine connector reconnect requirement", log.Error(err))

		reason := coredata.ConnectorHealthCheckFailureReasonCheckFailed

		return coredata.ConnectorHealthCheckStatusDisconnected, &reason, nil
	}

	if needsReconnect {
		return coredata.ConnectorHealthCheckStatusReconnectRequired, nil, nil
	}

	return coredata.ConnectorHealthCheckStatusConnected, nil, nil
}

// ConnectorHealthVerdict maps a failed probe to the status connectionStatus
// would report and to a fixed failure category. A provider that took the
// credential and refused the operation is NOT_AUTHORIZED; every other
// failure is DISCONNECTED, as it is for connectionStatus. Probo's own
// failures (a decrypt, a missing issuer) are CHECK_FAILED, except our probe
// deadline, which means the provider did not answer in time.
func ConnectorHealthVerdict(err error) (coredata.ConnectorHealthCheckStatus, *coredata.ConnectorHealthCheckFailureReason) {
	if probeErr, ok := errors.AsType[*ProbeError](err); ok && probeErr != nil {
		if IsProbeOperationRefused(err) {
			reason := coredata.ConnectorHealthCheckFailureReasonPermissionMissing

			return coredata.ConnectorHealthCheckStatusNotAuthorized, &reason
		}

		reason := providerFailureReason(err)

		return coredata.ConnectorHealthCheckStatusDisconnected, &reason
	}

	reason := coredata.ConnectorHealthCheckFailureReasonCheckFailed
	if errors.Is(err, context.DeadlineExceeded) {
		reason = coredata.ConnectorHealthCheckFailureReasonProviderUnavailable
	}

	return coredata.ConnectorHealthCheckStatusDisconnected, &reason
}

var (
	awsThrottlingErrorCodes = map[string]struct{}{
		"Throttling":                             {},
		"ThrottlingException":                    {},
		"ThrottledException":                     {},
		"RequestLimitExceeded":                   {},
		"RequestThrottled":                       {},
		"RequestThrottledException":              {},
		"TooManyRequestsException":               {},
		"ProvisionedThroughputExceededException": {},
		"SlowDown":                               {},
	}

	awsUnavailableErrorCodes = map[string]struct{}{
		"InternalFailure":             {},
		"InternalError":               {},
		"InternalServerError":         {},
		"ServiceUnavailable":          {},
		"ServiceUnavailableException": {},
		"RequestTimeout":              {},
		"RequestTimeoutException":     {},
	}
)

// providerFailureReason categorises an error the provider answered with.
// It reads only fixed identifiers (status codes, AWS error codes), never
// provider text.
func providerFailureReason(err error) coredata.ConnectorHealthCheckFailureReason {
	if rejected, ok := errors.AsType[*provider.CredentialRejectedError](err); ok && rejected != nil {
		return statusFailureReason(rejected.StatusCode)
	}

	if notAPI, ok := errors.AsType[*provider.NotAnAPIEndpointError](err); ok && notAPI != nil {
		return coredata.ConnectorHealthCheckFailureReasonUnexpectedResponse
	}

	if retrieveErr, ok := errors.AsType[*oauth2.RetrieveError](err); ok && retrieveErr != nil {
		if retrieveErr.Response == nil {
			return coredata.ConnectorHealthCheckFailureReasonCredentialInvalid
		}

		return statusFailureReason(retrieveErr.Response.StatusCode)
	}

	if apiErr, ok := errors.AsType[smithy.APIError](err); ok && apiErr != nil {
		if _, throttled := awsThrottlingErrorCodes[apiErr.ErrorCode()]; throttled {
			return coredata.ConnectorHealthCheckFailureReasonRateLimited
		}

		if _, unavailable := awsUnavailableErrorCodes[apiErr.ErrorCode()]; unavailable {
			return coredata.ConnectorHealthCheckFailureReasonProviderUnavailable
		}

		return coredata.ConnectorHealthCheckFailureReasonCredentialInvalid
	}

	if apiErr, ok := errors.AsType[*googleapi.Error](err); ok && apiErr != nil {
		return statusFailureReason(apiErr.Code)
	}

	if _, ok := errors.AsType[*url.Error](err); ok {
		return coredata.ConnectorHealthCheckFailureReasonProviderUnavailable
	}

	return coredata.ConnectorHealthCheckFailureReasonUnexpectedResponse
}

func statusFailureReason(statusCode int) coredata.ConnectorHealthCheckFailureReason {
	switch {
	case statusCode == http.StatusTooManyRequests:
		return coredata.ConnectorHealthCheckFailureReasonRateLimited
	case statusCode >= http.StatusInternalServerError:
		return coredata.ConnectorHealthCheckFailureReasonProviderUnavailable
	case statusCode == http.StatusForbidden:
		return coredata.ConnectorHealthCheckFailureReasonPermissionMissing
	default:
		return coredata.ConnectorHealthCheckFailureReasonCredentialInvalid
	}
}
