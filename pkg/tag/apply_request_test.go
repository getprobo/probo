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
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/tag"
	"go.probo.inc/probo/pkg/validator"
)

func TestApplyRequest_Validate_RequiresAChange(t *testing.T) {
	t.Parallel()

	tenantID := gid.NewTenantID()
	req := tag.ApplyRequest{
		ResourceID:     gid.New(tenantID, coredata.AssetEntityType),
		OrganizationID: gid.New(tenantID, coredata.OrganizationEntityType),
	}

	err := req.Validate()
	require.Error(t, err)

	validationErrors, ok := errors.AsType[validator.ValidationErrors](err)
	require.True(t, ok)

	empty := validationErrors.ByField("attach_tag_ids")
	require.Len(t, empty, 1)
	assert.Equal(t, validator.ErrorCodeRequired, empty[0].Code)
}

func TestApplyRequest_Validate_AcceptsACreateName(t *testing.T) {
	t.Parallel()

	tenantID := gid.NewTenantID()
	req := tag.ApplyRequest{
		ResourceID:     gid.New(tenantID, coredata.AssetEntityType),
		OrganizationID: gid.New(tenantID, coredata.OrganizationEntityType),
		CreateNames:    []string{"legal"},
	}

	assert.NoError(t, req.Validate())
}
