// Copyright 2026 Taisei Kon
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestRun(t *testing.T) {
	t.Parallel()
	input := `{"filter": ""}
{"filter": "a)"}
{"filter": "a.b.c", "lengthLimit": 3}
{"filter": " ä ", "depthLimit": 2}
`
	// The positions count code points, so the end of "ä" is 2, and the canonical
	// form has no whitespace around it.
	want := strings.Join([]string{
		`{"tree":{"kind":"filter"},"canonical":""}`,
		`{"error":{"code":"UNEXPECTED_TOKEN","start":1,"end":2}}`,
		`{"error":{"code":"FILTER_TOO_LONG","start":3,"end":5}}`,
		`{"tree":{"expression":{"end":2,"kind":"text","start":1,"value":"ä"},"kind":"filter"},"canonical":"ä"}`,
		"",
	}, "\n")
	var got bytes.Buffer
	if err := run(strings.NewReader(input), &got); err != nil {
		t.Fatalf("run() failed: %v", err)
	}
	if diff := cmp.Diff(want, got.String()); diff != "" {
		t.Errorf("run() output mismatch (-want +got):\n%s", diff)
	}
}

func TestRunRejectsInvalidRequests(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		input string
	}{
		{name: "missing filter", input: `{}`},
		{name: "unknown property", input: `{"filter": "", "extra": 1}`},
		{name: "zero limit", input: `{"filter": "", "lengthLimit": 0}`},
		{name: "negative limit", input: `{"filter": "", "depthLimit": -1}`},
		{name: "fractional limit", input: `{"filter": "", "lengthLimit": 1.5}`},
		{name: "not JSON", input: `filter`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var out bytes.Buffer
			if err := run(strings.NewReader(tc.input), &out); err == nil {
				t.Errorf("run(%q) succeeded, want an error", tc.input)
			}
		})
	}
}
