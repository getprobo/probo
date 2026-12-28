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
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWithAuditLogReturning(t *testing.T) {
	t.Parallel()

	const columns = `to_jsonb(audit_old) - @audit_ignored::text[] AS audit_before, ` +
		`to_jsonb(audit_new) - @audit_ignored::text[] AS audit_after, ` +
		`COALESCE(audit_new.id, audit_old.id)::text AS audit_resource_id`

	tests := []struct {
		name string
		q    string
		want string
	}{
		{
			name: "statement without returning",
			q:    "DELETE FROM assets WHERE id = @id;\n",
			want: "DELETE FROM assets WHERE id = @id\nRETURNING WITH (OLD AS audit_old, NEW AS audit_new) " + columns,
		},
		{
			name: "statement with returning",
			q:    "DELETE FROM assets WHERE id = @id RETURNING id, name",
			want: "DELETE FROM assets WHERE id = @id RETURNING WITH (OLD AS audit_old, NEW AS audit_new) id, name, " + columns,
		},
		{
			name: "returning only inside a CTE",
			q:    "WITH x AS (DELETE FROM a RETURNING id) DELETE FROM b USING x",
			want: "WITH x AS (DELETE FROM a RETURNING id) DELETE FROM b USING x\nRETURNING WITH (OLD AS audit_old, NEW AS audit_new) " + columns,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				assert.Equal(t, tt.want, withAuditLogReturning(tt.q, "id"))
			},
		)
	}
}

func TestDiffAuditLogChange(t *testing.T) {
	t.Parallel()

	config := auditLogTable{ResourceType: "Thing", Recorded: []string{"name", "note"}}
	row := func(s string) map[string]json.RawMessage {
		var m map[string]json.RawMessage

		require.NoError(t, json.Unmarshal([]byte(s), &m))

		return m
	}

	t.Run(
		"update keeps only changed recorded columns",
		func(t *testing.T) {
			t.Parallel()

			change, err := diffAuditLogChange(
				config,
				row(`{"name": "a", "note": "same", "other": 1}`),
				row(`{"name": "b", "note": "same", "other": 2}`),
			)
			require.NoError(t, err)
			require.NotNil(t, change)
			assert.Equal(t, AuditLogChangeTypeUpdated, change.ChangeType)
			assert.JSONEq(t, `{"name": "a"}`, string(change.Before))
			assert.JSONEq(t, `{"name": "b"}`, string(change.After))
		},
	)

	t.Run(
		"update of unrecorded columns records nothing",
		func(t *testing.T) {
			t.Parallel()

			change, err := diffAuditLogChange(
				config,
				row(`{"name": "a", "note": null, "other": 1}`),
				row(`{"name": "a", "note": null, "other": 2}`),
			)
			require.NoError(t, err)
			assert.Nil(t, change)
		},
	)

	t.Run(
		"create has no before and omits null columns",
		func(t *testing.T) {
			t.Parallel()

			change, err := diffAuditLogChange(config, nil, row(`{"name": "a", "note": null}`))
			require.NoError(t, err)
			require.NotNil(t, change)
			assert.Equal(t, AuditLogChangeTypeCreated, change.ChangeType)
			assert.Nil(t, change.Before)
			assert.JSONEq(t, `{"name": "a"}`, string(change.After))
		},
	)

	t.Run(
		"delete has no after",
		func(t *testing.T) {
			t.Parallel()

			change, err := diffAuditLogChange(config, row(`{"name": "a", "note": "n"}`), nil)
			require.NoError(t, err)
			require.NotNil(t, change)
			assert.Equal(t, AuditLogChangeTypeDeleted, change.ChangeType)
			assert.JSONEq(t, `{"name": "a", "note": "n"}`, string(change.Before))
			assert.Nil(t, change.After)
		},
	)
}

// TestAuditLogTables_WritesAreRecorded reads the package source: a scoped
// function that writes to a registered table must go through a Recorded helper.
func TestAuditLogTables_WritesAreRecorded(t *testing.T) {
	t.Parallel()

	write := regexp.MustCompile(`(?:INSERT\s+INTO|UPDATE|DELETE\s+FROM|MERGE\s+INTO)\s+([a-z_0-9]+)`)
	files := token.NewFileSet()

	paths, err := filepath.Glob("*.go")
	require.NoError(t, err)
	require.NotEmpty(t, paths)

	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") || path == "audit_log_recorder.go" {
			continue
		}

		file, err := parser.ParseFile(files, path, nil, 0)
		require.NoError(t, err)

		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || !hasScoperParam(fn) {
				continue
			}

			// The organization wipe also deletes the audit log.
			if fn.Name.Name == "DeleteByOrganizationID" {
				continue
			}

			written := map[string]struct{}{}
			recorded := map[string]struct{}{}

			ast.Inspect(
				fn,
				func(node ast.Node) bool {
					switch n := node.(type) {
					case *ast.BasicLit:
						if n.Kind != token.STRING {
							return true
						}

						value, err := strconv.Unquote(n.Value)
						require.NoError(t, err)

						for _, match := range write.FindAllStringSubmatchIndex(value, -1) {
							prefix, table := value[:match[0]], value[match[2]:match[3]]
							written[table] = struct{}{}

							if _, ok := auditLogTables[table]; !ok {
								continue
							}

							// RETURNING is added to the statement itself, so
							// it cannot see a write made inside a CTE.
							assert.Equal(
								t,
								strings.Count(prefix, "("),
								strings.Count(prefix, ")"),
								"%s: write to %s is inside a CTE",
								files.Position(n.Pos()),
								table,
							)
						}
					case *ast.CallExpr:
						name, ok := n.Fun.(*ast.Ident)
						if !ok || !strings.HasSuffix(name.Name, "Recorded") {
							return true
						}

						table, ok := n.Args[3].(*ast.BasicLit)
						require.True(t, ok, "%s: table must be a literal", files.Position(n.Pos()))

						value, err := strconv.Unquote(table.Value)
						require.NoError(t, err)

						recorded[value] = struct{}{}
					}

					return true
				},
			)

			for table := range written {
				if _, ok := auditLogTables[table]; !ok {
					continue
				}

				assert.Contains(
					t,
					recorded,
					table,
					"%s: %s writes to %s without recording it",
					files.Position(fn.Pos()),
					fn.Name.Name,
					table,
				)
			}
		}
	}
}

func hasScoperParam(fn *ast.FuncDecl) bool {
	for _, param := range fn.Type.Params.List {
		if name, ok := param.Type.(*ast.Ident); ok && name.Name == "Scoper" {
			return true
		}
	}

	return false
}
