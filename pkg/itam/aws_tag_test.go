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

package itam

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestImportedTagNames_FormatsAWSTags(t *testing.T) {
	t.Parallel()

	region := "us-east-1"
	names, skipped := importedTagNames(
		AssetObservation{
			Region: &region,
			Tags: []AssetTag{
				{Key: "Environment", Value: "prod"},
				{Key: "Environment", Value: "prod"},
				{Key: "", Value: "skip"},
				{Key: "Team", Value: "web"},
			},
		},
		"222222222222",
		awsImportedTagPrefix,
	)

	assert.Equal(
		t,
		[]string{
			"aws/Environment:prod",
			"aws/Team:web",
			"aws/region:us-east-1",
			"aws/account:222222222222",
		},
		names,
	)
	assert.Equal(t, 0, skipped)
}

func TestImportedTagNames_SkipsNamesTheCatalogRejects(t *testing.T) {
	t.Parallel()

	names, skipped := importedTagNames(
		AssetObservation{
			Tags: []AssetTag{
				{Key: strings.Repeat("k", 120), Value: "v"},
				{Key: "ok", Value: "yes"},
			},
		},
		"",
		awsImportedTagPrefix,
	)

	assert.Equal(t, []string{"aws/ok:yes"}, names)
	assert.Equal(t, 1, skipped)
}

func TestImportedTagNames_OmitsRegionWhenUnset(t *testing.T) {
	t.Parallel()

	names, skipped := importedTagNames(AssetObservation{}, "111111111111", awsImportedTagPrefix)

	assert.Equal(t, []string{"aws/account:111111111111"}, names)
	assert.Equal(t, 0, skipped)
}

func TestImportedTagNames_UsesTheGCPPrefix(t *testing.T) {
	t.Parallel()

	region := "europe-west1"
	names, skipped := importedTagNames(
		AssetObservation{
			Region: &region,
			Tags:   []AssetTag{{Key: "env", Value: "prod"}},
		},
		"123456789012",
		gcpImportedTagPrefix,
	)

	assert.Equal(
		t,
		[]string{
			"gcp/env:prod",
			"gcp/region:europe-west1",
			"gcp/account:123456789012",
		},
		names,
	)
	assert.Equal(t, 0, skipped)
}
