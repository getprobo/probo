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

package mdm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	depclient "github.com/micromdm/nanodep/client"
	"github.com/micromdm/nanodep/godep"
	depstorage "github.com/micromdm/nanodep/storage"
)

const depPageLimit = 1000

type depTokenStore struct {
	name   string
	tokens *depclient.OAuth1Tokens
}

func (s depTokenStore) RetrieveAuthTokens(
	_ context.Context,
	name string,
) (*depclient.OAuth1Tokens, error) {
	if name != s.name || s.tokens == nil || !s.tokens.Valid() {
		return nil, depstorage.ErrNotFound
	}

	return s.tokens, nil
}

func (s depTokenStore) RetrieveConfig(
	_ context.Context,
	name string,
) (*depclient.Config, error) {
	if name != s.name {
		return nil, nil
	}

	return &depclient.Config{BaseURL: depclient.DefaultBaseURL}, nil
}

// IsCompanyMac reports whether an Apple Business Manager record is a Mac
// assigned to this server. iPhone, iPad, and other families are ignored.
func IsCompanyMac(device godep.Device) bool {
	if strings.TrimSpace(device.SerialNumber) == "" {
		return false
	}

	if strings.EqualFold(device.OpType, "deleted") {
		return false
	}

	family := strings.TrimSpace(device.DeviceFamily)
	if family == "" || strings.EqualFold(family, "Mac") {
		return true
	}

	return false
}

func fetchAssignedMacs(
	ctx context.Context,
	httpClient *http.Client,
	organizationName string,
	tokenJSON []byte,
) ([]godep.Device, error) {
	var tokens depclient.OAuth1Tokens
	if err := json.Unmarshal(tokenJSON, &tokens); err != nil {
		return nil, fmt.Errorf("cannot parse Apple Business Manager token: %w", err)
	}

	if !tokens.Valid() {
		return nil, fmt.Errorf("the Apple Business Manager token is incomplete")
	}

	store := depTokenStore{name: organizationName, tokens: &tokens}
	client := godep.NewClient(
		store,
		godep.WithClient(httpClient),
		godep.WithUserAgent("probo-mdm"),
	)

	// Start from an empty cursor on every sync. The cursor returned here only
	// pages one fetch. Keeping it would skip devices that failed to import.
	var (
		cursor string
		macs   []godep.Device
	)

	for {
		opts := []godep.DeviceRequestOption{godep.WithLimit(depPageLimit)}
		if cursor != "" {
			opts = append(opts, godep.WithCursor(cursor))
		}

		resp, err := client.FetchDevices(ctx, organizationName, opts...)
		if err != nil {
			return nil, fmt.Errorf("cannot fetch devices assigned in Apple Business Manager: %w", err)
		}

		for _, device := range resp.Devices {
			if IsCompanyMac(device) {
				macs = append(macs, device)
			}
		}

		if resp.MoreToFollow && (resp.Cursor == "" || resp.Cursor == cursor) {
			return nil, fmt.Errorf("the Apple Business Manager device list did not advance")
		}

		if !resp.MoreToFollow {
			break
		}

		cursor = resp.Cursor
	}

	return macs, nil
}
