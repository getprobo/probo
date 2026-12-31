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

package mcp_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/testutil"
)

const (
	filesExtensionID   = "io.modelcontextprotocol/files"
	mcpProtocolVersion = "2026-07-28"
)

type fileTransferResult struct {
	ResultType   string `json:"resultType"`
	RequestState string `json:"requestState"`
	IsError      bool   `json:"isError"`
	Meta         map[string]struct {
		Uploads []struct {
			FileID      string            `json:"fileId"`
			Path        string            `json:"path"`
			Method      string            `json:"method"`
			Headers     map[string]string `json:"headers"`
			Credentials string            `json:"credentials"`
		} `json:"uploads"`
	} `json:"_meta"`
	StructuredContent struct {
		ID       string `json:"id"`
		FileName string `json:"file_name"`
		MimeType string `json:"mime_type"`
		Size     int    `json:"size"`
	} `json:"structuredContent"`
}

type fileTransferClient struct {
	t     *testing.T
	token string
}

// call sends a stateless tools/call. withUpload declares the client's upload
// capability.
func (c fileTransferClient) call(
	baseURL string,
	args map[string]any,
	requestState string,
	withUpload bool,
) (result fileTransferResult, errorCode int) {
	c.t.Helper()

	capabilities := map[string]any{}
	if withUpload {
		capabilities["extensions"] = map[string]any{
			filesExtensionID: map[string]any{"upload": map[string]any{}},
		}
	}

	params := map[string]any{
		"name":      "uploadFileTransfer",
		"arguments": args,
		"_meta": map[string]any{
			"io.modelcontextprotocol/protocolVersion":    mcpProtocolVersion,
			"io.modelcontextprotocol/clientCapabilities": capabilities,
			"io.modelcontextprotocol/clientInfo":         map[string]any{"name": "e2e", "version": "1.0.0"},
		},
	}
	if requestState != "" {
		params["requestState"] = requestState
	}

	body, err := json.Marshal(
		map[string]any{
			"jsonrpc": "2.0",
			"id":      1,
			"method":  "tools/call",
			"params":  params,
		},
	)
	require.NoError(c.t, err)

	status, header, raw := c.do(
		http.MethodPost,
		baseURL+"/api/mcp/v1",
		body,
		map[string]string{
			"Content-Type":         "application/json",
			"Accept":               "application/json, text/event-stream",
			"Mcp-Protocol-Version": mcpProtocolVersion,
			"Mcp-Method":           "tools/call",
			"Mcp-Name":             "uploadFileTransfer",
		},
	)

	if bytes.HasPrefix([]byte(header.Get("Content-Type")), []byte("text/event-stream")) {
		_, data, found := bytes.Cut(raw, []byte("data: "))
		require.True(c.t, found, "no event data in %s", raw)

		raw, _, _ = bytes.Cut(data, []byte("\n"))
	}

	var response struct {
		Result fileTransferResult `json:"result"`
		Error  *struct {
			Code int `json:"code"`
		} `json:"error"`
	}
	require.NoError(c.t, json.Unmarshal(raw, &response), "status %d: %s", status, raw)

	if response.Error != nil {
		return response.Result, response.Error.Code
	}

	return response.Result, 0
}

func (c fileTransferClient) put(baseURL, path string, content []byte) int {
	c.t.Helper()

	status, _, _ := c.do(
		http.MethodPut,
		baseURL+"/api/mcp/v1"+path,
		content,
		map[string]string{
			"Content-Type":   "application/octet-stream",
			"Sec-Fetch-Site": "cross-site",
		},
	)

	return status
}

func (c fileTransferClient) do(
	method string,
	url string,
	body []byte,
	headers map[string]string,
) (int, http.Header, []byte) {
	c.t.Helper()

	req, err := http.NewRequestWithContext(c.t.Context(), method, url, bytes.NewReader(body))
	require.NoError(c.t, err)

	req.Header.Set("Authorization", "Bearer "+c.token)

	for name, value := range headers {
		req.Header.Set(name, value)
	}

	resp, err := http.DefaultClient.Do(req)
	require.NoError(c.t, err)

	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(resp.Body)
	require.NoError(c.t, err)

	return resp.StatusCode, resp.Header, raw
}

