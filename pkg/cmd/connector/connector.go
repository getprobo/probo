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

package connector

import (
	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
	"go.probo.inc/probo/pkg/cmd/connector/connect"
	"go.probo.inc/probo/pkg/cmd/connector/create"
	"go.probo.inc/probo/pkg/cmd/connector/discover"
	enableaccounts "go.probo.inc/probo/pkg/cmd/connector/enable-accounts"
	"go.probo.inc/probo/pkg/cmd/connector/health"
	healthchecks "go.probo.inc/probo/pkg/cmd/connector/health-checks"
	"go.probo.inc/probo/pkg/cmd/connector/list"
	"go.probo.inc/probo/pkg/cmd/connector/providers"
	"go.probo.inc/probo/pkg/cmd/connector/update"
	"go.probo.inc/probo/pkg/cmd/connector/view"
)

func NewCmdConnector(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "connector <command>",
		Short: "Manage connectors",
	}

	cmd.AddCommand(list.NewCmdList(f))
	cmd.AddCommand(providers.NewCmdProviders(f))
	cmd.AddCommand(create.NewCmdCreate(f))
	cmd.AddCommand(view.NewCmdView(f))
	cmd.AddCommand(health.NewCmdHealth(f))
	cmd.AddCommand(healthchecks.NewCmdHealthChecks(f))
	cmd.AddCommand(discover.NewCmdDiscover(f))
	cmd.AddCommand(enableaccounts.NewCmdEnableAccounts(f))
	cmd.AddCommand(connect.NewCmdConnect(f))
	cmd.AddCommand(update.NewCmdUpdate(f))
	cmd.AddCommand(update.NewCmdUpdateAPIKey(f))

	return cmd
}
