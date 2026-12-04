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

package coredata

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.probo.inc/probo/pkg/gid"
)

func TestAssetOrderFieldName_ColumnUsesDisplayName(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "display_name", AssetOrderFieldName.Column())
	assert.Equal(t, "CREATED_AT", AssetOrderFieldCreatedAt.Column())
	assert.Equal(t, "AMOUNT", AssetOrderFieldAmount.Column())
	assert.Equal(
		t,
		"COALESCE(last_seen_at, '0001-01-01T00:00:00Z'::timestamptz)",
		AssetOrderFieldLastSeenAt.Column(),
	)
}

func TestAsset_CursorKeyUsesDisplayName(t *testing.T) {
	t.Parallel()

	label := "Web server"
	asset := Asset{
		ID:          gid.New(gid.NilTenant, AssetEntityType),
		Name:        "web",
		DisplayName: &label,
	}

	key := asset.CursorKey(AssetOrderFieldName)
	assert.Equal(t, []any{"Web server"}, key.Values)

	asset.DisplayName = nil
	key = asset.CursorKey(AssetOrderFieldName)
	assert.Equal(t, []any{nil}, key.Values)
}
