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

// FTR: The tests in this file reproduce upstream Rust current-state tests from
// automerge 0.11 (rust/automerge/src/automerge/current_state.rs). Each builds
// the same document on the native and Rust/WASM reference engines and asserts
// their materialization patch streams agree.

package automerge_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	automerge "go.probo.inc/probo/pkg/automerge/internal/testsupport"
)

func basicStateDocument(
	t *testing.T,
	factory func(automerge.ActorID) (*automerge.Document, error),
) *automerge.Document {
	t.Helper()

	document, err := factory(actor(1))
	require.NoError(t, err)
	closeDocument(t, document)

	require.NoError(
		t,
		document.Root().PutScalar(

			"key",
			automerge.Scalar{Type: automerge.ScalarTypeString, String: "value"},
		),
	)

	mapObject, err := document.Root().CreateObject("map", automerge.ObjectTypeMap)
	require.NoError(t, err)
	require.NoError(
		t,
		mapObject.PutScalar(

			"nested_key",
			automerge.Scalar{Type: automerge.ScalarTypeString, String: "value"},
		),
	)

	list, err := document.Root().CreateObject("list", automerge.ObjectTypeList)
	require.NoError(t, err)
	require.NoError(
		t,
		list.InsertScalar(

			0,
			automerge.Scalar{Type: automerge.ScalarTypeString, String: "value"},
		),
	)

	text, err := document.CreateText("text")
	require.NoError(t, err)
	require.NoError(t, text.Splice(0, 0, "a"))

	_, err = document.Commit("basic", commitTime)
	require.NoError(t, err)

	return document
}

func currentStateParity(
	t *testing.T,
	build func(t *testing.T, document *automerge.Document),
) map[string][]automerge.Patch {
	t.Helper()

	result := make(map[string][]automerge.Patch)

	for _, engine := range rustParityEngines() {
		document, err := engine.open(actor(1))
		require.NoError(t, err)
		closeDocument(t, document)

		build(t, document)

		_, err = document.CommitNow("state")
		require.NoError(t, err)

		patches, err := document.CurrentState()
		require.NoError(t, err)

		result[engine.name] = patches
	}

	return result
}

// TestRustCurrentState_TextSpliced reproduces current_state test_text_spliced.
func TestRustCurrentState_TextSpliced(t *testing.T) {
	t.Parallel()

	patches := currentStateParity(
		t,
		func(t *testing.T, document *automerge.Document) {
			text, err := document.CreateText("text")
			require.NoError(t, err)
			require.NoError(t, text.Splice(0, 0, "a"))
			require.NoError(t, text.Splice(1, 0, "bcdef"))
			require.NoError(t, text.Splice(2, 2, "g"))
		},
	)

	assert.Equal(t, patches["reference"], patches["native"])
	require.Len(t, patches["native"], 2)
	assert.Equal(t, automerge.PatchSpliceText, patches["native"][1].Action)
	assert.Equal(t, "abgef", patches["native"][1].Text)
}

// TestRustCurrentState_MultipleListInsertions reproduces
// test_multiple_list_insertions.
func TestRustCurrentState_MultipleListInsertions(t *testing.T) {
	t.Parallel()

	patches := currentStateParity(
		t,
		func(t *testing.T, document *automerge.Document) {
			list, err := document.Root().CreateObject("list", automerge.ObjectTypeList)
			require.NoError(t, err)
			require.NoError(t, list.InsertScalar(0, automerge.Scalar{Type: automerge.ScalarTypeInt, Int: 1}))
			require.NoError(t, list.InsertScalar(1, automerge.Scalar{Type: automerge.ScalarTypeInt, Int: 2}))
		},
	)

	assert.Equal(t, patches["reference"], patches["native"])
}

