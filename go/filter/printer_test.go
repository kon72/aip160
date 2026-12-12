// Copyright 2026 Taisei Kon
// SPDX-License-Identifier: Apache-2.0

package filter_test

import (
	"testing"

	"github.com/kon72/aip160/go/filter"
)

func TestFormat(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		f    *filter.Filter
		want string
	}{
		{
			name: "empty filter",
			f:    &filter.Filter{},
			want: "",
		},
		{
			// A program can build a tree without offsets.
			name: "tree without offsets",
			f: &filter.Filter{Expression: &filter.And{
				Operands: []filter.Node{
					&filter.Restriction{
						Comparable: member("experiment", "rollout"),
						Comparator: "<=",
						Argument: &filter.Call{
							Name:      "cohort",
							Arguments: []filter.Node{member("request", "user")},
						},
					},
					&filter.Not{
						Operator: "-",
						Operand: &filter.Restriction{
							Comparable: text("file"),
							Comparator: ":",
							Argument:   &filter.String{Value: ".java"},
						},
					},
				},
			}},
			want: `experiment.rollout <= cohort(request.user) AND -file:".java"`,
		},
		{
			name: "groups where the tree needs them",
			f: &filter.Filter{Expression: &filter.Sequence{
				Operands: []filter.Node{
					&filter.Or{Operands: []filter.Node{text("a"), text("b")}},
					&filter.And{Operands: []filter.Node{text("c"), text("d")}},
					&filter.Not{
						Operator: "NOT",
						Operand: &filter.Not{
							Operator: "-",
							Operand:  text("e"),
						},
					},
				},
			}},
			want: "a OR b (c AND d) NOT (-e)",
		},
		{
			name: "escapes",
			f: &filter.Filter{Expression: &filter.String{
				Value: "a\"b\\c\td\x00\x7f\u0085é'",
			}},
			want: `"a\"b\\c\td\u0000\u007f\u0085é'"`,
		},
		{
			// Format writes a tree that Parse cannot return as it is.
			name: "text with a space",
			f: &filter.Filter{Expression: &filter.Restriction{
				Comparable: text("a b"),
				Comparator: "=",
				Argument:   text("c"),
			}},
			want: "a b = c",
		},
	}
	for _, tc := range tests {
		if got := filter.Format(tc.f); got != tc.want {
			t.Errorf("Format() of the %s = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestFormatPanicsOnNilNode(t *testing.T) {
	t.Parallel()
	defer func() {
		if recover() == nil {
			t.Error("Format() of a negation without an operand did not panic")
		}
	}()
	filter.Format(&filter.Filter{Expression: &filter.Not{Operator: "-"}})
}

// text returns a Text without offsets.
func text(value string) *filter.Text {
	return &filter.Text{Value: value}
}

// member returns a Member of Text values without offsets.
func member(value string, fields ...string) *filter.Member {
	m := &filter.Member{Value: text(value)}
	for _, field := range fields {
		m.Fields = append(m.Fields, text(field))
	}
	return m
}
