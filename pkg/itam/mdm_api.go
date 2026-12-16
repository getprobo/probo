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

package itam

import (
	"context"
	"fmt"
	"net/http"

	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/mdm"
)

func (s *Service) MDMHandler() http.Handler {
	if s == nil || s.mdm == nil {
		return nil
	}

	return s.mdm.Handler()
}

func (s *Service) SaveMDMConnection(
	ctx context.Context,
	scope coredata.Scoper,
	req mdm.SaveConnectionRequest,
) (*mdm.ConnectionView, error) {
	if err := s.requireMDM(); err != nil {
		return nil, err
	}

	return s.mdm.SaveConnection(ctx, scope, req)
}

func (s *Service) GetMDMConnection(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
) (*mdm.ConnectionView, error) {
	if err := s.requireMDM(); err != nil {
		return nil, err
	}

	return s.mdm.GetConnection(ctx, scope, organizationID)
}

func (s *Service) SyncMDMDevices(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
) (*mdm.SyncResult, error) {
	if err := s.requireMDM(); err != nil {
		return nil, err
	}

	return s.mdm.SyncAssignedMacs(ctx, scope, organizationID)
}

func (s *Service) RequestMDMCommand(
	ctx context.Context,
	scope coredata.Scoper,
	req mdm.RequestCommandRequest,
) (*coredata.MDMCommand, error) {
	if err := s.requireMDM(); err != nil {
		return nil, err
	}

	return s.mdm.RequestCommand(ctx, scope, req)
}

func (s *Service) ConfirmMDMCommand(
	ctx context.Context,
	scope coredata.Scoper,
	commandID gid.GID,
	code string,
) (*mdm.CommandResult, error) {
	if err := s.requireMDM(); err != nil {
		return nil, err
	}

	return s.mdm.ConfirmCommand(ctx, scope, commandID, code)
}

func (s *Service) GetMDMCommand(
	ctx context.Context,
	scope coredata.Scoper,
	commandID gid.GID,
) (*mdm.CommandResult, error) {
	if err := s.requireMDM(); err != nil {
		return nil, err
	}

	return s.mdm.GetCommand(ctx, scope, commandID)
}

func (s *Service) requireMDM() error {
	if s == nil || s.mdm == nil {
		return fmt.Errorf("MDM is not configured")
	}

	return nil
}
