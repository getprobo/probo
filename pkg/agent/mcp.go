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
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.probo.inc/probo/pkg/llm"
)

type (
	MCPServer struct {
		name    string
		session *mcp.ClientSession
		// connect opens session on first use; nil when the caller gave it.
		connect func(ctx context.Context) (*mcp.ClientSession, error)

		mu          sync.RWMutex
		cachedTools []Tool
		toolsCached bool
		// expires is zero when the server sent no TTL hint: the tools then
		// stay cached until ResetCache.
		expires time.Time
	}

	// mcpAuthTransport ends the run when the server refuses a request's
	// credentials.
	mcpAuthTransport struct {
		server string
		base   http.RoundTripper
	}

	mcpTool struct {
		server      *MCPServer
		name        string
		description string
		inputSchema json.RawMessage
		annotations llm.ToolAnnotations
	}
)

func NewMCPServer(name string, session *mcp.ClientSession) *MCPServer {
	return &MCPServer{
		name:    name,
		session: session,
	}
}

// NewHTTPMCPServer returns the MCP server at url, reached over streamable
// HTTP with client, or with a two-minute timeout when client is nil. A
// request must end on its own, since cancelling a run does not stop its
// tools. url is dialed as given: a caller that takes it from users passes a
// client that blocks private addresses. The first
// run that needs it connects with its ctx, and every run then shares the
// session and the tool list. Each request carries the ctx of the call that
// sends it, the ctx given to Run, Resume or Restore, so client's transport
// can set each run's credentials from req.Context(). The server must speak
// MCP 2026-07-28 or later and list the same tools to every caller. When the
// session closes, the next request connects again.
//
// A request the server answers with HTTP 401 ends the run with an
// *AbortRunError wrapping an *MCPAuthError.
func NewHTTPMCPServer(name, url string, client *http.Client) *MCPServer {
	hc := *cmp.Or(client, &http.Client{Timeout: 2 * time.Minute})
	hc.Transport = &mcpAuthTransport{server: name, base: cmp.Or(hc.Transport, http.DefaultTransport)}

	transport := &mcp.StreamableClientTransport{
		Endpoint:   url,
		HTTPClient: &hc,
		// Below 2026-07-28 the SDK would open a stream inside Connect,
		// retrying for seconds outside the run's ctx, before the session
		// is refused.
		DisableStandaloneSSE: true,
	}
	c := mcp.NewClient(&mcp.Implementation{Name: "probo-agent"}, nil)

	return &MCPServer{
		name: name,
		connect: func(ctx context.Context) (*mcp.ClientSession, error) {
			session, err := c.Connect(ctx, transport, nil)
			if err != nil {
				return nil, fmt.Errorf("cannot open session: %w", err)
			}

			// Below 2026-07-28, any failed request closes the session every
			// run shares.
			if v := session.InitializeResult().ProtocolVersion; v < "2026-07-28" {
				_ = session.Close()

				return nil, fmt.Errorf("server answered protocol %s, below 2026-07-28: server/discover failed or is not supported", v)
			}

			return session, nil
		},
	}
}

func (t *mcpAuthTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.base.RoundTrip(req)
	if err != nil || resp.StatusCode != http.StatusUnauthorized {
		return resp, err
	}

	// Read the body so the connection can be reused.
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
	_ = resp.Body.Close()

	// An error rather than the response: the SDK reports a 401 as plain
	// text.
	return nil, &AbortRunError{Err: &MCPAuthError{Server: t.server}}
}

func (s *MCPServer) Name() string {
	return s.name
}

func (s *MCPServer) Tools(ctx context.Context) ([]Tool, error) {
	s.mu.RLock()

	if s.cacheFresh() {
		cp := make([]Tool, len(s.cachedTools))
		copy(cp, s.cachedTools)
		s.mu.RUnlock()

		return cp, nil
	}

	s.mu.RUnlock()

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.cacheFresh() {
		cp := make([]Tool, len(s.cachedTools))
		copy(cp, s.cachedTools)

		return cp, nil
	}

	session, err := s.sessionLocked(ctx)
	if err != nil {
		return nil, err
	}

	var (
		allTools []*mcp.Tool
		cursor   string
		ttlMs    int
	)

	for {
		params := &mcp.ListToolsParams{}
		if cursor != "" {
			params.Cursor = cursor
		}

		result, err := session.ListTools(ctx, params)
		if err != nil {
			// A failed refresh keeps the last list for a minute; a refused
			// credential still ends the run. shortcut: the runs queued behind
			// the refresh wait for it; refresh outside s.mu if that matters.
			if _, refused := errors.AsType[*AbortRunError](err); s.toolsCached && !refused {
				s.expires = time.Now().Add(time.Minute)

				return slices.Clone(s.cachedTools), nil
			}

			return nil, fmt.Errorf("cannot list tools from MCP server %q: %w", s.name, err)
		}

		allTools = append(allTools, result.Tools...)

		if result.TTLMs > 0 && (ttlMs == 0 || result.TTLMs < ttlMs) {
			ttlMs = result.TTLMs
		}

		if result.NextCursor == "" {
			break
		}

		cursor = result.NextCursor
	}

	tools := make([]Tool, len(allTools))
	for i, t := range allTools {
		tool, err := newMCPTool(s, t)
		if err != nil {
			return nil, err
		}

		tools[i] = tool
	}

	s.cachedTools = tools
	s.toolsCached = true
	s.expires = time.Time{}

	if ttlMs > 0 {
		s.expires = time.Now().Add(time.Duration(ttlMs) * time.Millisecond)
	}

	return tools, nil
}

