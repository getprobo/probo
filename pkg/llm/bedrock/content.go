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

package bedrock

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"strings"

	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime/document"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime/types"
	"github.com/google/jsonschema-go/jsonschema"
	"go.probo.inc/probo/pkg/llm"
)

var (
	imageFormats = map[string]types.ImageFormat{
		"image/png":  types.ImageFormatPng,
		"image/jpeg": types.ImageFormatJpeg,
		"image/gif":  types.ImageFormatGif,
		"image/webp": types.ImageFormatWebp,
	}
	documentFormats = map[string]types.DocumentFormat{
		"application/pdf":          types.DocumentFormatPdf,
		"application/csv":          types.DocumentFormatCsv,
		"text/csv":                 types.DocumentFormatCsv,
		"text/plain":               types.DocumentFormatTxt,
		"text/markdown":            types.DocumentFormatMd,
		"text/html":                types.DocumentFormatHtml,
		"application/msword":       types.DocumentFormatDoc,
		"application/vnd.ms-excel": types.DocumentFormatXls,
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document": types.DocumentFormatDocx,
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":       types.DocumentFormatXlsx,
	}
)

func userBlocks(msg llm.Message) ([]types.ContentBlock, error) {
	var (
		blocks    []types.ContentBlock
		documents int
	)

	for _, p := range msg.Parts {
		var mediaType, data string

		switch part := p.(type) {
		case llm.TextPart:
			if strings.TrimSpace(part.Text) != "" {
				blocks = append(blocks, &types.ContentBlockMemberText{Value: part.Text})
			}

			continue
		case llm.FilePart:
			var err error

			mediaType, _, err = mime.ParseMediaType(part.MimeType)
			if err != nil {
				return nil, errors.New("invalid evidence MIME type")
			}

			data = part.Data
		case llm.ImagePart:
			header, encoded, found := strings.Cut(part.URL, ";base64,")

			mediaType, _ = strings.CutPrefix(header, "data:")
			if !found || !strings.HasPrefix(header, "data:image/") {
				return nil, errors.New("expected inline base64 data URL for Bedrock image")
			}

			data = encoded
		default:
			return nil, fmt.Errorf("unsupported Bedrock input part %T", p)
		}

		content, err := base64.StdEncoding.DecodeString(data)
		if err != nil || len(content) == 0 {
			return nil, errors.New("invalid or empty base64 file data")
		}

		if format, ok := imageFormats[mediaType]; ok {
			image := types.ImageBlock{
				Format: format,
				Source: &types.ImageSourceMemberBytes{Value: content},
			}
			blocks = append(blocks, &types.ContentBlockMemberImage{Value: image})

			continue
		}

		format, ok := documentFormats[mediaType]
		if !ok {
			return nil, fmt.Errorf("unsupported Bedrock file type %q", mediaType)
		}

		// Converse treats names as instructions. The evidence describer
		// already supplies the original filename in its text prompt.
		documents++
		doc := types.DocumentBlock{
			Name:   new(fmt.Sprintf("Document %d", documents)),
			Format: format,
			Source: &types.DocumentSourceMemberBytes{Value: content},
		}
		blocks = append(blocks, &types.ContentBlockMemberDocument{Value: doc})
	}

	if documents > 0 && msg.Role == llm.RoleUser && strings.TrimSpace(msg.Text()) == "" {
		return nil, errors.New("missing text alongside Bedrock document")
	}

	if len(blocks) == 0 {
		return nil, errors.New("empty Bedrock message")
	}

	return blocks, nil
}

func toolResult(msg llm.Message) (types.ToolResultBlock, error) {
	result := types.ToolResultBlock{ToolUseId: &msg.ToolCallID}
	if msg.IsError {
		result.Status = types.ToolResultStatusError
	}

	blocks, err := userBlocks(msg)
	if err != nil {
		return result, fmt.Errorf("cannot convert tool content: %w", err)
	}

	for _, b := range blocks {
		switch v := b.(type) {
		case *types.ContentBlockMemberText:
			result.Content = append(result.Content, &types.ToolResultContentBlockMemberText{Value: v.Value})
		case *types.ContentBlockMemberImage:
			result.Content = append(result.Content, &types.ToolResultContentBlockMemberImage{Value: v.Value})
		case *types.ContentBlockMemberDocument:
			result.Content = append(result.Content, &types.ToolResultContentBlockMemberDocument{Value: v.Value})
		}
	}

	return result, nil
}

