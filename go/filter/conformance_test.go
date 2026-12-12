// Copyright 2026 Taisei Kon
// SPDX-License-Identifier: Apache-2.0

package filter_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/kon72/aip160/conformance"
	"github.com/kon72/aip160/go/filter"
	"github.com/kon72/aip160/go/internal/tree"
)

// expectedFailuresFile lists the conformance tests that this implementation
// fails, with one test ID on each line.
const expectedFailuresFile = "testdata/expected_failures.txt"

// TestConformance runs every conformance test.
//
// A test in the expected-failure list must fail. When it passes, the runner
// reports an error until someone removes the entry.
func TestConformance(t *testing.T) {
	t.Parallel()
	files, err := conformance.Load()
	if err != nil {
		t.Fatalf("conformance.Load() failed: %v", err)
	}
	expected := readExpectedFailures(t)
	for _, f := range files {
		if !strings.HasPrefix(f.Suite, "parse/") {
			t.Errorf("suite %q has a kind that this runner does not recognize", f.Suite)
			continue
		}
		for _, tc := range f.Tests {
			id := tc.ID(f.Suite)
			wantFailure := expected[id]
			delete(expected, id)
			t.Run(id, func(t *testing.T) {
				t.Parallel()
				src, ok := tc.Input()
				if !ok {
					if wantFailure {
						t.Fatalf("Go cannot run the test; remove it from %s", expectedFailuresFile)
					}
					t.Skip("a Go string cannot hold a lone surrogate")
				}
				err := checkParse(src, tc)
				switch {
				case wantFailure && err == nil:
					t.Errorf("test passes; remove it from %s", expectedFailuresFile)
				case wantFailure:
					t.Skipf("expected failure: %v", err)
				case err != nil:
					t.Error(err)
				}
			})
		}
	}
	stale := make([]string, 0, len(expected))
	for id := range expected {
		stale = append(stale, id)
	}
	slices.Sort(stale)
	for _, id := range stale {
		t.Errorf("%s lists %s, which is not a test", expectedFailuresFile, id)
	}
}

// checkParse parses src, the filter of tc, with the limits of tc and compares
// the result with the expectation. It returns nil when the implementation
// conforms.
func checkParse(src string, tc conformance.Test) error {
	opts, call := parseCall(src, tc)
	f, err := filter.Parse(src, opts...)
	if tc.Error != nil {
		return checkError(src, *tc.Error, call, err)
	}
	if err != nil {
		return fmt.Errorf("%s failed: %w", call, err)
	}
	got, err := treeOf(f, src)
	if err != nil {
		return fmt.Errorf("%s: %w", call, err)
	}
	if diff := cmp.Diff(tc.Tree, got); diff != "" {
		return fmt.Errorf("%s tree mismatch (-want +got):\n%s", call, diff)
	}
	if tc.Canonical == nil {
		return nil
	}
	if got, want := filter.Format(f), *tc.Canonical; got != want {
		return fmt.Errorf("Format(%s) = %q, want %q", call, got, want)
	}
	return nil
}

// checkError checks that err, which Parse returned for src, is a *SyntaxError
// with the code and the span of want. The call describes the call to Parse. It
// returns nil when the implementation conforms.
func checkError(src string, want conformance.Error, call string, err error) error {
	if err == nil {
		return fmt.Errorf("%s succeeded, want a *SyntaxError with code %s", call, want.Code)
	}
	var syntaxErr *filter.SyntaxError
	if !errors.As(err, &syntaxErr) {
		return fmt.Errorf("%s returned a %T, want a *SyntaxError: %w", call, err, err)
	}
	// The API reports byte offsets, and the test data counts characters. A byte
	// outside a valid UTF-8 sequence counts as one character.
	start, end, err := tree.Span(syntaxErr, src)
	if err != nil {
		return fmt.Errorf("%s reported %w", call, err)
	}
	got := conformance.Error{Code: syntaxErr.Code, Start: start, End: end}
	if diff := cmp.Diff(want, got); diff != "" {
		return fmt.Errorf("%s error mismatch (-want +got):\n%s", call, diff)
	}
	return nil
}

// parseCall returns the options that set the limits of tc and a description of
// the call to Parse for messages, such as `Parse("a", LengthLimit(3))`.
func parseCall(src string, tc conformance.Test) ([]filter.ParseOption, string) {
	var opts []filter.ParseOption
	args := []string{strconv.Quote(src)}
	if tc.LengthLimit != nil {
		opts = append(opts, filter.LengthLimit(*tc.LengthLimit))
		args = append(args, fmt.Sprintf("LengthLimit(%d)", *tc.LengthLimit))
	}
	if tc.DepthLimit != nil {
		opts = append(opts, filter.DepthLimit(*tc.DepthLimit))
		args = append(args, fmt.Sprintf("DepthLimit(%d)", *tc.DepthLimit))
	}
	return opts, "Parse(" + strings.Join(args, ", ") + ")"
}

// treeOf returns the tree of f, which Parse returned for src, in the encoding
// of the conformance tests. The tree has the types that encoding/json gives the
// trees of the test data, such as float64 for a position.
func treeOf(f *filter.Filter, src string) (map[string]any, error) {
	data, err := json.Marshal(tree.Encode(f, src))
	if err != nil {
		return nil, fmt.Errorf("cannot encode the tree: %w", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		return nil, fmt.Errorf("cannot decode the tree: %w", err)
	}
	return decoded, nil
}

// readExpectedFailures returns the test IDs in the expected-failure list. A
// line can end with a comment that starts with "#".
func readExpectedFailures(t *testing.T) map[string]bool {
	t.Helper()
	data, err := os.ReadFile(expectedFailuresFile)
	if err != nil {
		t.Fatalf("cannot read the expected-failure list: %v", err)
	}

	ids := make(map[string]bool)
	for line := range strings.Lines(string(data)) {
		entry, _, _ := strings.Cut(line, "#")
		id := strings.TrimSpace(entry)
		if id == "" {
			continue
		}
		if ids[id] {
			t.Errorf("%s lists %s more than once", expectedFailuresFile, id)
		}
		ids[id] = true
	}
	return ids
}
