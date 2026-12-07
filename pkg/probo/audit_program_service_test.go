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

package probo

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

func TestPlannedAuditName(t *testing.T) {
	t.Parallel()

	t.Run("short program name", func(t *testing.T) {
		t.Parallel()

		assert.Equal(
			t,
			"ISO 27001 certification - Surveillance 1 2027",
			plannedAuditName("ISO 27001 certification", new("Surveillance 1"), 2027),
		)
	})

	t.Run("without role", func(t *testing.T) {
		t.Parallel()

		assert.Equal(
			t,
			"ISO 27001 certification 2027",
			plannedAuditName("ISO 27001 certification", nil, 2027),
		)
	})

	t.Run("long program name is shortened to the limit", func(t *testing.T) {
		t.Parallel()

		name := plannedAuditName(strings.Repeat("é", TitleMaxLength), new("Surveillance 1"), 2027)

		assert.LessOrEqual(t, len(name), TitleMaxLength)
		assert.True(t, utf8.ValidString(name))
		assert.True(t, strings.HasSuffix(name, " - Surveillance 1 2027"))
	})

	t.Run("long role keeps the year and the limit", func(t *testing.T) {
		t.Parallel()

		name := plannedAuditName(
			strings.Repeat("p", TitleMaxLength),
			new(strings.Repeat("é", TitleMaxLength)),
			2027,
		)

		assert.LessOrEqual(t, len(name), TitleMaxLength)
		assert.True(t, utf8.ValidString(name))
		assert.True(t, strings.HasPrefix(name, "ppp"))
		assert.True(t, strings.HasSuffix(name, "é 2027"))
	})
}

func TestCreateAuditProgramRequest_Validate_Window(t *testing.T) {
	t.Parallel()

	from := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	request := func(until time.Time) *CreateAuditProgramRequest {
		return &CreateAuditProgramRequest{
			OrganizationID: gid.New(gid.NewTenantID(), coredata.OrganizationEntityType),
			FrameworkID:    gid.New(gid.NewTenantID(), coredata.FrameworkEntityType),
			Name:           "ISO 27001",
			ValidFrom:      &from,
			ValidUntil:     &until,
		}
	}

	t.Run("at the limit", func(t *testing.T) {
		t.Parallel()

		require.NoError(t, request(from.AddDate(auditProgramMaxSlots, 0, 0)).Validate())
	})

	t.Run("beyond the limit", func(t *testing.T) {
		t.Parallel()

		err := request(from.AddDate(auditProgramMaxSlots, 0, 1)).Validate()
		require.Error(t, err)
		assert.Contains(t, err.Error(), "valid_until")
	})
}
