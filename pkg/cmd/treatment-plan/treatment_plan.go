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

package treatmentplan

import (
	"github.com/spf13/cobra"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
	"go.probo.inc/probo/pkg/cmd/treatment-plan/create"
	"go.probo.inc/probo/pkg/cmd/treatment-plan/delete"
	linkfinding "go.probo.inc/probo/pkg/cmd/treatment-plan/link-finding"
	linktask "go.probo.inc/probo/pkg/cmd/treatment-plan/link-task"
	"go.probo.inc/probo/pkg/cmd/treatment-plan/list"
	"go.probo.inc/probo/pkg/cmd/treatment-plan/publish"
	unlinkfinding "go.probo.inc/probo/pkg/cmd/treatment-plan/unlink-finding"
	unlinktask "go.probo.inc/probo/pkg/cmd/treatment-plan/unlink-task"
	"go.probo.inc/probo/pkg/cmd/treatment-plan/update"
	"go.probo.inc/probo/pkg/cmd/treatment-plan/view"
)

func NewCmdTreatmentPlan(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "treatment-plan <command>",
		Short: "Manage treatment plans linked to findings and tasks",
	}

	cmd.AddCommand(list.NewCmdList(f))
	cmd.AddCommand(create.NewCmdCreate(f))
	cmd.AddCommand(view.NewCmdView(f))
	cmd.AddCommand(update.NewCmdUpdate(f))
	cmd.AddCommand(delete.NewCmdDelete(f))
	cmd.AddCommand(linkfinding.NewCmdLinkFinding(f))
	cmd.AddCommand(unlinkfinding.NewCmdUnlinkFinding(f))
	cmd.AddCommand(linktask.NewCmdLinkTask(f))
	cmd.AddCommand(unlinktask.NewCmdUnlinkTask(f))
	cmd.AddCommand(publish.NewCmdPublish(f))

	return cmd
}