func TestMCP_UploadFileTransfer_AcrossInstances(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	other := testutil.NewClient(t, testutil.RoleOwner)
	scopes := []string{"v1:org", "v1:document"}
	client := fileTransferClient{t: t, token: owner.CreateOAuth2AccessToken("e2e-files", scopes)}
	intruder := fileTransferClient{t: t, token: other.CreateOAuth2AccessToken("e2e-files", scopes)}

	first := owner.BaseURL()
	second := testutil.StartIsolatedEnv(t, testutil.IsolatedEnvOptions{}).BaseURL

	// Above the inline limit, so only an out-of-band upload can carry it.
	content := bytes.Repeat([]byte("0123456789abcdef"), 3<<16)
	digest := sha256.Sum256(content)
	args := map[string]any{
		"organization_id": owner.GetOrganizationID().String(),
		"file": map[string]any{
			"id":       "file-1",
			"name":     "large.txt",
			"mimeType": "text/plain",
			"size":     len(content),
			"digest": map[string]any{
				"algorithm": "sha-256",
				"value":     base64.RawURLEncoding.EncodeToString(digest[:]),
			},
		},
	}

	_, code := client.call(first, args, "", false)
	assert.Equal(t, -32021, code, "missing upload capability")

	requested, code := client.call(first, args, "", true)
	require.Zero(t, code)
	require.False(t, requested.IsError)
	assert.Equal(t, "input_required", requested.ResultType)
	require.NotEmpty(t, requested.RequestState)
	require.Len(t, requested.Meta[filesExtensionID].Uploads, 1)

	target := requested.Meta[filesExtensionID].Uploads[0]
	assert.Equal(t, "file-1", target.FileID)
	assert.Equal(t, http.MethodPut, target.Method)
	assert.Equal(t, "include", target.Credentials)

	early, code := client.call(second, args, requested.RequestState, true)
	require.Zero(t, code)
	assert.True(t, early.IsError, "nothing was uploaded yet")

	assert.Equal(t, http.StatusNotFound, intruder.put(second, target.Path, content))
	assert.Equal(t, http.StatusBadRequest, client.put(second, target.Path, content[1:]))
	require.Equal(t, http.StatusNoContent, client.put(second, target.Path, content))
	assert.Equal(t, http.StatusConflict, client.put(first, target.Path, content))

	tamperedFile := maps.Clone(args["file"].(map[string]any))
	tamperedFile["name"] = "renamed.txt"
	tampered := maps.Clone(args)
	tampered["file"] = tamperedFile

	_, code = client.call(first, tampered, requested.RequestState, true)
	assert.Equal(t, -32602, code, "arguments changed")

	_, code = client.call(first, args, "unknown", true)
	assert.Equal(t, -32602, code, "unknown state")

	completed, code := client.call(first, args, requested.RequestState, true)
	require.Zero(t, code)
	require.False(t, completed.IsError)
	require.NotEmpty(t, completed.StructuredContent.ID)
	assert.Equal(t, "large.txt", completed.StructuredContent.FileName)
	assert.Equal(t, len(content), completed.StructuredContent.Size)

	repeated, code := client.call(second, args, requested.RequestState, true)
	require.Zero(t, code)
	assert.Equal(t, completed.StructuredContent.ID, repeated.StructuredContent.ID)

	status, _, stored := client.do(
		http.MethodGet,
		first+"/api/files/v1/"+completed.StructuredContent.ID,
		nil,
		nil,
	)
	require.Equal(t, http.StatusOK, status)
	assert.True(t, bytes.Equal(content, stored), "stored bytes differ from the uploaded bytes")
}

func TestMCP_UploadFileTransfer_Inline(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	client := testutil.NewMCPClient(t, owner)
	args := map[string]any{
		"organization_id": owner.GetOrganizationID().String(),
		"file": map[string]any{
			"id":       "file-1",
			"name":     "note.txt",
			"mimeType": "text/plain",
			"size":     5,
			"data":     base64.StdEncoding.EncodeToString([]byte("hello")),
		},
	}

	var uploaded struct {
		ID   string `json:"id"`
		Size int    `json:"size"`
	}
	client.CallToolInto("uploadFileTransfer", args, &uploaded)
	require.NotEmpty(t, uploaded.ID)
	assert.Equal(t, 5, uploaded.Size)

	auditor := testutil.NewClientInOrg(t, testutil.RoleAuditor, owner)
	msg := testutil.NewMCPClient(t, auditor).CallToolExpectToolError("uploadFileTransfer", args)
	assert.Contains(t, msg, "permission denied")
}
