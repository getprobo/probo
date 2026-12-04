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

package llm

import (
	"encoding/json"
	"fmt"
	"strings"
)

type (
	Message struct {
		Role       Role
		Parts      []Part
		ToolCalls  []ToolCall
		ToolCallID string // set when Role is RoleTool
		// IsError marks a tool result as a failure. The Anthropic provider
		// sends it as is_error; the others do not send it yet.
		IsError bool
	}

	ToolCall struct {
		ID       string
		Function FunctionCall
	}

	FunctionCall struct {
		Name      string
		Arguments string
	}

	Tool struct {
		Name        string
		Description string
		Parameters  json.RawMessage // JSON Schema
		// Annotations describe the tool to the agent, such as for approval.
		// Providers do not send them to the model.
		Annotations ToolAnnotations
		// DeferLoading keeps the tool out of the model's context until
		// the model finds it with the provider's tool search. Every
		// request still declares it. A provider without tool search
		// sends it as any other tool.
		DeferLoading bool
	}

	// ToolAnnotations are the MCP tool annotations. A hint left unset
	// takes the MCP default: not read-only, destructive, not idempotent
	// and open world.
	ToolAnnotations struct {
		Title       string
		ReadOnly    bool
		Destructive *bool
		Idempotent  bool
		OpenWorld   *bool
	}
)

// IsDestructive reports whether the tool may delete or overwrite data. As
// in MCP, a read-only tool is never destructive, and a tool that does not
// say is.
func (a ToolAnnotations) IsDestructive() bool {
	return !a.ReadOnly && (a.Destructive == nil || *a.Destructive)
}

type partEnvelope struct {
	Type string `json:"type"`
	// TextPart and ThinkingPart share the Text field.
	Text string `json:"text,omitempty"`
	// ImagePart fields
	URL string `json:"url,omitempty"`
	// FilePart fields
	Data     string `json:"data,omitempty"`
	MimeType string `json:"mime_type,omitempty"`
	Filename string `json:"filename,omitempty"`
	// ThinkingPart fields
	Signature string `json:"signature,omitempty"`
	Provider  string `json:"provider,omitempty"`
	Redacted  bool   `json:"redacted,omitempty"`
	// OpaquePart fields, with Provider
	Raw json.RawMessage `json:"raw,omitempty"`
}

type messageJSON struct {
	Role       Role           `json:"role"`
	Parts      []partEnvelope `json:"parts,omitempty"`
	ToolCalls  []toolCallJSON `json:"tool_calls,omitempty"`
	ToolCallID string         `json:"tool_call_id,omitempty"`
	IsError    bool           `json:"is_error,omitempty"`
}

// toolCallJSON stores a ToolCallPart as the Position of its call rather
// than as a part, so that a reader without ToolCallPart still loads the
// message.
type toolCallJSON struct {
	ID       string           `json:"id"`
	Function functionCallJSON `json:"function"`
	// Position is the call's index among the message's parts, when known.
	Position *int `json:"position,omitempty"`
}

type functionCallJSON struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

func (m Message) MarshalJSON() ([]byte, error) {
	mj := messageJSON{
		Role:       m.Role,
		ToolCallID: m.ToolCallID,
		IsError:    m.IsError,
	}

	calls := make(map[string]bool, len(m.ToolCalls))
	for _, tc := range m.ToolCalls {
		calls[tc.ID] = true
	}

	// positions counts the parts that are kept, so a dropped marker does
	// not shift the ones after it.
	positions := make(map[string]int)

	for _, p := range m.Parts {
		switch v := p.(type) {
		case TextPart:
			mj.Parts = append(mj.Parts, partEnvelope{Type: "text", Text: v.Text})
		case ImagePart:
			mj.Parts = append(mj.Parts, partEnvelope{Type: "image", URL: v.URL})
		case FilePart:
			mj.Parts = append(mj.Parts, partEnvelope{
				Type: "file", Data: v.Data, MimeType: v.MimeType, Filename: v.Filename,
			})
		case ThinkingPart:
			mj.Parts = append(
				mj.Parts,
				partEnvelope{
					Type:      "thinking",
					Text:      v.Text,
					Signature: v.Signature,
					Provider:  v.Provider,
					Redacted:  v.Redacted,
				},
			)
		case OpaquePart:
			mj.Parts = append(mj.Parts, partEnvelope{Type: "opaque", Provider: v.Provider, Raw: v.Raw})
		case ToolCallPart:
			// A marker without its call, or a repeated one, is dropped.
			if _, seen := positions[v.ID]; calls[v.ID] && !seen {
				positions[v.ID] = len(mj.Parts) + len(positions)
			}
		default:
			return nil, fmt.Errorf("cannot marshal unknown Part type %T", p)
		}
	}

	for _, tc := range m.ToolCalls {
		call := toolCallJSON{
			ID: tc.ID,
			Function: functionCallJSON{
				Name:      tc.Function.Name,
				Arguments: tc.Function.Arguments,
			},
		}

		if position, ok := positions[tc.ID]; ok {
			call.Position = &position
		}

		mj.ToolCalls = append(mj.ToolCalls, call)
	}

	return json.Marshal(mj)
}

func (m *Message) UnmarshalJSON(data []byte) error {
	var mj messageJSON
	if err := json.Unmarshal(data, &mj); err != nil {
		return err
	}

	m.Role = mj.Role
	m.ToolCallID = mj.ToolCallID
	m.IsError = mj.IsError
	m.ToolCalls = nil
	m.Parts = nil

	markers := make(map[int]Part)

	for _, tc := range mj.ToolCalls {
		m.ToolCalls = append(
			m.ToolCalls,
			ToolCall{
				ID: tc.ID,
				Function: FunctionCall{
					Name:      tc.Function.Name,
					Arguments: tc.Function.Arguments,
				},
			},
		)

		if tc.Position != nil {
			markers[*tc.Position] = ToolCallPart{ID: tc.ID}
		}
	}

	// Rebuild the parts, putting each marker back at its position. A
	// marker whose position is out of range is dropped, and its call
	// comes after all parts.
	envelopes := mj.Parts
	for len(envelopes) > 0 || markers[len(m.Parts)] != nil {
		if marker := markers[len(m.Parts)]; marker != nil {
			m.Parts = append(m.Parts, marker)

			continue
		}

		part, err := envelopes[0].part()
		if err != nil {
			return fmt.Errorf("cannot unmarshal part: %w", err)
		}

		m.Parts = append(m.Parts, part)
		envelopes = envelopes[1:]
	}

	return nil
}

func (env partEnvelope) part() (Part, error) {
	switch env.Type {
	case "text":
		return TextPart{Text: env.Text}, nil
	case "image":
		return ImagePart{URL: env.URL}, nil
	case "file":
		return FilePart{Data: env.Data, MimeType: env.MimeType, Filename: env.Filename}, nil
	case "thinking":
		return ThinkingPart{Text: env.Text, Signature: env.Signature, Provider: env.Provider, Redacted: env.Redacted}, nil
	case "opaque":
		return OpaquePart{Provider: env.Provider, Raw: env.Raw}, nil
	default:
		return nil, fmt.Errorf("cannot unmarshal unknown Part type %q", env.Type)
	}
}

func (m Message) Text() string {
	var s strings.Builder

	for _, p := range m.Parts {
		if tp, ok := p.(TextPart); ok {
			s.WriteString(tp.Text)
		}
	}

	return s.String()
}
