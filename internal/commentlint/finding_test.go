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

package commentlint_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"go.probo.inc/probo/internal/commentlint"
)

func TestComment_Finding(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		comment commentlint.Comment
		want    string
	}{
		{
			name:    "documentation",
			comment: commentlint.Comment{Text: "// Retries share one deadline across attempts.", Next: "for attempt := range n {"},
			want:    "",
		},
		{
			name:    "decision record",
			comment: commentlint.Comment{Text: "// FTR: Create user before the profile, the FK needs it.", Tag: commentlint.TagFTR, Next: "createUser(ctx)"},
			want:    "",
		},
		{
			name:    "lower-case tag",
			comment: commentlint.Comment{Text: "// ftr: reason"},
			want:    commentlint.FindingInvalidTag,
		},
		{
			name:    "tag without space",
			comment: commentlint.Comment{Text: "// FIX:reason", Tag: commentlint.TagFIX},
			want:    commentlint.FindingInvalidTag,
		},
		{
			name:    "tag without text",
			comment: commentlint.Comment{Text: "// FTR:", Tag: commentlint.TagFTR},
			want:    commentlint.FindingInvalidTag,
		},
		{
			name:    "tag without colon",
			comment: commentlint.Comment{Text: "// FTR the reason"},
			want:    commentlint.FindingInvalidTag,
		},
		{
			name:    "untagged todo",
			comment: commentlint.Comment{Text: "// TODO(alice): remove once v2 ships"},
			want:    commentlint.FindingExcuse,
		},
		{
			name:    "tagged shortcut",
			comment: commentlint.Comment{Text: "// FIX: remove once v2 ships", Tag: commentlint.TagFIX},
			want:    "",
		},
		{
			name:    "tautology",
			comment: commentlint.Comment{Text: "// Create the user", Next: "user, err := createUser(ctx, input)\nif err != nil {"},
			want:    commentlint.FindingTautology,
		},
		{
			name:    "multi-line comment is never a tautology",
			comment: commentlint.Comment{Text: "// Create user\n// first.", Next: "createUser(ctx)"},
			want:    "",
		},
		{
			name:    "exempt",
			comment: commentlint.Comment{Text: "// TODO: generated", Exempt: commentlint.ExemptCodegen},
			want:    "",
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				assert.Equal(t, tt.want, tt.comment.Finding())
			},
		)
	}
}

func TestTautology(t *testing.T) {
	t.Parallel()

	tests := []struct {
		comment string
		code    string
		want    bool
	}{
		{comment: "Create user", code: "createUser(ctx)", want: true},
		{comment: "30 seconds", code: "timeout := 30 * time.Second", want: true},
		{comment: "Close the HTTP server", code: "httpServer.Close()", want: true},
		{comment: "Validate input", code: "if err := req.Validate(); err != nil {", want: false},
		{comment: "Create user", code: "", want: false},
		{comment: "----", code: "x := 1", want: false},
		{
			comment: "Create user, organization, owner role and member profile",
			code:    "createUserOrganizationOwnerRoleMemberProfile(ctx)",
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.comment,
			func(t *testing.T) {
				t.Parallel()

				assert.Equal(t, tt.want, commentlint.Tautology(tt.comment, tt.code))
			},
		)
	}
}

func TestCodeWords(t *testing.T) {
	t.Parallel()

	assert.Equal(
		t,
		[]string{"http", "server", "close", "user", "id", "2", "fa", "max", "retries"},
		commentlint.CodeWords("HTTPServer.Close(userID, 2FA, max_retries)"),
	)
}
