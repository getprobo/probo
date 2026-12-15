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

package agent

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/llm"
)

func TestBuildToolNameSet(t *testing.T) {
	t.Parallel()

	t.Run(
		"nil input returns nil",
		func(t *testing.T) {
			t.Parallel()

			assert.Nil(t, buildToolNameSet(nil))
		},
	)

	t.Run(
		"empty slice returns nil",
		func(t *testing.T) {
			t.Parallel()

			assert.Nil(t, buildToolNameSet([]string{}))
		},
	)

	t.Run(
		"single name",
		func(t *testing.T) {
			t.Parallel()

			set := buildToolNameSet([]string{"delete"})

			assert.Len(t, set, 1)
			_, ok := set["delete"]
			assert.True(t, ok)
		},
	)

	t.Run(
		"multiple names",
		func(t *testing.T) {
			t.Parallel()

			set := buildToolNameSet([]string{"delete", "update", "create"})

			assert.Len(t, set, 3)

			for _, name := range []string{"delete", "update", "create"} {
				_, ok := set[name]
				assert.True(t, ok, "expected set to contain %q", name)
			}
		},
	)

	t.Run(
		"duplicate names are deduplicated",
		func(t *testing.T) {
			t.Parallel()

			set := buildToolNameSet([]string{"delete", "delete", "update"})

			assert.Len(t, set, 2)
		},
	)
}

func TestApprovalConfig_RequiresApproval(t *testing.T) {
	t.Parallel()

	tc := llm.ToolCall{
		ID:       "tc_1",
		Function: llm.FunctionCall{Name: "delete_user", Arguments: `{}`},
	}

	t.Run(
		"nil config returns false",
		func(t *testing.T) {
			t.Parallel()

			var c *ApprovalConfig
			assert.False(t, c.requirement(context.Background(), llm.Tool{}, tc).Required)
		},
	)

	t.Run(
		"empty config returns false",
		func(t *testing.T) {
			t.Parallel()

			c := &ApprovalConfig{}
			assert.False(t, c.requirement(context.Background(), llm.Tool{}, tc).Required)
		},
	)

	t.Run(
		"tool name in set returns true",
		func(t *testing.T) {
			t.Parallel()

			c := &ApprovalConfig{
				toolNameSet: map[string]struct{}{
					"delete_user": {},
				},
			}

			assert.True(t, c.requirement(context.Background(), llm.Tool{}, tc).Required)
		},
	)

	t.Run(
		"tool name not in set returns false",
		func(t *testing.T) {
			t.Parallel()

			c := &ApprovalConfig{
				toolNameSet: map[string]struct{}{
					"list_users": {},
				},
			}

			assert.False(t, c.requirement(context.Background(), llm.Tool{}, tc).Required)
		},
	)

	t.Run(
		"ShouldApprove takes precedence over tool name set",
		func(t *testing.T) {
			t.Parallel()

			c := &ApprovalConfig{
				toolNameSet: map[string]struct{}{
					"delete_user": {},
				},
				ShouldApprove: func(_ context.Context, _ llm.ToolCall) bool {
					return false
				},
			}

			assert.False(t, c.requirement(context.Background(), llm.Tool{}, tc).Required)
		},
	)

	t.Run(
		"ShouldApprove receives context and tool call",
		func(t *testing.T) {
			t.Parallel()

			type ctxKey struct{}

			ctx := context.WithValue(context.Background(), ctxKey{}, "marker")

			var (
				capturedCtx context.Context
				capturedTC  llm.ToolCall
			)

			c := &ApprovalConfig{
				ShouldApprove: func(ctx context.Context, tc llm.ToolCall) bool {
					capturedCtx = ctx
					capturedTC = tc

					return true
				},
			}

			result := c.requirement(ctx, llm.Tool{}, tc).Required

			assert.True(t, result)
			assert.Equal(t, "marker", capturedCtx.Value(ctxKey{}))
			assert.Equal(t, "delete_user", capturedTC.Function.Name)
		},
	)

	t.Run(
		"ShouldApprove returning true requires approval",
		func(t *testing.T) {
			t.Parallel()

			c := &ApprovalConfig{
				ShouldApprove: func(_ context.Context, _ llm.ToolCall) bool {
					return true
				},
			}

			assert.True(t, c.requirement(context.Background(), llm.Tool{}, tc).Required)
		},
	)
}

func TestApprovalConfig_Requirement(t *testing.T) {
	t.Parallel()

	tc := llm.ToolCall{ID: "tc1", Function: llm.FunctionCall{Name: "delete"}}
	deny := ApprovalRequirement{Deny: "no"}

	t.Run(
		"ShouldApproveTool decides first and sees the definition",
		func(t *testing.T) {
			t.Parallel()

			var seen llm.Tool

			c := &ApprovalConfig{
				ToolNames:     []string{"delete"},
				ShouldApprove: func(context.Context, llm.ToolCall) bool { return true },
				ShouldApproveTool: func(_ context.Context, def llm.Tool, _ llm.ToolCall) ApprovalRequirement {
					seen = def

					return deny
				},
			}
			c.toolNameSet = buildToolNameSet(c.ToolNames)

			def := llm.Tool{Name: "delete", Annotations: llm.ToolAnnotations{Title: "Delete"}}
			assert.Equal(t, deny, c.requirement(context.Background(), def, tc))
			assert.Equal(t, def, seen)
		},
	)

	t.Run(
		"ShouldApprove decides before ToolNames",
		func(t *testing.T) {
			t.Parallel()

			c := &ApprovalConfig{
				ToolNames:     []string{"delete"},
				ShouldApprove: func(context.Context, llm.ToolCall) bool { return false },
			}
			c.toolNameSet = buildToolNameSet(c.ToolNames)

			assert.Equal(t, ApprovalRequirement{}, c.requirement(context.Background(), llm.Tool{}, tc))
		},
	)
}

func TestRequireApprovalForDestructive(t *testing.T) {
	t.Parallel()

	c := RequireApprovalForDestructive()
	tc := llm.ToolCall{ID: "tc1"}

	tests := []struct {
		name        string
		annotations llm.ToolAnnotations
		want        bool
	}{
		{name: "a tool without annotations asks", want: true},
		{name: "a destructive tool asks", annotations: llm.ToolAnnotations{Destructive: new(true)}, want: true},
		{name: "a non-destructive write runs", annotations: llm.ToolAnnotations{Destructive: new(false)}},
		{name: "a read-only tool runs", annotations: llm.ToolAnnotations{ReadOnly: true}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := c.requirement(context.Background(), llm.Tool{Annotations: tt.annotations}, tc)
			assert.Equal(t, ApprovalRequirement{Required: tt.want}, got)
		})
	}
}

func TestClone_KeepsTheApprovalPolicy(t *testing.T) {
	t.Parallel()

	original := New("assistant", nil, WithApproval(RequireApprovalForDestructive()))
	cloned := original.Clone()

	require.NotNil(t, cloned.approval)
	assert.True(t, cloned.approval.requirement(context.Background(), llm.Tool{}, llm.ToolCall{}).Required)

	// A clone's own approval option leaves the original's alone.
	_ = original.Clone(WithApproval(ApprovalConfig{}))
	assert.True(t, original.approval.requirement(context.Background(), llm.Tool{}, llm.ToolCall{}).Required)
}
