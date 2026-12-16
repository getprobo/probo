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
	"fmt"
	"strings"

	"go.probo.inc/probo/pkg/baseurl"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

// CheckinURL is the MDM check-in URL for one organization. Apple devices keep
// using this URL for the life of the enrollment, so it must not change.
func CheckinURL(base *baseurl.BaseURL, organizationID gid.GID) (string, error) {
	if base == nil {
		return "", fmt.Errorf("base URL is required")
	}

	return base.AppendPath("/mdm/" + organizationID.String()).String()
}

// OrganizationFromCheckinPath reads the organization id from an enrollment
// URL. The path is /mdm/{organizationId} and nothing else.
func OrganizationFromCheckinPath(path string) (gid.GID, error) {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) != 2 || parts[0] != "mdm" {
		return gid.Nil, fmt.Errorf("invalid MDM check-in path")
	}

	organizationID, err := gid.ParseGID(parts[1])
	if err != nil {
		return gid.Nil, fmt.Errorf("invalid MDM check-in path: %w", err)
	}

	if organizationID.EntityType() != coredata.OrganizationEntityType {
		return gid.Nil, fmt.Errorf("invalid MDM check-in path")
	}

	return organizationID, nil
}