// TestRustCurrentState_ConcurrentInsertions reproduces
// test_concurrent_insertions_at_same_index.
func TestRustCurrentState_ConcurrentInsertions(t *testing.T) {
	t.Parallel()

	result := make(map[string][]automerge.Patch)

	for _, engine := range rustParityEngines() {
		document, err := engine.open(actor(0xaa))
		require.NoError(t, err)
		closeDocument(t, document)
		list, err := document.Root().CreateObject("list", automerge.ObjectTypeList)
		require.NoError(t, err)
		_, err = document.Commit("list", commitTime)
		require.NoError(t, err)

		other, err := document.Fork(actor(0xbb))
		require.NoError(t, err)
		closeDocument(t, other)

		require.NoError(t, list.InsertScalar(0, automerge.Scalar{Type: automerge.ScalarTypeInt, Int: 1}))

		_, err = document.Commit("one", commitTime.Add(time.Second))
		require.NoError(t, err)

		otherList, err := other.Root().Object("list")
		require.NoError(t, err)
		require.NoError(t, otherList.InsertScalar(0, automerge.Scalar{Type: automerge.ScalarTypeInt, Int: 2}))

		_, err = other.Commit("two", commitTime.Add(time.Second))
		require.NoError(t, err)

		_, err = document.Merge(other)
		require.NoError(t, err)

		patches, err := document.CurrentState()
		require.NoError(t, err)

		result[engine.name] = patches
	}

	assert.Equal(t, result["reference"], result["native"])
}

// TestRustCurrentState_InsertObjects reproduces test_insert_objects.
func TestRustCurrentState_InsertObjects(t *testing.T) {
	t.Parallel()

	patches := currentStateParity(
		t,
		func(t *testing.T, document *automerge.Document) {
			list, err := document.Root().CreateObject("list", automerge.ObjectTypeList)
			require.NoError(t, err)
			mapObject, err := list.InsertObject(0, automerge.ObjectTypeMap)
			require.NoError(t, err)
			require.NoError(
				t,
				mapObject.PutScalar(

					"key",
					automerge.Scalar{Type: automerge.ScalarTypeString, String: "value"},
				),
			)
		},
	)

	assert.Equal(t, patches["reference"], patches["native"])
}

// TestRustCurrentState_InsertAndUpdate reproduces test_insert_and_update.
func TestRustCurrentState_InsertAndUpdate(t *testing.T) {
	t.Parallel()

	patches := currentStateParity(
		t,
		func(t *testing.T, document *automerge.Document) {
			list, err := document.Root().CreateObject("list", automerge.ObjectTypeList)
			require.NoError(t, err)
			require.NoError(t, list.InsertScalar(0, automerge.Scalar{Type: automerge.ScalarTypeString, String: "one"}))
			require.NoError(t, list.InsertScalar(1, automerge.Scalar{Type: automerge.ScalarTypeString, String: "two"}))
			require.NoError(t, list.PutScalarAt(0, automerge.Scalar{Type: automerge.ScalarTypeString, String: "three"}))
			require.NoError(t, list.PutScalarAt(1, automerge.Scalar{Type: automerge.ScalarTypeString, String: "four"}))
		},
	)

	assert.Equal(t, patches["reference"], patches["native"])
}

// TestRustCurrentState_Counters reproduces test_counters.
func TestRustCurrentState_Counters(t *testing.T) {
	t.Parallel()

	result := make(map[string][]automerge.Patch)

	for _, engine := range rustParityEngines() {
		document, err := engine.open(actor(0xbb))
		require.NoError(t, err)
		closeDocument(t, document)
		require.NoError(
			t,
			document.Root().PutScalar(

				"key",
				automerge.Scalar{Type: automerge.ScalarTypeCounter, Int: 1},
			),
		)
		require.NoError(t, document.Root().Increment("key", 2))
		require.NoError(t, document.Root().Increment("key", 3))
		_, err = document.Commit("counter", commitTime)
		require.NoError(t, err)

		other, err := document.Fork(actor(0xaa))
		require.NoError(t, err)
		closeDocument(t, other)
		// FTR: Fork copies history; give the conflicting value its own change.
		require.NoError(
			t,
			other.Root().PutScalar(

				"other",
				automerge.Scalar{Type: automerge.ScalarTypeString, String: "someval"},
			),
		)
		_, err = other.Commit("someval", commitTime.Add(time.Second))
		require.NoError(t, err)

		_, err = document.Merge(other)
		require.NoError(t, err)

		patches, err := document.CurrentState()
		require.NoError(t, err)

		result[engine.name] = patches
	}

	assert.Equal(t, result["reference"], result["native"])

	for _, patch := range result["native"] {
		if patch.Key == "key" {
			require.NotNil(t, patch.Value.Scalar)
			assert.Equal(t, automerge.ScalarTypeCounter, patch.Value.Scalar.Type)
			assert.Equal(t, int64(6), patch.Value.Scalar.Int)
		}
	}
}

