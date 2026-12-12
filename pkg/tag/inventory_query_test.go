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

package tag_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/tag"
)

func TestParseInventoryAssetQuery(t *testing.T) {
	t.Parallel()

	t.Run(
		"blank query",
		func(t *testing.T) {
			t.Parallel()

			parsed := tag.ParseInventoryAssetQuery("   ")

			assert.Nil(t, parsed.Text)
			assert.Empty(t, parsed.TagNames)
			assert.False(t, parsed.Exclude)
		},
	)

	t.Run(
		"plain name stays a name match",
		func(t *testing.T) {
			t.Parallel()

			parsed := tag.ParseInventoryAssetQuery("  Office laptop  ")

			require.NotNil(t, parsed.Text)
			assert.Equal(t, "Office laptop", *parsed.Text)
			assert.Empty(t, parsed.TagNames)
			assert.False(t, parsed.Exclude)
		},
	)

	t.Run(
		"other qualifiers stay a name match",
		func(t *testing.T) {
			t.Parallel()

			for _, raw := range []string{"type:document", "status:open", "mytag:prod"} {
				parsed := tag.ParseInventoryAssetQuery(raw)

				require.NotNil(t, parsed.Text)
				assert.Equal(t, raw, *parsed.Text)
				assert.Empty(t, parsed.TagNames)
				assert.False(t, parsed.Exclude)
			}
		},
	)

	t.Run(
		"tag clause is exact and repeated tags collapse",
		func(t *testing.T) {
			t.Parallel()

			parsed := tag.ParseInventoryAssetQuery("tag:Production tag:Production tag:Staging")

			assert.Nil(t, parsed.Text)
			assert.Equal(t, []string{"Production", "Staging"}, parsed.TagNames)
			assert.False(t, parsed.Exclude)
		},
	)

	t.Run(
		"quoted tag keeps the name and the remaining words",
		func(t *testing.T) {
			t.Parallel()

			parsed := tag.ParseInventoryAssetQuery(`Office tag:"eu west" tag:"aws/Environment:prod"`)

			require.NotNil(t, parsed.Text)
			assert.Equal(t, "Office", *parsed.Text)
			assert.Equal(t, []string{"eu west", "aws/Environment:prod"}, parsed.TagNames)
			assert.False(t, parsed.Exclude)
		},
	)

	t.Run(
		"unquoted tag name keeps colons",
		func(t *testing.T) {
			t.Parallel()

			parsed := tag.ParseInventoryAssetQuery("tag:aws/region:us-east-1")

			assert.Equal(t, []string{"aws/region:us-east-1"}, parsed.TagNames)
			assert.Nil(t, parsed.Text)
			assert.False(t, parsed.Exclude)

			both := tag.ParseInventoryAssetQuery(
				"Office tag:aws/region:us-east-1 tag:aws/account:222222222222 type:asset",
			)

			require.NotNil(t, both.Text)
			assert.Equal(t, "Office", *both.Text)
			assert.Equal(
				t,
				[]string{"aws/region:us-east-1", "aws/account:222222222222"},
				both.TagNames,
			)
			assert.False(t, both.Exclude)

			spaced := tag.ParseInventoryAssetQuery("tag:prod: type:asset")

			assert.True(t, spaced.Exclude)
			assert.Empty(t, spaced.TagNames)
			assert.Nil(t, spaced.Text)
		},
	)

	t.Run(
		"type asset keeps the rows",
		func(t *testing.T) {
			t.Parallel()

			parsed := tag.ParseInventoryAssetQuery("tag:Production type:asset type:document")

			assert.Equal(t, []string{"Production"}, parsed.TagNames)
			assert.False(t, parsed.Exclude)
		},
	)

	t.Run(
		"type other than asset matches nothing",
		func(t *testing.T) {
			t.Parallel()

			parsed := tag.ParseInventoryAssetQuery("tag:Production type:document type:risk")

			assert.Empty(t, parsed.TagNames)
			assert.Nil(t, parsed.Text)
			assert.True(t, parsed.Exclude)
		},
	)

	t.Run(
		"illegal quote before a tag clause matches nothing",
		func(t *testing.T) {
			t.Parallel()

			for _, raw := range []string{
				`"open tag:Production`,
				`"a\q" tag:Production`,
				`Office "tag:Production`,
			} {
				parsed := tag.ParseInventoryAssetQuery(raw)

				assert.True(t, parsed.Exclude, raw)
				assert.Empty(t, parsed.TagNames, raw)
				assert.Nil(t, parsed.Text, raw)
			}
		},
	)

	t.Run(
		"unterminated quote without a tag clause stays a name match",
		func(t *testing.T) {
			t.Parallel()

			parsed := tag.ParseInventoryAssetQuery(`"open`)

			require.NotNil(t, parsed.Text)
			assert.Equal(t, `"open`, *parsed.Text)
			assert.Empty(t, parsed.TagNames)
			assert.False(t, parsed.Exclude)
		},
	)

	t.Run(
		"rejected tag query matches nothing",
		func(t *testing.T) {
			t.Parallel()

			for _, raw := range []string{
				"tag:",
				"tag:aws/region:",
				`tag:"open`,
				"tag:Production status:open",
				"tag:env=Production",
				"tag:aws/region:us-east-1=extra",
			} {
				parsed := tag.ParseInventoryAssetQuery(raw)

				assert.True(t, parsed.Exclude, raw)
				assert.Empty(t, parsed.TagNames, raw)
				assert.Nil(t, parsed.Text, raw)
			}
		},
	)
}
