// Copyright 2026 Taisei Kon
// SPDX-License-Identifier: Apache-2.0

package filter_test

import (
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/kon72/aip160/conformance"
	"github.com/kon72/aip160/go/filter"
	"github.com/kon72/aip160/go/internal/tree"
)

// ignoreOffsets is a cmp option that ignores the offsets of the nodes.
var ignoreOffsets = cmp.FilterPath(func(p cmp.Path) bool {
	field, ok := p.Last().(cmp.StructField)
	return ok && (field.Name() == "Start" || field.Name() == "End")
}, cmp.Ignore())

// FuzzParse checks that Parse returns a filter or a syntax error for any input.
// The span of an error stays inside the input and does not start or end inside
// a character, and the tree of a filter passes the checks of checkNode.
//
// The seed corpus is every filter in the conformance data that a Go string can
// hold, plus the files in testdata/fuzz/FuzzParse.
func FuzzParse(f *testing.F) {
	addConformanceSeeds(f)
	f.Fuzz(func(t *testing.T, src string) {
		parsed, err := filter.Parse(src)
		if err == nil {
			if parsed == nil {
				t.Fatalf("Parse(%q) returned neither a filter nor an error", src)
			}
			if parsed.Expression != nil {
				checkNode(t, src, parsed.Expression, 0, len(src))
			}
			return
		}
		var syntaxErr *filter.SyntaxError
		if !errors.As(err, &syntaxErr) {
			t.Fatalf("Parse(%q) returned a %T, want a *SyntaxError", src, err)
		}
		if _, _, err := tree.Span(syntaxErr, src); err != nil {
			t.Errorf("Parse(%q) reported %v", src, err)
		}
	})
}

// FuzzFormat checks that the canonical form of a valid filter is a valid filter
// with the same tree, apart from the offsets, and that it is its own canonical
// form.
//
// The seed corpus is every filter in the conformance data that a Go string can
// hold, plus the files in testdata/fuzz/FuzzFormat.
func FuzzFormat(f *testing.F) {
	addConformanceSeeds(f)
	f.Fuzz(func(t *testing.T, src string) {
		parsed, err := filter.Parse(src)
		if err != nil {
			return
		}
		canonical := filter.Format(parsed)
		// The canonical form can be longer than the source, and the limit counts
		// runes, of which a string has at most as many as bytes.
		reparsed, err := filter.Parse(canonical, filter.LengthLimit(len(canonical)+1))
		if err != nil {
			t.Fatalf("Parse(%q), of the canonical form of %q, failed: %v", canonical, src, err)
		}
		diff := cmp.Diff(parsed, reparsed, ignoreOffsets)
		if diff != "" {
			t.Errorf("the canonical form %q of %q has another tree (-source +canonical form):\n%s", canonical, src, diff)
		}
		if got := filter.Format(reparsed); got != canonical {
			t.Errorf("Format(Parse(%q)) = %q, want the canonical form unchanged", canonical, got)
		}
	})
}

// addConformanceSeeds adds every filter in the conformance data that a Go
// string can hold to the seed corpus of f.
func addConformanceSeeds(f *testing.F) {
	f.Helper()
	files, err := conformance.Load()
	if err != nil {
		f.Fatalf("conformance.Load() failed: %v", err)
	}
	for _, file := range files {
		for _, tc := range file.Tests {
			if src, ok := tc.Input(); ok {
				f.Add(src)
			}
		}
	}
}

// checkNode checks a node of the tree of src and the nodes below it. The span
// of the node is not empty and inside the bounds from lo to hi, which are the
// span of its parent, and the spans of its children do not overlap. A Text
// holds the bytes of its span, and the span of a String starts and ends with
// the same quote.
func checkNode(t *testing.T, src string, n filter.Node, lo, hi int) {
	t.Helper()
	start, end := n.Span()
	if start < lo || end <= start || end > hi {
		t.Fatalf("Parse(%q) returned a %T from %d to %d, outside the bounds from %d to %d", src, n, start, end, lo, hi)
	}
	switch n := n.(type) {
	case *filter.Text:
		if n.Value != src[start:end] {
			t.Errorf("Parse(%q) returned the text %q for the span %q", src, n.Value, src[start:end])
		}
	case *filter.String:
		quote := src[start]
		isQuote := quote == '"' || quote == '\''
		if end-start < 2 || !isQuote || src[end-1] != quote {
			t.Errorf("Parse(%q) returned a string for the span %q", src, src[start:end])
		}
	}
	for _, child := range children(n) {
		checkNode(t, src, child, start, end)
		_, start = child.Span()
	}
}

// children returns the children of a node in the order of the source.
func children(n filter.Node) []filter.Node {
	switch n := n.(type) {
	case *filter.And:
		return n.Operands
	case *filter.Sequence:
		return n.Operands
	case *filter.Or:
		return n.Operands
	case *filter.Not:
		return []filter.Node{n.Operand}
	case *filter.Restriction:
		return []filter.Node{n.Comparable, n.Argument}
	case *filter.Member:
		return append([]filter.Node{n.Value}, n.Fields...)
	case *filter.Call:
		return n.Arguments
	}
	return nil
}
