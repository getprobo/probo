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

	t.Run(
		"meta with upload and download",
		func(t *testing.T) {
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
		},
	)

	t.Run(
		"unknown revision disables extension",
		func(t *testing.T) {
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
		},
	)

	t.Run(
		"missing extension",
		func(t *testing.T) {
			t.Parallel()

			caps := ParseFilesClientCapabilities(
				&mcp.CallToolRequest{
					Params: &mcp.CallToolParamsRaw{},
				},
			)
			assert.False(t, caps.Supported)
		},
	)
}

func TestNewUploadRequestResult(t *testing.T) {
	t.Parallel()

	res := NewUploadRequestResult(
		"tok-123",
		UploadTarget{
			FileID:      "file-1",
			Path:        "/uploads/tok-123",
			Method:      "PUT",
			Headers:     map[string]string{"Content-Type": "application/octet-stream"},
			Credentials: CredentialsInclude,
		},
	)

	assert.Equal(t, "tok-123", res.RequestState)
	assert.Empty(t, res.Content)
	assert.Empty(t, res.InputRequests)

	raw, err := json.Marshal(res)
	require.NoError(t, err)

	var decoded map[string]any
	require.NoError(t, json.Unmarshal(raw, &decoded))

	assert.Equal(t, "tok-123", decoded["requestState"])

	meta := decoded["_meta"].(map[string]any)
	ext := meta[FilesExtensionID].(map[string]any)
	uploads := ext["uploads"].([]any)
	require.Len(t, uploads, 1)

	first := uploads[0].(map[string]any)
	assert.Equal(t, "file-1", first["fileId"])
	assert.Equal(t, "/uploads/tok-123", first["path"])
	assert.Equal(t, "PUT", first["method"])
	assert.Equal(t, map[string]any{"Content-Type": "application/octet-stream"}, first["headers"])
	assert.Equal(t, "include", first["credentials"])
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
