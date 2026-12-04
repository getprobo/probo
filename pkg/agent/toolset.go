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

	"go.probo.inc/probo/pkg/llm"
)

type (
	// Toolset is a group of tools resolved at the start of each run and
	// at each handoff. *MCPServer is one.
	Toolset interface {
		Name() string
		Tools(ctx context.Context) ([]Tool, error)
	}

	// ToolFunc runs a tool with the given arguments.
	ToolFunc func(ctx context.Context, arguments string) (ToolResult, error)

	toolset struct {
		name  string
		tools func(ctx context.Context) ([]Tool, error)
	}

	// wrappedTool runs wrap around each call. The engine owns it, so it
	// can see the tool inside for the optional interfaces.
	wrappedTool struct {
		Tool
		wrap func(ctx context.Context, def llm.Tool, arguments string, next ToolFunc) (ToolResult, error)
	}
)

var _ Toolset = (*MCPServer)(nil)

func (ts *toolset) Name() string { return ts.name }

func (ts *toolset) Tools(ctx context.Context) ([]Tool, error) { return ts.tools(ctx) }

// FilterToolset keeps the tools of ts for which keep returns true. keep
// sees only the definition: a conversation must get the same tools on
// every run, since a hidden tool changes the prompt the model saw.
func FilterToolset(ts Toolset, keep func(def llm.Tool) bool) Toolset {
	return &toolset{
		name: ts.Name(),
		tools: func(ctx context.Context) ([]Tool, error) {
			tools, err := ts.Tools(ctx)
			if err != nil {
				return nil, err
			}

			var kept []Tool

			for _, t := range tools {
				if keep(t.Definition()) {
					kept = append(kept, t)
				}
			}

			return kept, nil
		},
	}
}

// WrapTools runs wrap around every call to a tool of ts. wrap may refuse
// the call by returning a result without calling next, call next with
// other arguments, or change the result. The model's call keeps its own
// arguments, so a wrap that changes them says so in the result.
//
// wrap runs when the call runs: after the approval policy and any person
// approved it with the model's arguments. A refusal that must come before
// a person is asked belongs in ApprovalConfig.ShouldApproveTool's Deny,
// and wrap only fills in or narrows what was approved.
//
// If next returns an *InterruptedError, a *SuspendedError or an
// *AbortRunError, wrap must return it, as is or wrapped with %w, so a
// sub-agent's pause or a fatal error reaches the run; other errors may
// become a result. A sub-agent call resumed after such a pause does not
// go through wrap again, so wrap cannot change its answer.
//
// wrap is shared by every tool of ts, and runs concurrently for the calls
// of one batch, as Tool.Execute does.
func WrapTools(
	ts Toolset,
	wrap func(ctx context.Context, def llm.Tool, arguments string, next ToolFunc) (ToolResult, error),
) Toolset {
	return &toolset{
		name: ts.Name(),
		tools: func(ctx context.Context) ([]Tool, error) {
			tools, err := ts.Tools(ctx)
			if err != nil {
				return nil, err
			}

			wrapped := make([]Tool, len(tools))
			for i, t := range tools {
				wrapped[i] = &wrappedTool{Tool: t, wrap: wrap}
			}

			return wrapped, nil
		},
	}
}

func (t *wrappedTool) Execute(ctx context.Context, arguments string) (ToolResult, error) {
	return t.wrap(ctx, t.Definition(), arguments, t.Tool.Execute)
}

// unwrapTool returns the tool that wrappers wrap.
func unwrapTool(t Tool) Tool {
	for {
		w, ok := t.(*wrappedTool)
		if !ok {
			return t
		}

		t = w.Tool
	}
}
