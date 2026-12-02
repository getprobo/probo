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

package provider

import (
	"context"
	"fmt"
	"net/http"

	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/accessreview/drivers"
	"go.probo.inc/probo/pkg/coredata"
)

func gitlabRegistration() *Registration {
	return &Registration{
		Provider: coredata.ConnectorProviderGitLab,
		InitialAccountFunc: initialAccount(
			func(s coredata.GitLabConnectorSettings) string {
				return s.GroupID
			},
		),
		DisplayName: "GitLab",
		Endpoints: Endpoints{
			Auth:  "https://gitlab.com/oauth/authorize",
			Token: "https://gitlab.com/oauth/token",
			Probe: "https://gitlab.com/api/v4/user",
			// FTR: Every data endpoint the driver calls shares the /api/v4
			// prefix, so the version segment stays in APIBase.
			APIBase: "https://gitlab.com/api/v4",
		},
		OAuth2: &OAuth2Config{
			Scopes: []string{"read_api"},
		},
		NewDriver: func(_ context.Context, c *http.Client, conn *coredata.Connector, _ *log.Logger, ep Endpoints) (drivers.Driver, error) {
			s, err := coredata.ConnectorSettings[coredata.GitLabConnectorSettings](conn)
			if err != nil {
				return nil, fmt.Errorf("cannot read gitlab connector settings: %w", err)
			}

			if s.GroupID == "" {
				return nil, fmt.Errorf("cannot create gitlab driver: group_id is required")
			}

			return drivers.NewGitLabDriver(c, s.GroupID, ep.APIBase), nil
		},
		NewNameResolver: func(ctx context.Context, c *http.Client, conn *coredata.Connector, logger *log.Logger, ep Endpoints) drivers.NameResolver {
			s, err := coredata.ConnectorSettings[coredata.GitLabConnectorSettings](conn)
			if err != nil {
				logger.ErrorCtx(ctx, "cannot read gitlab connector settings", log.Error(err))
				return nil
			}

			return drivers.NewGitLabNameResolver(c, s.GroupID, ep.APIBase)
		},
		SetOrganizationSettings: func(c *coredata.Connector, groupID string) error {
			return c.SetSettings(&coredata.GitLabConnectorSettings{GroupID: groupID})
		},
	}
}