// Validate every call before the agent can start any of them. In
// particular, an unknown sibling must not leave a partly executed batch.
func validateToolTurn(tools []llm.Tool, calls []llm.ToolCall, finish llm.FinishReason) error {
	if finish == "" || (len(calls) > 0) != (finish == llm.FinishReasonToolCalls) {
		return errors.New("inconsistent Bedrock tool calls and message stop")
	}

	if len(calls) == 0 {
		return nil
	}

	schemas := make(map[string]json.RawMessage, len(tools))
	for _, tool := range tools {
		schemas[tool.Name] = tool.Parameters
	}

	seen := make(map[string]bool, len(calls))
	for i, call := range calls {
		if strings.TrimSpace(call.ID) == "" || seen[call.ID] {
			return fmt.Errorf("missing or duplicate ID for Bedrock tool call %d", i)
		}

		seen[call.ID] = true

		schema, ok := schemas[call.Function.Name]
		if !ok {
			return fmt.Errorf("unavailable tool in Bedrock call %d", i)
		}

		if err := validateToolInput(schema, call.Function.Arguments); err != nil {
			return fmt.Errorf("invalid Bedrock tool call %d: %w", i, err)
		}
	}

	return nil
}

func validateToolInput(parameters json.RawMessage, arguments string) error {
	var input map[string]any
	if err := json.Unmarshal([]byte(arguments), &input); err != nil || input == nil {
		return errors.New("expected a JSON object")
	}

	if parameters == nil {
		return nil
	}

	var schema jsonschema.Schema
	if err := json.Unmarshal(parameters, &schema); err != nil {
		return errors.New("invalid parameter schema")
	}

	resolved, err := schema.Resolve(nil)
	if err != nil {
		return errors.New("cannot resolve the parameter schema")
	}

	if err := resolved.Validate(input); err != nil {
		// Validation errors can quote sensitive arguments.
		return errors.New("arguments do not match the parameter schema")
	}

	return nil
}

func assistantBlocks(msg llm.Message) ([]types.ContentBlock, error) {
	calls := make(map[string]types.ContentBlock, len(msg.ToolCalls))
	for _, tc := range msg.ToolCalls {
		var args map[string]any
		if err := json.Unmarshal([]byte(tc.Function.Arguments), &args); err != nil || args == nil {
			return nil, fmt.Errorf("invalid arguments for tool %q", tc.Function.Name)
		}

		if tc.ID == "" || tc.Function.Name == "" || calls[tc.ID] != nil {
			return nil, errors.New("incomplete or duplicate tool call")
		}

		calls[tc.ID] = &types.ContentBlockMemberToolUse{
			Value: types.ToolUseBlock{
				ToolUseId: &tc.ID,
				Name:      &tc.Function.Name,
				Input:     document.NewLazyDocument(args),
			},
		}
	}

	var blocks []types.ContentBlock

	for _, p := range msg.Parts {
		switch part := p.(type) {
		case llm.TextPart:
			if part.Text != "" {
				blocks = append(blocks, &types.ContentBlockMemberText{Value: part.Text})
			}
		case llm.ThinkingPart:
			if part.Provider != ProviderName {
				continue
			}

			var reasoning types.ReasoningContentBlock

			if part.Redacted {
				data, err := base64.StdEncoding.DecodeString(part.Signature)
				if err != nil {
					return nil, fmt.Errorf("cannot decode redacted Bedrock thinking: %w", err)
				}

				reasoning = &types.ReasoningContentBlockMemberRedactedContent{Value: data}
			} else {
				text := types.ReasoningTextBlock{Text: &part.Text}
				if part.Signature != "" {
					text.Signature = &part.Signature
				}

				reasoning = &types.ReasoningContentBlockMemberReasoningText{Value: text}
			}

			blocks = append(blocks, &types.ContentBlockMemberReasoningContent{Value: reasoning})
		case llm.ToolCallPart:
			if call := calls[part.ID]; call != nil {
				blocks = append(blocks, call)

				delete(calls, part.ID)
			}
		case llm.OpaquePart:
			if part.Provider == ProviderName {
				return nil, errors.New("unsupported Bedrock assistant block")
			}
		default:
			return nil, fmt.Errorf("unsupported Bedrock assistant part %T", p)
		}
	}

	// Messages saved before ToolCallPart put all tool calls last.
	for _, tc := range msg.ToolCalls {
		if call := calls[tc.ID]; call != nil {
			blocks = append(blocks, call)
		}
	}

	return blocks, nil
}
