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

package agent_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.probo.inc/probo/pkg/agent"
	"go.probo.inc/probo/pkg/llm"
	"go.probo.inc/probo/pkg/llm/llmtest"
)

type (
	tokenKey struct{}

	// tokenTransport sets each request's bearer token from its ctx, as a
	// caller's transport would.
	tokenTransport struct{}

	// fakeProbo is an MCP server that, like Probo's, keeps no session and
	// answers HTTP 401 to any token but alice's and bob's.
	fakeProbo struct {
		mu      sync.Mutex
		methods map[string]int
		gets    int
		// down answers every request with HTTP 500.
		down atomic.Bool
		// garbleOnce answers the next request with a 200 HTML page, as a
		// proxy might during a deploy.
		garbleOnce atomic.Bool
	}
)

func (tokenTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	if token, ok := req.Context().Value(tokenKey{}).(string); ok {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	return http.DefaultTransport.RoundTrip(req)
}

func (f *fakeProbo) count(method string) int {
	f.mu.Lock()
	defer f.mu.Unlock()

	return f.methods[method]
}

func (f *fakeProbo) record(r *http.Request, body []byte) {
	var msg struct {
		Method string `json:"method"`
	}

	_ = json.Unmarshal(body, &msg)

	f.mu.Lock()
	defer f.mu.Unlock()

	if r.Method == http.MethodGet {
		f.gets++
	} else {
		f.methods[msg.Method]++
	}
}

// newFakeProbo serves whoami, which echoes the request's Authorization,
// and forbidden, which the server refuses with HTTP 403. versions limits
// the protocol versions it speaks; ttl is its tools/list hint.
func newFakeProbo(t *testing.T, versions []string, ttl time.Duration) (*fakeProbo, string) {
	t.Helper()

	f := &fakeProbo{methods: map[string]int{}}

	server := mcp.NewServer(
		&mcp.Implementation{Name: "fake-probo"},
		&mcp.ServerOptions{SupportedProtocolVersions: versions},
	)

	type input struct{}

	mcp.AddTool(
		server,
		&mcp.Tool{Name: "whoami"},
		func(_ context.Context, req *mcp.CallToolRequest, _ input) (*mcp.CallToolResult, any, error) {
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: req.Extra.Header.Get("Authorization")}}}, nil, nil
		},
	)
	mcp.AddTool(
		server,
		&mcp.Tool{Name: "forbidden"},
		func(context.Context, *mcp.CallToolRequest, input) (*mcp.CallToolResult, any, error) {
			return &mcp.CallToolResult{}, nil, nil
		},
	)
	server.AddReceivingMiddleware(func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			res, err := next(ctx, method, req)
			if list, ok := res.(*mcp.ListToolsResult); ok && err == nil {
				list.TTLMs = int(ttl.Milliseconds())
			}

			return res, err
		}
	})

	handler := mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return server },
		&mcp.StreamableHTTPOptions{Stateless: true},
	)

	hs := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		r.Body = io.NopCloser(bytes.NewReader(body))
		f.record(r, body)

		switch auth := r.Header.Get("Authorization"); {
		case auth != "Bearer alice" && auth != "Bearer bob":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"errors":[{"message":"authentication is required"}]}`))
		case f.down.Load():
			http.Error(w, "down", http.StatusInternalServerError)
		case f.garbleOnce.CompareAndSwap(true, false):
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte("<html>maintenance</html>"))
		case bytes.Contains(body, []byte(`"forbidden"`)):
			http.Error(w, "forbidden", http.StatusForbidden)
		default:
			handler.ServeHTTP(w, r)
		}
	}))
	t.Cleanup(hs.Close)

	return f, hs.URL
}

func newProbo(url string) *agent.MCPServer {
	return agent.NewHTTPMCPServer("probo", url, &http.Client{Transport: tokenTransport{}})
}

func as(token string) context.Context {
	return context.WithValue(context.Background(), tokenKey{}, token)
}

// callAs runs the server's tool named name with token's credentials.
func callAs(t *testing.T, s *agent.MCPServer, token, name string) (agent.ToolResult, error) {
	t.Helper()

	tools, err := s.Tools(as(token))
	if err != nil {
		return agent.ToolResult{}, err
	}

	for _, tool := range tools {
		if tool.Name() == name {
			return tool.Execute(as(token), `{}`)
		}
	}

	t.Fatalf("no tool named %q", name)

	return agent.ToolResult{}, nil
}

func requireAuthError(t *testing.T, err error) {
	t.Helper()

	var authErr *agent.MCPAuthError
	require.ErrorAs(t, err, &authErr)
	assert.Equal(t, "probo", authErr.Server)

	var abortErr *agent.AbortRunError
	require.ErrorAs(t, err, &abortErr, "a refused credential ends the run")
}

func TestNewHTTPMCPServer_EachRequestCarriesItsRunsCredentials(t *testing.T) {
	t.Parallel()

	f, url := newFakeProbo(t, nil, 5*time.Minute)
	s := newProbo(url)

	var wg sync.WaitGroup

	for i := range 40 {
		token := []string{"alice", "bob"}[i%2]

		wg.Go(func() {
			result, err := callAs(t, s, token, "whoami")
			assert.NoError(t, err)
			assert.Equal(t, "Bearer "+token, result.Content)
		})
	}

	wg.Wait()

	assert.Equal(t, 1, f.count("server/discover"), "every run shares one session")
	assert.Equal(t, 1, f.count("tools/list"), "and one tool list")
}

func TestNewHTTPMCPServer_RefusedCredentials(t *testing.T) {
	t.Parallel()

	t.Run(
		"a call ends with an auth error and the session stays",
		func(t *testing.T) {
			t.Parallel()

			_, url := newFakeProbo(t, nil, 5*time.Minute)
			s := newProbo(url)

			_, err := callAs(t, s, "alice", "whoami")
			require.NoError(t, err)

			_, err = callAs(t, s, "expired", "whoami")
			requireAuthError(t, err)

			result, err := callAs(t, s, "bob", "whoami")
			require.NoError(t, err)
			assert.Equal(t, "Bearer bob", result.Content)
		},
	)

	t.Run(
		"a refused first connection is tried again",
		func(t *testing.T) {
			t.Parallel()

			_, url := newFakeProbo(t, nil, 5*time.Minute)
			s := newProbo(url)

			_, err := s.Tools(as("expired"))
			requireAuthError(t, err)

			result, err := callAs(t, s, "alice", "whoami")
			require.NoError(t, err)
			assert.Equal(t, "Bearer alice", result.Content)
		},
	)

	t.Run(
		"another HTTP error answers the call",
		func(t *testing.T) {
			t.Parallel()

			_, url := newFakeProbo(t, nil, 5*time.Minute)
			s := newProbo(url)

			_, err := callAs(t, s, "alice", "forbidden")
			require.Error(t, err)

			var abortErr *agent.AbortRunError
			assert.False(t, errors.As(err, &abortErr), "the model sees it")

			_, err = callAs(t, s, "alice", "whoami")
			require.NoError(t, err)
		},
	)
}

func TestNewHTTPMCPServer_ConnectsAgainAfterTheSessionCloses(t *testing.T) {
	t.Parallel()

	f, url := newFakeProbo(t, nil, 5*time.Minute)
	s := newProbo(url)

	_, err := callAs(t, s, "alice", "whoami")
	require.NoError(t, err)

	// An answer the SDK cannot read closes the session.
	f.garbleOnce.Store(true)

	_, err = callAs(t, s, "alice", "whoami")
	require.Error(t, err)

	require.Eventually(
		t,
		func() bool {
			result, err := callAs(t, s, "bob", "whoami")

			return err == nil && result.Content == "Bearer bob"
		},
		5*time.Second,
		10*time.Millisecond,
	)
	assert.Equal(t, 2, f.count("server/discover"))
}

func TestNewHTTPMCPServer_RefusesOlderProtocols(t *testing.T) {
	t.Parallel()

	f, url := newFakeProbo(t, []string{"2025-11-25"}, 5*time.Minute)

	_, err := newProbo(url).Tools(as("alice"))
	require.ErrorContains(t, err, "server answered protocol 2025-11-25, below 2026-07-28")
	assert.Zero(t, f.gets, "the refused session opens no stream")
}

func TestNewHTTPMCPServer_ToolListExpiresWithItsHint(t *testing.T) {
	t.Parallel()

	t.Run(
		"listed again after the hint",
		func(t *testing.T) {
			t.Parallel()

			f, url := newFakeProbo(t, nil, 50*time.Millisecond)
			s := newProbo(url)

			for range 2 {
				_, err := s.Tools(as("alice"))
				require.NoError(t, err)
			}

			assert.Equal(t, 1, f.count("tools/list"))

			time.Sleep(80 * time.Millisecond)

			_, err := s.Tools(as("alice"))
			require.NoError(t, err)
			assert.Equal(t, 2, f.count("tools/list"))
			assert.Equal(t, 1, f.count("server/discover"), "the session is kept")
		},
	)

	t.Run(
		"kept when the refresh fails",
		func(t *testing.T) {
			t.Parallel()

			f, url := newFakeProbo(t, nil, 50*time.Millisecond)
			s := newProbo(url)

			_, err := s.Tools(as("alice"))
			require.NoError(t, err)

			time.Sleep(80 * time.Millisecond)
			f.down.Store(true)

			var wg sync.WaitGroup

			for range 5 {
				wg.Go(func() {
					tools, err := s.Tools(as("alice"))
					assert.NoError(t, err)
					assert.Len(t, tools, 2)
				})
			}

			wg.Wait()

			assert.Equal(t, 2, f.count("tools/list"), "one failed refresh, then the kept list")
		},
	)

	t.Run(
		"a refused credential still ends the refresh",
		func(t *testing.T) {
			t.Parallel()

			_, url := newFakeProbo(t, nil, 50*time.Millisecond)
			s := newProbo(url)

			_, err := s.Tools(as("alice"))
			require.NoError(t, err)

			time.Sleep(80 * time.Millisecond)

			_, err = s.Tools(as("expired"))
			requireAuthError(t, err)
		},
	)

	t.Run(
		"kept without a hint",
		func(t *testing.T) {
			t.Parallel()

			f, url := newFakeProbo(t, nil, 0)
			s := newProbo(url)

			for range 3 {
				_, err := s.Tools(as("alice"))
				require.NoError(t, err)
			}

			assert.Equal(t, 1, f.count("tools/list"))
		},
	)
}

func TestNewHTTPMCPServer_RefusedCredentialsEndTheRun(t *testing.T) {
	t.Parallel()

	callWhoami := llmtest.ToolCallResponse(llm.ToolCall{ID: "t1", Function: llm.FunctionCall{Name: "whoami", Arguments: `{}`}})

	t.Run(
		"on a call",
		func(t *testing.T) {
			t.Parallel()

			_, url := newFakeProbo(t, nil, 5*time.Minute)
			s := newProbo(url)

			_, err := s.Tools(as("alice"))
			require.NoError(t, err)

			provider := &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{callWhoami, llmtest.StopResponse("never")}}
			ag := agent.New("assistant", newTestClient(provider), agent.WithModel("test-model"), agent.WithToolsets(s))

			_, err = ag.Run(as("expired"), []llm.Message{userMessage("who am I?")})
			requireAuthError(t, err)
			assert.Len(t, provider.Requests(), 1, "the model is not asked to explain it")
		},
	)

	t.Run(
		"on the tool list, before the first model call",
		func(t *testing.T) {
			t.Parallel()

			_, url := newFakeProbo(t, nil, 5*time.Minute)

			provider := &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("never")}}
			hook := &recordingHook{}
			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithToolsets(newProbo(url)),
				agent.WithHooks(hook),
			)

			_, err := ag.Run(as("expired"), []llm.Message{userMessage("who am I?")})
			requireAuthError(t, err)
			assert.Empty(t, provider.Requests())
			assert.True(t, hook.runEnded)
		},
	)

	t.Run(
		"in a sub-agent",
		func(t *testing.T) {
			t.Parallel()

			_, url := newFakeProbo(t, nil, 5*time.Minute)

			inner := agent.New(
				"inner",
				newTestClient(&llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("never")}}),
				agent.WithModel("test-model"),
				agent.WithToolsets(newProbo(url)),
			)
			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(llm.ToolCall{ID: "o1", Function: llm.FunctionCall{Name: "ask", Arguments: `{"input":"who am I?"}`}}),
					llmtest.StopResponse("never"),
				},
			}
			outer := agent.New(
				"outer",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(inner.AsTool("ask", "Asks")),
			)

			_, err := outer.Run(as("expired"), []llm.Message{userMessage("who am I?")})
			requireAuthError(t, err)
			assert.Len(t, provider.Requests(), 1)
		},
	)

	t.Run(
		"with the credentials of the resume",
		func(t *testing.T) {
			t.Parallel()

			_, url := newFakeProbo(t, nil, 5*time.Minute)
			s := newProbo(url)

			for _, resumeAs := range []string{"expired", "bob"} {
				provider := &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{callWhoami, llmtest.StopResponse("done")}}
				ag := agent.New(
					"assistant",
					newTestClient(provider),
					agent.WithModel("test-model"),
					agent.WithToolsets(s),
					agent.WithApproval(agent.ApprovalConfig{ToolNames: []string{"whoami"}}),
				)

				_, err := ag.Run(as("alice"), []llm.Message{userMessage("who am I?")})

				var interrupted *agent.InterruptedError
				require.ErrorAs(t, err, &interrupted)

				result, err := agent.Resume(
					as(resumeAs),
					interrupted,
					agent.ResumeInput{Approvals: map[string]agent.ApprovalResult{"t1": {Approved: true}}},
				)
				if resumeAs == "expired" {
					requireAuthError(t, err)

					continue
				}

				require.NoError(t, err)
				assert.Equal(t, "Bearer bob", result.Messages[len(result.Messages)-2].Text())
			}
		},
	)
}
