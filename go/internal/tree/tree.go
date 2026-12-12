// Copyright 2026 Taisei Kon
// SPDX-License-Identifier: Apache-2.0

// Package tree writes a parsed filter in the tree encoding of the conformance
// tests, which TREE-5 in docs/spec.md defines, and converts the span of a
// syntax error to the positions of the tests. The conformance runner and the
// testee program of the differential test use it.
package tree

import (
	"fmt"
	"unicode/utf8"

	"github.com/kon72/aip160/go/filter"
)

// Encode returns the tree of f in the encoding of the conformance tests, as a
// value for encoding/json. [filter.Parse] returned f for src.
//
// The positions in the tree count code points, and a byte outside a valid UTF-8
// sequence counts as one code point. A byte offset inside a code point becomes
// the position -1, so that no comparison with a valid tree can pass.
func Encode(f *filter.Filter, src string) map[string]any {
	root := map[string]any{"kind": "filter"}
	if f.Expression != nil {
		e := encoder{positions: positions(src)}
		root["expression"] = e.node(f.Expression)
	}
	return root
}

// Span returns the start and the end of the span of e in the positions of the
// conformance tests, which count code points as the positions of [Encode] do.
// [filter.Parse] returned e for src.
//
// Span returns an error if the byte offsets of e are not a span of src, or if
// one of them is inside a code point. A conversion that counts the code points
// before an offset accepts such an offset as the next position.
func Span(e *filter.SyntaxError, src string) (int, int, error) {
	if e.Start < 0 || e.End < e.Start || e.End > len(src) {
		return 0, 0, fmt.Errorf("the byte span from %d to %d, want 0 <= start <= end <= %d", e.Start, e.End, len(src))
	}
	p := positions(src)
	start, end := p[e.Start], p[e.End]
	if start < 0 || end < 0 {
		return 0, 0, fmt.Errorf("the byte span from %d to %d, which starts or ends inside a code point", e.Start, e.End)
	}
	return start, end, nil
}

// encoder converts the nodes of a tree.
type encoder struct {
	// positions maps each byte offset in the source to a position.
	positions []int
}

// node returns the encoding of n.
func (e encoder) node(n filter.Node) map[string]any {
	start, end := n.Span()
	out := map[string]any{
		"start": e.positions[start],
		"end":   e.positions[end],
	}
	switch n := n.(type) {
	case *filter.And:
		out["kind"] = "and"
		out["operands"] = e.nodes(n.Operands)
	case *filter.Sequence:
		out["kind"] = "sequence"
		out["operands"] = e.nodes(n.Operands)
	case *filter.Or:
		out["kind"] = "or"
		out["operands"] = e.nodes(n.Operands)
	case *filter.Not:
		out["kind"] = "not"
		out["operator"] = n.Operator
		out["operand"] = e.node(n.Operand)
	case *filter.Restriction:
		out["kind"] = "restriction"
		out["comparable"] = e.node(n.Comparable)
		out["comparator"] = n.Comparator
		out["argument"] = e.node(n.Argument)
	case *filter.Member:
		out["kind"] = "member"
		out["value"] = e.node(n.Value)
		out["fields"] = e.nodes(n.Fields)
	case *filter.Call:
		out["kind"] = "call"
		out["name"] = n.Name
		out["arguments"] = e.nodes(n.Arguments)
	case *filter.Text:
		out["kind"] = "text"
		out["value"] = n.Value
	case *filter.String:
		out["kind"] = "string"
		out["value"] = n.Value
	default:
		panic(fmt.Sprintf("tree: unknown node type %T", n))
	}
	return out
}

// nodes returns the encoding of each node in ns. It returns an empty slice, not
// nil, for no nodes, so that encoding/json writes an empty array.
func (e encoder) nodes(ns []filter.Node) []any {
	out := make([]any, len(ns))
	for i, n := range ns {
		out[i] = e.node(n)
	}
	return out
}

// positions returns the position of each byte offset in src, from 0 to
// len(src). An offset inside a code point has the position -1.
func positions(src string) []int {
	out := make([]int, len(src)+1)
	position := 0
	for i := 0; i < len(src); position++ {
		_, size := utf8.DecodeRuneInString(src[i:])
		out[i] = position
		for j := 1; j < size; j++ {
			out[i+j] = -1
		}
		i += size
	}
	out[len(src)] = position
	return out
}
