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
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	FilesExtensionID          = "io.modelcontextprotocol/files"
	ClientCapabilitiesMetaKey = "io.modelcontextprotocol/clientCapabilities"
	CredentialsInclude        = "include"
	CredentialsOmit           = "omit"
)

type (
	FilesClientCapabilities struct {
		Supported bool
		Upload    bool
		Download  bool
		Revision  string
	}

	FileDigest struct {
		Algorithm string `json:"algorithm"`
		Value     string `json:"value"`
	}

	FileInput struct {
		ID       string      `json:"id"`
		Name     string      `json:"name,omitempty"`
		MIMEType string      `json:"mimeType"`
		Size     int64       `json:"size"`
		Digest   *FileDigest `json:"digest,omitempty"`
		Data     *string     `json:"data,omitempty"`
	}

	UploadFormField struct {
		Name  string `json:"name"`
		Value string `json:"value"`
	}

	UploadForm struct {
		Fields    []UploadFormField `json:"fields"`
		FileField string            `json:"fileField"`
	}

	UploadTarget struct {
		FileID      string            `json:"fileId"`
		URL         string            `json:"url,omitempty"`
		Path        string            `json:"path,omitempty"`
		Method      string            `json:"method,omitempty"`
		Form        *UploadForm       `json:"form,omitempty"`
		Headers     map[string]string `json:"headers,omitempty"`
		Credentials string            `json:"credentials"`
		ExpiresAt   string            `json:"expiresAt,omitempty"`
	}

	UploadRequestMeta struct {
		Uploads []UploadTarget `json:"uploads"`
	}

	DownloadTarget struct {
		Name        string            `json:"name,omitempty"`
		MIMEType    string            `json:"mimeType"`
		Size        int64             `json:"size"`
		Digest      *FileDigest       `json:"digest,omitempty"`
		URL         string            `json:"url,omitempty"`
		Path        string            `json:"path,omitempty"`
		Headers     map[string]string `json:"headers,omitempty"`
		Credentials string            `json:"credentials"`
		ExpiresAt   string            `json:"expiresAt,omitempty"`
	}

	ResultFilesMeta struct {
		Downloads []DownloadTarget `json:"downloads"`
	}
)

// FilesServerCapability returns the server capability settings map for
// io.modelcontextprotocol/files.
func FilesServerCapability(upload bool, maxInlineBytes int64) map[string]any {
	settings := map[string]any{}

	if upload {
		settings["upload"] = map[string]any{}
	}

	if maxInlineBytes > 0 {
		settings["maxInlineBytes"] = maxInlineBytes
	}

	return settings
}

// ParseFilesClientCapabilities extracts io.modelcontextprotocol/files settings
// from the current request's _meta["io.modelcontextprotocol/clientCapabilities"].
func ParseFilesClientCapabilities(req mcp.Request) FilesClientCapabilities {
	if req == nil {
		return FilesClientCapabilities{}
	}

	params := req.GetParams()
	if params == nil {
		return FilesClientCapabilities{}
	}

	meta := params.GetMeta()
	if meta == nil {
		return FilesClientCapabilities{}
	}

	rawCaps, ok := meta[ClientCapabilitiesMetaKey].(map[string]any)
	if !ok {
		return FilesClientCapabilities{}
	}

	exts, ok := rawCaps["extensions"].(map[string]any)
	if !ok {
		return FilesClientCapabilities{}
	}

	rawExt, ok := exts[FilesExtensionID]
	if !ok {
		return FilesClientCapabilities{}
	}

	return parseFilesExtSettings(rawExt)
}

func parseFilesExtSettings(raw any) FilesClientCapabilities {
	settings, ok := raw.(map[string]any)
	if !ok {
		return FilesClientCapabilities{}
	}

	// Absent revision means the initial draft revision; unknown revisions
	// must disable the extension.
	if rev, ok := settings["revision"].(string); ok && rev != "" {
		return FilesClientCapabilities{Revision: rev}
	}

	caps := FilesClientCapabilities{Supported: true}

	if _, ok := settings["upload"].(map[string]any); ok {
		caps.Upload = true
	}

	if _, ok := settings["download"].(map[string]any); ok {
		caps.Download = true
	}

	return caps
}

// NewUploadRequestResult builds an input_required CallToolResult carrying
// io.modelcontextprotocol/files upload targets in _meta and requestState.
func NewUploadRequestResult(requestState string, targets ...UploadTarget) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		RequestState: requestState,
		Meta: mcp.Meta{
			FilesExtensionID: UploadRequestMeta{Uploads: targets},
		},
	}
}

// SetDownloadTargets attaches io.modelcontextprotocol/files download targets to
// a CallToolResult's _meta.
func SetDownloadTargets(res *mcp.CallToolResult, targets ...DownloadTarget) {
	if res == nil || len(targets) == 0 {
		return
	}

	if res.Meta == nil {
		res.Meta = mcp.Meta{}
	}

	res.Meta[FilesExtensionID] = ResultFilesMeta{Downloads: targets}
}

// FileInputJSONSchema returns a JSON Schema object for an x-mcp-file argument.
func FileInputJSONSchema(accept []string, maxSize int64) map[string]any {
	descriptor := map[string]any{}

	if len(accept) > 0 {
		descriptor["accept"] = accept
	}

	if maxSize > 0 {
		descriptor["maxSize"] = maxSize
	}

	return map[string]any{
		"type":       "object",
		"x-mcp-file": descriptor,
		"properties": map[string]any{
			"id": map[string]any{
				"type":      "string",
				"minLength": 1,
				"maxLength": 128,
			},
			"name": map[string]any{
				"type": "string",
			},
			"mimeType": map[string]any{
				"type": "string",
			},
			"size": map[string]any{
				"type":    "integer",
				"minimum": 0,
			},
			"digest": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"algorithm": map[string]any{"const": "sha-256"},
					"value":     map[string]any{"type": "string"},
				},
				"required": []string{"algorithm", "value"},
			},
			"data": map[string]any{
				"type": "string",
			},
		},
		"required": []string{"id", "mimeType", "size"},
	}
}
