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

// Package opset defines the shared Automerge operation-set model: actors,
// operation IDs, operations, changes, scalars, objects and the validated
// document history. It is dependency-free so the storage, sync, and native
// execution packages can exchange changes without importing one another.
package opset

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"math"
	"strings"
	"unique"
)

type (
	// ActorID is an immutable, arbitrary-length Automerge actor identifier.
	//
	// It holds an interned handle to the actor bytes rather than the bytes
	// themselves, so an identifier is one machine word, two identifiers are
	// equal when their handles are, and hashing one never reads the actor
	// bytes. Operation identifiers are map keys throughout the engine, which
	// makes that the hot path. The zero value is the empty actor.
	ActorID struct {
		handle unique.Handle[string]
	}

	// ChangeHash identifies a change by the SHA-256 digest of its change chunk.
	ChangeHash [32]byte

	// OpID is an Automerge Lamport timestamp.
	OpID struct {
		Actor   ActorID
		Counter uint64
	}

	// ObjectID identifies either the root map or the operation that made an
	// object.
	ObjectID struct {
		OpID   OpID
		IsRoot bool
	}

	// Key identifies either a map property or a sequence element.
	Key struct {
		Property *string
		Element  *OpID
		IsHead   bool
	}

	// Action is the numeric action stored in an operation.
	Action uint64

	// ScalarType is the four-bit scalar tag from a value metadata column.
	ScalarType uint8

	// Scalar preserves the exact Automerge scalar type and its typed value.
	// Raw is populated for unknown, forward-compatible scalar types.
	Scalar struct {
		Type   ScalarType
		Bool   bool
		Uint   uint64
		Int    int64
		Float  float64
		String string
		Bytes  []byte
		Raw    []byte
	}

	// Operation is one decoded Automerge operation.
	Operation struct {
		ID           OpID
		Object       ObjectID
		Key          Key
		Insert       bool
		Action       Action
		Value        *Scalar
		Predecessors []OpID
		Successors   []OpID
		MarkExpand   *bool
		MarkName     *string
	}

	// Change is one decoded change. Hash is nil for non-head changes in a
	// document chunk because snapshots store only head hashes.
	Change struct {
		Hash              *ChangeHash
		Actor             ActorID
		Sequence          uint64
		StartOp           uint64
		MaxOp             uint64
		Time              int64
		Message           string
		Dependencies      []ChangeHash
		DependencyIndexes []uint64
		Operations        []Operation
		// OperationsDeferred reports that a decoder left Operations empty
		// because the document's snapshot rows already hold every operation
		// once. Whoever owns those rows collects a change's operations from
		// them when they are needed.
		OperationsDeferred bool
		Extra              *Scalar
		ExtraBytes         []byte
		Raw                []byte
	}

	// ChunkType identifies an Automerge storage chunk.
	ChunkType uint8

	// RawColumn retains a column not interpreted by this milestone.
	RawColumn struct {
		Specification uint32
		Data          []byte
	}

	// Document is a validated Automerge history.
	Document struct {
		Actors         []ActorID
		Heads          []ChangeHash
		Changes        []Change
		UnknownColumns []RawColumn
		ChunkTypes     []ChunkType

		// OperationOrder and the known columns retain the canonical snapshot
		// representation for native engines. They are derived state and are
		// never part of a change chunk.
		OperationOrder   []OpID
		ChangeColumns    []RawColumn
		OperationColumns []RawColumn

		// Canonical is storage-private decoded state carried across the opset
		// package without introducing an import cycle. Consumers that do not
		// understand it can continue to use the semantic fields above.
		Canonical any
		OwnedData []byte
	}
)

const (
	ActionMakeMap   Action = 0
	ActionSet       Action = 1
	ActionMakeList  Action = 2
	ActionDelete    Action = 3
	ActionMakeText  Action = 4
	ActionIncrement Action = 5
	ActionMakeTable Action = 6
	ActionMark      Action = 7

	ScalarNull      ScalarType = 0
	ScalarFalse     ScalarType = 1
	ScalarTrue      ScalarType = 2
	ScalarUint      ScalarType = 3
	ScalarInt       ScalarType = 4
	ScalarFloat64   ScalarType = 5
	ScalarString    ScalarType = 6
	ScalarBytes     ScalarType = 7
	ScalarCounter   ScalarType = 8
	ScalarTimestamp ScalarType = 9

	ChunkDocument         ChunkType = 0
	ChunkChange           ChunkType = 1
	ChunkCompressedChange ChunkType = 2
)

