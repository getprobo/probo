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

package mcpfiles

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFilesServerCapability(t *testing.T) {
	t.Parallel()

	capMap := FilesServerCapability(true, 1048576)
	assert.Equal(t, map[string]any{}, capMap["upload"])
	assert.Equal(t, int64(1048576), capMap["maxInlineBytes"])

	inlineOnly := FilesServerCapability(false, 512)
	assert.NotContains(t, inlineOnly, "upload")
	assert.Equal(t, int64(512), inlineOnly["maxInlineBytes"])
}

func TestParseFilesClientCapabilities(t *testing.T) {
	t.Parallel()

	t.Run("meta with upload and download", func(t *testing.T) {
		t.Parallel()

		req := &mcp.CallToolRequest{
			Params: &mcp.CallToolParamsRaw{
				Meta: mcp.Meta{
					ClientCapabilitiesMetaKey: map[string]any{
						"extensions": map[string]any{
							FilesExtensionID: map[string]any{
								"upload":   map[string]any{},
								"download": map[string]any{},
							},
						},
					},
				},
			},
		}

		caps := ParseFilesClientCapabilities(req)
		assert.True(t, caps.Supported)
		assert.True(t, caps.Upload)
		assert.True(t, caps.Download)
	})

	t.Run("unknown revision disables extension", func(t *testing.T) {
		t.Parallel()

		req := &mcp.CallToolRequest{
			Params: &mcp.CallToolParamsRaw{
				Meta: mcp.Meta{
					ClientCapabilitiesMetaKey: map[string]any{
						"extensions": map[string]any{
							FilesExtensionID: map[string]any{
								"upload":   map[string]any{},
								"revision": "2099-01-01",
							},
						},
					},
				},
			},
		}

		caps := ParseFilesClientCapabilities(req)
		assert.False(t, caps.Supported)
		assert.Equal(t, "2099-01-01", caps.Revision)
	})

	t.Run("missing extension", func(t *testing.T) {
		t.Parallel()

		caps := ParseFilesClientCapabilities(&mcp.CallToolRequest{
			Params: &mcp.CallToolParamsRaw{},
		})
		assert.False(t, caps.Supported)
	})
}

func TestSetDownloadTargets(t *testing.T) {
	t.Parallel()

	res := &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: "done"}},
	}
	SetDownloadTargets(
		res,
		DownloadTarget{
			Name:        "report.pdf",
			MIMEType:    "application/pdf",
			Size:        42,
			URL:         "https://example.com/report.pdf",
			Credentials: CredentialsOmit,
		},
	)

	raw, err := json.Marshal(res)
	require.NoError(t, err)

	var decoded map[string]any
	require.NoError(t, json.Unmarshal(raw, &decoded))

	meta := decoded["_meta"].(map[string]any)
	ext := meta[FilesExtensionID].(map[string]any)
	downloads := ext["downloads"].([]any)
	require.Len(t, downloads, 1)

	first := downloads[0].(map[string]any)
	assert.Equal(t, "report.pdf", first["name"])
	assert.Equal(t, "application/pdf", first["mimeType"])
	assert.Equal(t, "omit", first["credentials"])
}

func TestFilesUploadMiddleware(t *testing.T) {
	t.Parallel()

	expected := &UploadRequiredResult{
		ResultType: ResultTypeUploadRequired,
		Uploads: []UploadTarget{
			{
				FileID:      "file-1",
				Path:        "uploads/tok-123",
				Method:      "PUT",
				Credentials: CredentialsInclude,
			},
		},
		RequestState: "tok-123",
	}

	mw := FilesUploadMiddleware()
	handler := mw(func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
		return nil, &UploadRequiredError{Result: expected}
	})

	t.Run("converts when request declares upload", func(t *testing.T) {
		t.Parallel()

		req := &mcp.CallToolRequest{
			Params: &mcp.CallToolParamsRaw{
				Meta: mcp.Meta{
					ClientCapabilitiesMetaKey: map[string]any{
						"extensions": map[string]any{
							FilesExtensionID: map[string]any{
								"upload": map[string]any{},
							},
						},
					},
				},
			},
		}

		res, err := handler(context.Background(), "tools/call", req)
		require.NoError(t, err)

		uploadRes, ok := res.(*UploadRequiredResult)
		require.True(t, ok)

		raw, err := json.Marshal(uploadRes)
		require.NoError(t, err)

		var decoded map[string]any
		require.NoError(t, json.Unmarshal(raw, &decoded))
		assert.Equal(t, ResultTypeUploadRequired, decoded["resultType"])
		assert.Equal(t, "tok-123", decoded["requestState"])
	})

	t.Run("returns tool error when request omits upload capability", func(t *testing.T) {
		t.Parallel()

		res, err := handler(context.Background(), "tools/call", &mcp.CallToolRequest{
			Params: &mcp.CallToolParamsRaw{},
		})
		require.NoError(t, err)

		toolRes, ok := res.(*mcp.CallToolResult)
		require.True(t, ok)
		assert.True(t, toolRes.IsError)
	})
}
