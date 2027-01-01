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

package asset

import (
	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cmd/asset/acknowledge"
	"go.probo.inc/probo/pkg/cmd/asset/change"
	"go.probo.inc/probo/pkg/cmd/asset/create"
	"go.probo.inc/probo/pkg/cmd/asset/delete"
	"go.probo.inc/probo/pkg/cmd/asset/list"
	"go.probo.inc/probo/pkg/cmd/asset/publish"
	"go.probo.inc/probo/pkg/cmd/asset/region"
	"go.probo.inc/probo/pkg/cmd/asset/remove"
	"go.probo.inc/probo/pkg/cmd/asset/update"
	"go.probo.inc/probo/pkg/cmd/asset/view"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

func NewCmdAsset(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "asset <command>",
		Short: "Manage assets",
	}

	cmd.AddCommand(list.NewCmdList(f))
	cmd.AddCommand(change.NewCmdChange(f))
	cmd.AddCommand(create.NewCmdCreate(f))
	cmd.AddCommand(view.NewCmdView(f))
	cmd.AddCommand(update.NewCmdUpdate(f))
	cmd.AddCommand(delete.NewCmdDelete(f))
	cmd.AddCommand(region.NewCmdDeactivateRegion(f))
	cmd.AddCommand(region.NewCmdRestoreRegion(f))
	cmd.AddCommand(remove.NewCmdRemove(f))
	cmd.AddCommand(acknowledge.NewCmdAcknowledge(f))
	cmd.AddCommand(acknowledge.NewCmdAcknowledgeAll(f))
	cmd.AddCommand(publish.NewCmdPublish(f))

	return cmd
}
