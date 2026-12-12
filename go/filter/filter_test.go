// Copyright 2026 Taisei Kon
// SPDX-License-Identifier: Apache-2.0

package filter_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/kon72/aip160/go/filter"
)

func TestParseEmptyFilter(t *testing.T) {
	t.Parallel()
	for _, src := range []string{"", " ", "\t\r\n"} {
		f, err := filter.Parse(src)
		if err != nil {
			t.Fatalf("Parse(%q) returned an unexpected error: %v", src, err)
		}
		if f.Expression != nil {
			t.Errorf("Parse(%q).Expression = %#v, want nil", src, f.Expression)
		}
		if got, want := filter.Format(f), ""; got != want {
			t.Errorf("Format(Parse(%q)) = %q, want %q", src, got, want)
		}
	}
}

func TestParseTree(t *testing.T) {
	t.Parallel()
	tests := []struct {
		src  string
		want filter.Node
	}{
		{
			src: "msg != 'hello'",
			want: &filter.Restriction{
				Comparable: &filter.Text{Value: "msg", Start: 0, End: 3},
				Comparator: "!=",
				Argument:   &filter.String{Value: "hello", Start: 7, End: 14},
				Start:      0,
				End:        14,
			},
		},
		{
			src: "NOT (a OR b)",
			want: &filter.Not{
				Operator: "NOT",
				Operand: &filter.Or{
					Operands: []filter.Node{
						&filter.Text{Value: "a", Start: 5, End: 6},
						&filter.Text{Value: "b", Start: 10, End: 11},
					},
					Start: 5,
					End:   11,
				},
				Start: 0,
				End:   12,
			},
		},
		{
			// The positions count bytes: "ä" and "ö" have two bytes each.
			src: `ä.b:"ö"`,
			want: &filter.Restriction{
				Comparable: &filter.Member{
					Value: &filter.Text{Value: "ä", Start: 0, End: 2},
					Fields: []filter.Node{
						&filter.Text{Value: "b", Start: 3, End: 4},
					},
					Start: 0,
					End:   4,
				},
				Comparator: ":",
				Argument:   &filter.String{Value: "ö", Start: 5, End: 9},
				Start:      0,
				End:        9,
			},
		},
		{
			src: "math.mem('30mb')",
			want: &filter.Call{
				Name: "math.mem",
				Arguments: []filter.Node{
					&filter.String{Value: "30mb", Start: 9, End: 15},
				},
				Start: 0,
				End:   16,
			},
		},
	}
	for _, tc := range tests {
		f, err := filter.Parse(tc.src)
		if err != nil {
			t.Errorf("Parse(%q) returned an unexpected error: %v", tc.src, err)
			continue
		}
		if diff := cmp.Diff(tc.want, f.Expression); diff != "" {
			t.Errorf("Parse(%q) tree mismatch (-want +got):\n%s", tc.src, diff)
		}
	}
}

func TestParseErrorSpanCountsBytes(t *testing.T) {
	t.Parallel()
	// "ä" has two bytes, so the "!" is at the byte offset 2.
	_, err := filter.Parse("ä!")
	want := &filter.SyntaxError{
		Code:  filter.CodeInvalidCharacter,
		Start: 2,
		End:   3,
	}
	checkSyntaxError(t, `Parse("ä!")`, err, want)
}

func TestParseDefaultLengthLimit(t *testing.T) {
	t.Parallel()
	src := strings.Repeat("a", 100_000)
	if _, err := filter.Parse(src); err != nil {
		t.Errorf("Parse of 100,000 characters failed: %v", err)
	}
	_, err := filter.Parse(src + "a")
	want := &filter.SyntaxError{
		Code:  filter.CodeFilterTooLong,
		Start: 100_000,
		End:   100_001,
	}
	checkSyntaxError(t, "Parse of 100,001 characters", err, want)

	// The limit counts runes, and the span counts bytes.
	_, err = filter.Parse(strings.Repeat("ä", 100_001))
	want = &filter.SyntaxError{
		Code:  filter.CodeFilterTooLong,
		Start: 200_000,
		End:   200_002,
	}
	checkSyntaxError(t, "Parse of 100,001 two-byte characters", err, want)
}

func TestParseDefaultDepthLimit(t *testing.T) {
	t.Parallel()
	groups := func(n int) string {
		return strings.Repeat("(", n) + "a" + strings.Repeat(")", n)
	}
	calls := func(n int) string {
		return strings.Repeat("call(", n) + "a" + strings.Repeat(")", n)
	}
	for _, src := range []string{groups(250), calls(250)} {
		if _, err := filter.Parse(src); err != nil {
			t.Errorf("Parse(%.20q...) failed: %v", src, err)
		}
	}
	_, err := filter.Parse(groups(251))
	want := &filter.SyntaxError{
		Code:  filter.CodeNestingTooDeep,
		Start: 250,
		End:   251,
	}
	checkSyntaxError(t, "Parse of 251 nested groups", err, want)

	_, err = filter.Parse(calls(251))
	want = &filter.SyntaxError{
		Code:  filter.CodeNestingTooDeep,
		Start: 1_254,
		End:   1_255,
	}
	checkSyntaxError(t, "Parse of 251 nested calls", err, want)
}

func TestLimitOptionsPanicBelowOne(t *testing.T) {
	t.Parallel()
	options := map[string]func(int) filter.ParseOption{
		"LengthLimit": filter.LengthLimit,
		"DepthLimit":  filter.DepthLimit,
	}
	for name, option := range options {
		for _, n := range []int{0, -1} {
			func() {
				defer func() {
					if recover() == nil {
						t.Errorf("%s(%d) did not panic", name, n)
					}
				}()
				option(n)
			}()
		}
	}
}

func TestSyntaxErrorMessage(t *testing.T) {
	t.Parallel()
	err := &filter.SyntaxError{
		Code:    "SOME_CODE",
		Start:   7,
		End:     9,
		Message: "reason",
	}
	if got, want := err.Error(), "SOME_CODE at offset 7: reason"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

// checkSyntaxError checks that err is a *SyntaxError with the code and the span
// of want. The call describes the call that returned err.
func checkSyntaxError(t *testing.T, call string, err error, want *filter.SyntaxError) {
	t.Helper()
	var got *filter.SyntaxError
	if !errors.As(err, &got) {
		t.Errorf("%s returned %v, want a *SyntaxError", call, err)
		return
	}
	ignoreMessage := cmpopts.IgnoreFields(filter.SyntaxError{}, "Message")
	if diff := cmp.Diff(want, got, ignoreMessage); diff != "" {
		t.Errorf("%s error mismatch (-want +got):\n%s", call, diff)
	}
}