// NewActorID validates and copies an actor ID.
func NewActorID(value []byte) (ActorID, error) {
	if len(value) == 0 {
		return ActorID{}, fmt.Errorf("actor ID cannot be empty")
	}

	return MakeActorID(string(value)), nil
}

// MakeActorID returns the actor ID holding the given raw bytes. Unlike
// NewActorID it accepts the empty actor, which is the zero value.
func MakeActorID(raw string) ActorID {
	if raw == "" {
		return ActorID{}
	}

	return ActorID{handle: unique.Make(raw)}
}

// Raw returns the actor ID bytes as an immutable string.
func (a ActorID) Raw() string {
	if a == (ActorID{}) {
		return ""
	}

	return a.handle.Value()
}

// IsZero reports whether the actor ID is the empty actor.
func (a ActorID) IsZero() bool {
	return a == ActorID{}
}

// Len returns the number of bytes in the actor ID.
func (a ActorID) Len() int {
	return len(a.Raw())
}

// Bytes returns a copy of the actor ID bytes.
func (a ActorID) Bytes() []byte {
	return []byte(a.Raw())
}

// String returns the lowercase hexadecimal actor ID.
func (a ActorID) String() string {
	return hex.EncodeToString(a.Bytes())
}

// Compare returns -1, 0, or 1 using Automerge's bytewise actor ordering.
func (a ActorID) Compare(other ActorID) int {
	if a == other {
		return 0
	}

	return strings.Compare(a.Raw(), other.Raw())
}

// FTR: concurrencyMagicBytes prefixes actor IDs derived for isolated writes so they
// cannot collide with real actor IDs. It matches Rust's CONCURRENCY_MAGIC_BYTES.
var concurrencyMagicBytes = [4]byte{0x13, 0xb2, 0x23, 0x09}

// WithConcurrency derives the isolation actor for the given concurrency level,
// mirroring Rust's ActorId::with_concurrency: the magic bytes, a ULEB128 level,
// then the base actor bytes. Level zero returns the base actor unchanged.
func (a ActorID) WithConcurrency(level uint64) ActorID {
	if level == 0 {
		return a
	}

	raw := a.Raw()

	bytes := make([]byte, 0, 4+16+len(raw))
	bytes = append(bytes, concurrencyMagicBytes[:]...)
	bytes = appendULEB(bytes, level)
	bytes = append(bytes, raw...)

	return MakeActorID(string(bytes))
}

// Concurrency returns the base actor and synthetic isolation level. Ordinary
// actors are their own base at level zero.
func (a ActorID) Concurrency() (ActorID, uint64) {
	data := a.Bytes()
	if len(data) <= len(concurrencyMagicBytes) ||
		!bytes.Equal(data[:len(concurrencyMagicBytes)], concurrencyMagicBytes[:]) {
		return a, 0
	}

	var (
		level uint64
		shift uint
	)

	for index := len(concurrencyMagicBytes); index < len(data); index++ {
		value := data[index]
		if shift >= 64 || shift == 63 && value > 1 {
			return a, 0
		}

		level |= uint64(value&0x7f) << shift
		if value&0x80 == 0 {
			if level == 0 || index+1 == len(data) {
				return a, 0
			}

			return MakeActorID(string(data[index+1:])), level
		}

		shift += 7
	}

	return a, 0
}

// String returns the lowercase hexadecimal change hash.
func (h ChangeHash) String() string {
	return hex.EncodeToString(h[:])
}

// Compare orders operation IDs by their Automerge Lamport timestamp.
func (o OpID) Compare(other OpID) int {
	switch {
	case o.Counter < other.Counter:
		return -1
	case o.Counter > other.Counter:
		return 1
	default:
		return o.Actor.Compare(other.Actor)
	}
}

// RootObject returns the distinguished root map identifier.
func RootObject() ObjectID {
	return ObjectID{IsRoot: true}
}

// IsKnown reports whether the scalar type is defined by Automerge 0.10.
func (s Scalar) IsKnown() bool {
	return s.Type <= ScalarTimestamp
}

// IsFinite reports whether a float scalar is finite. Non-float scalars are
// always finite.
func (s Scalar) IsFinite() bool {
	return s.Type != ScalarFloat64 || (!math.IsInf(s.Float, 0) && !math.IsNaN(s.Float))
}

func appendULEB(data []byte, value uint64) []byte {
	for value >= 0x80 {
		data = append(data, byte(value)|0x80)
		value >>= 7
	}

	return append(data, byte(value))
}