// TestRustCurrentState_Basic reproduces the current_state basic_test.
func TestRustCurrentState_Basic(t *testing.T) {
	t.Parallel()

	nativePatches, err := basicStateDocument(t, automerge.New).CurrentState()
	require.NoError(t, err)
	referencePatches, err := basicStateDocument(t, automerge.NewReference).CurrentState()
	require.NoError(t, err)

	assert.Equal(t, referencePatches, nativePatches)

	require.Len(t, nativePatches, 7)

	assert.Equal(t, automerge.PatchPutMap, nativePatches[0].Action)
	assert.Equal(t, "key", nativePatches[0].Key)
	require.NotNil(t, nativePatches[0].Value.Scalar)
	assert.Equal(t, "value", nativePatches[0].Value.Scalar.String)

	assert.Equal(t, "list", nativePatches[1].Key)
	assert.Equal(t, automerge.ObjectTypeList, nativePatches[1].Value.Object)
	assert.Equal(t, "map", nativePatches[2].Key)
	assert.Equal(t, automerge.ObjectTypeMap, nativePatches[2].Value.Object)
	assert.Equal(t, "text", nativePatches[3].Key)
	assert.Equal(t, automerge.ObjectTypeText, nativePatches[3].Value.Object)

	assert.Equal(t, automerge.PatchPutMap, nativePatches[4].Action)
	assert.Equal(t, "nested_key", nativePatches[4].Key)

	assert.Equal(t, automerge.PatchInsert, nativePatches[5].Action)
	require.Len(t, nativePatches[5].Values, 1)
	assert.Equal(t, "value", nativePatches[5].Values[0].Value.Scalar.String)

	assert.Equal(t, automerge.PatchSpliceText, nativePatches[6].Action)
	assert.Equal(t, "a", nativePatches[6].Text)
}

// TestRustCurrentState_DeletedOpsOmitted reproduces
// current_state test_deleted_ops_omitted.
func TestRustCurrentState_DeletedOpsOmitted(t *testing.T) {
	t.Parallel()

	build := func(factory func(automerge.ActorID) (*automerge.Document, error)) []automerge.Patch {
		document, err := factory(actor(1))
		require.NoError(t, err)
		closeDocument(t, document)

		require.NoError(
			t,
			document.Root().PutScalar(

				"key",
				automerge.Scalar{Type: automerge.ScalarTypeString, String: "value"},
			),
		)
		require.NoError(t, document.Root().DeleteKey("key"))

		mapObject, err := document.Root().CreateObject("map", automerge.ObjectTypeMap)
		require.NoError(t, err)
		require.NoError(
			t,
			mapObject.PutScalar(

				"nested_key",
				automerge.Scalar{Type: automerge.ScalarTypeString, String: "value"},
			),
		)
		require.NoError(t, mapObject.DeleteKey("nested_key"))

		list, err := document.Root().CreateObject("list", automerge.ObjectTypeList)
		require.NoError(t, err)
		require.NoError(
			t,
			list.InsertScalar(

				0,
				automerge.Scalar{Type: automerge.ScalarTypeString, String: "value"},
			),
		)
		require.NoError(t, list.DeleteIndex(0))

		_, err = document.Commit("deleted", commitTime)
		require.NoError(t, err)

		patches, err := document.CurrentState()
		require.NoError(t, err)

		return patches
	}

	nativePatches := build(automerge.New)
	referencePatches := build(automerge.NewReference)

	assert.Equal(t, referencePatches, nativePatches)

	// FTR: The deleted scalar, nested key, and list element must not appear; only the
	// three surviving empty objects remain.
	for _, patch := range nativePatches {
		assert.NotEqual(t, "key", patch.Key)
		assert.NotEqual(t, "nested_key", patch.Key)
		assert.NotEqual(t, automerge.PatchInsert, patch.Action)
	}
}