// sessionFor returns the session, connecting when there is none.
func (s *MCPServer) sessionFor(ctx context.Context) (*mcp.ClientSession, error) {
	s.mu.RLock()
	session := s.session
	s.mu.RUnlock()

	if session != nil {
		return session, nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	return s.sessionLocked(ctx)
}

// sessionLocked is sessionFor with s.mu held for writing.
func (s *MCPServer) sessionLocked(ctx context.Context) (*mcp.ClientSession, error) {
	if s.session != nil || s.connect == nil {
		return s.session, nil
	}

	session, err := s.connect(ctx)
	if err != nil {
		return nil, fmt.Errorf("cannot connect to MCP server %q: %w", s.name, err)
	}

	s.session = session

	// The SDK closes even a 2026-07-28 session on a 2xx answer it cannot
	// read, such as a proxy's error page; the next request connects again.
	go func() {
		_ = session.Wait()

		s.mu.Lock()
		defer s.mu.Unlock()

		if s.session == session {
			s.session = nil
		}
	}()

	return session, nil
}

// cacheFresh reports whether the cached tools may be used. s.mu must be
// held.
func (s *MCPServer) cacheFresh() bool {
	return s.toolsCached && (s.expires.IsZero() || time.Now().Before(s.expires))
}

// ResetCache clears the cached tool definitions, forcing the next call to
// Tools to list them again. A session at MCP 2026-07-28 or later keeps its
// own copy until the server's TTL hint ends, and the SDK offers no way to
// clear it.
func (s *MCPServer) ResetCache() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.cachedTools = nil
	s.toolsCached = false
}

func newMCPTool(s *MCPServer, t *mcp.Tool) (*mcpTool, error) {
	schema, err := json.Marshal(t.InputSchema)
	if err != nil {
		return nil, fmt.Errorf("cannot marshal input schema for tool %q: %w", t.Name, err)
	}

	tool := &mcpTool{
		server:      s,
		name:        t.Name,
		description: t.Description,
		inputSchema: schema,
	}

	// MCP gives the tool's own title precedence over the annotation's.
	tool.annotations.Title = t.Title
	if a := t.Annotations; a != nil {
		tool.annotations = llm.ToolAnnotations{
			Title:       cmp.Or(t.Title, a.Title),
			ReadOnly:    a.ReadOnlyHint,
			Destructive: a.DestructiveHint,
			Idempotent:  a.IdempotentHint,
			OpenWorld:   a.OpenWorldHint,
		}
	}

	return tool, nil
}

func (t *mcpTool) Name() string { return t.name }

func (t *mcpTool) Definition() llm.Tool {
	return llm.Tool{
		Name:        t.name,
		Description: t.description,
		Parameters:  t.inputSchema,
		Annotations: t.annotations,
	}
}

func (t *mcpTool) Execute(ctx context.Context, arguments string) (ToolResult, error) {
	var args map[string]any
	if arguments != "" {
		if err := json.Unmarshal([]byte(arguments), &args); err != nil {
			return ToolResult{
				Content: fmt.Sprintf("Invalid arguments: %s", err.Error()),
				IsError: true,
			}, nil
		}
	}

	session, err := t.server.sessionFor(ctx)
	if err != nil {
		return ToolResult{}, fmt.Errorf("cannot call MCP tool %q: %w", t.name, err)
	}

	result, err := session.CallTool(
		ctx,
		&mcp.CallToolParams{
			Name:      t.name,
			Arguments: args,
		},
	)
	if err != nil {
		return ToolResult{}, fmt.Errorf("cannot call MCP tool %q: %w", t.name, err)
	}

	content := extractMCPContent(result)

	return ToolResult{
		Content: content,
		IsError: result.IsError,
	}, nil
}

func extractMCPContent(result *mcp.CallToolResult) string {
	if result == nil {
		return ""
	}

	var parts []string

	for _, c := range result.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			parts = append(parts, tc.Text)
		}
	}

	if len(parts) > 0 {
		return strings.Join(parts, "\n")
	}

	if result.StructuredContent != nil {
		data, err := json.Marshal(result.StructuredContent)
		if err == nil {
			return string(data)
		}
	}

	return ""
}
