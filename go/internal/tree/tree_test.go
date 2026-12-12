// Copyright 2026 Taisei Kon
// SPDX-License-Identifier: Apache-2.0

package tree_test

import (
	"testing"

	"github.com/kon72/aip160/go/filter"
	"github.com/kon72/aip160/go/internal/tree"
)

func TestSpan(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name               string
		src                string
		start, end         int
		wantStart, wantEnd int
	}{
		{name: "one-byte characters", src: "a)", start: 1, end: 2, wantStart: 1, wantEnd: 2},
		{name: "empty span at the end", src: "(a", start: 2, end: 2, wantStart: 2, wantEnd: 2},
		{name: "two-byte character", src: "a\u0085b", start: 1, end: 3, wantStart: 1, wantEnd: 2},
		{name: "after a four-byte character", src: "😀!", start: 4, end: 5, wantStart: 1, wantEnd: 2},
		// A byte outside a valid UTF-8 sequence counts as one code point.
		{name: "invalid byte", src: "a\xffb", start: 1, end: 2, wantStart: 1, wantEnd: 2},
		{name: "truncated sequence", src: "a\xf0\x9f\x98", start: 2, end: 3, wantStart: 2, wantEnd: 3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			e := &filter.SyntaxError{Start: tc.start, End: tc.end}
			start, end, err := tree.Span(e, tc.src)
			if err != nil {
				t.Fatalf("Span(%d to %d, %q) failed: %v", tc.start, tc.end, tc.src, err)
			}
			if start != tc.wantStart || end != tc.wantEnd {
				t.Errorf("Span(%d to %d, %q) = %d, %d, want %d, %d",
					tc.start, tc.end, tc.src, start, end, tc.wantStart, tc.wantEnd)
			}
		})
	}
}

func TestSpanRejectsWrongSpans(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		src        string
		start, end int
	}{
		{name: "end inside a two-byte character", src: "a\u0085b", start: 1, end: 2},
		{name: "end inside a four-byte character", src: "\"\\😀\"", start: 1, end: 3},
		{name: "start inside a four-byte character", src: "😀", start: 2, end: 4},
		{name: "negative start", src: "ab", start: -1, end: 1},
		{name: "end before the start", src: "ab", start: 2, end: 1},
		{name: "end after the source", src: "ab", start: 1, end: 3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			e := &filter.SyntaxError{Start: tc.start, End: tc.end}
			if start, end, err := tree.Span(e, tc.src); err == nil {
				t.Errorf("Span(%d to %d, %q) = %d, %d, want an error", tc.start, tc.end, tc.src, start, end)
			}
		})
	}
}
