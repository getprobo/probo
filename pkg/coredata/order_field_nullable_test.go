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

package coredata_test

import (
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/internal/test"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/page"
)

type nullableOrderFields struct {
	table  string
	fields []page.NullableOrderField
}

func orderFieldsOf[T page.NullableOrderField](table string, fields []T) nullableOrderFields {
	declared := nullableOrderFields{table: table}
	for _, field := range fields {
		declared.fields = append(declared.fields, field)
	}

	return declared
}

// declaredNullableOrderFields lists every order field type that implements
// Nullable, with the table its Column belongs to.
func declaredNullableOrderFields() []nullableOrderFields {
	return []nullableOrderFields{
		orderFieldsOf("audit_log_entries", coredata.AuditLogEntryOrderFields()),
		orderFieldsOf("connector_health_events", coredata.ConnectorHealthEventOrderFields()),
		orderFieldsOf("document_comment_threads", coredata.DocumentCommentThreadOrderFields()),
		orderFieldsOf("document_comments", coredata.DocumentCommentOrderFields()),
		orderFieldsOf("document_suggestions", coredata.DocumentSuggestionOrderFields()),
		orderFieldsOf("iam_scim_events", coredata.SCIMEventOrderFields()),
	}
}

// A field that wrongly reports a NOT NULL column makes paging skip its NULL
// rows, so the migrated schema has to agree.
func TestOrderField_NullableMatchesSchema(t *testing.T) {
	t.Parallel()

	client := test.PGClient(t)

	for _, declared := range declaredNullableOrderFields() {
		for _, field := range declared.fields {
			if field.Nullable() {
				continue
			}

			t.Run(fmt.Sprintf("%s %s", declared.table, field), func(t *testing.T) {
				t.Parallel()

				var notNull bool

				err := client.WithConn(
					context.Background(),
					func(ctx context.Context, conn pg.Querier) error {
						return conn.QueryRow(
							ctx,
							`
SELECT attnotnull
FROM pg_attribute
WHERE attrelid = $1::text::regclass
    AND attname = $2
    AND NOT attisdropped
`,
							declared.table,
							strings.ToLower(field.Column()),
						).Scan(&notNull)
					},
				)
				require.NoError(t, err)
				assert.True(t, notNull, "column is nullable, but the order field reports it is not")
			})
		}
	}
}

func TestOrderField_NullableIsListed(t *testing.T) {
	t.Parallel()

	var listed []string

	for _, declared := range declaredNullableOrderFields() {
		require.NotEmpty(t, declared.fields, declared.table)

		name := fmt.Sprintf("%T", declared.fields[0])
		listed = append(listed, strings.TrimPrefix(name, "coredata."))
	}

	assert.ElementsMatch(
		t,
		nullableReceivers(t),
		listed,
		"add the order field and its table to declaredNullableOrderFields",
	)
}

func nullableReceivers(t *testing.T) []string {
	t.Helper()

	entries, err := os.ReadDir(".")
	require.NoError(t, err)

	var receivers []string

	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}

		file, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.SkipObjectResolution)
		require.NoError(t, err)

		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || fn.Name.Name != "Nullable" {
				continue
			}

			receiver, ok := fn.Recv.List[0].Type.(*ast.Ident)
			if ok && strings.HasSuffix(receiver.Name, "OrderField") {
				receivers = append(receivers, receiver.Name)
			}
		}
	}

	return receivers
}
