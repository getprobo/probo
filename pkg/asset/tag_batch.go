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
	"maps"
)

// splitMissingTagBatch loads tags for keys. A deleted resource makes the tag
// API fail the whole batch, and the error does not name which key. Split
// until that key is alone, then leave it untagged. Any other error is returned.
func splitMissingTagBatch(
	ctx context.Context,
	keys []string,
	fetch func(context.Context, []string) (map[string][]AssetTag, error),
	missing func(error) bool,
) (map[string][]AssetTag, error) {
	if len(keys) == 0 {
		return map[string][]AssetTag{}, nil
	}

	tags, err := fetch(ctx, keys)
	if err == nil {
		if tags == nil {
			return map[string][]AssetTag{}, nil
		}

		return tags, nil
	}

	if missing(err) && len(keys) > 1 {
		mid := len(keys) / 2

		left, err := splitMissingTagBatch(ctx, keys[:mid], fetch, missing)
		if err != nil {
			return nil, err
		}

		right, err := splitMissingTagBatch(ctx, keys[mid:], fetch, missing)
		if err != nil {
			return nil, err
		}

		maps.Copy(left, right)

		return left, nil
	}

	if missing(err) {
		return map[string][]AssetTag{}, nil
	}

	return nil, err
}
