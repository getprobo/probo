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

package asset

import (
	"context"
	"net/http"

	"go.probo.inc/probo/pkg/cloud"
	"go.probo.inc/probo/pkg/coredata"
)

const (
	// maxAssetListPages is the same cap as
	// accessreview/drivers.maxPaginationPages. That constant is unexported.
	maxAssetListPages = 500
)

type (
	// AssetTag is one AWS tag copied onto an observation. Key and value stay
	// separate until the sync writes a Probo tag name.
	AssetTag struct {
		Key   string
		Value string
	}

	AssetObservation struct {
		ExternalID    string
		Name          string
		Region        *string
		Configuration any
		SchemaVersion int
		Tags          []AssetTag
	}

	assetKind struct {
		key      string
		provider coredata.ConnectorProvider
		list     func(context.Context, cloud.Session) ([]AssetObservation, error)
		// listHTTP is for a provider with no cloud.Session. The client and
		// API base stay arguments so another HTTP provider can register too.
		listHTTP func(context.Context, *http.Client, string) ([]AssetObservation, error)
	}
)
