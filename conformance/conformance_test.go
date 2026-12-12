// Copyright 2026 Taisei Kon
// SPDX-License-Identifier: Apache-2.0

package conformance_test

import (
	"encoding/json"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/kon72/aip160/conformance"
)

func TestLoad(t *testing.T) {
	t.Parallel()
	files, err := conformance.Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}
	seen := make(map[string]bool)
	for _, f := range files {
		for _, tc := range f.Tests {
			id := tc.ID(f.Suite)
			if seen[id] {
				t.Errorf("Load() returned the test ID %s more than once", id)
			}
			seen[id] = true
		}
	}
	if len(seen) == 0 {
		t.Error("Load() returned no tests")
	}
}

func TestInput(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		json   string
		want   string
		wantOK bool
	}{
		{
			name:   "filter",
			json:   `{"filter": "a b"}`,
			want:   "a b",
			wantOK: true,
		},
		{
			name:   "UTF-8",
			json:   `{"filterUtf8": "61 FF 62"}`,
			want:   "a\xffb",
			wantOK: true,
		},
		{
			name:   "UTF-16",
			json:   `{"filterUtf16": "0061 D800 0062"}`,
			wantOK: false,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var test conformance.Test
			if err := json.Unmarshal([]byte(tc.json), &test); err != nil {
				t.Fatalf("json.Unmarshal(%s) failed: %v", tc.json, err)
			}
			got, ok := test.Input()
			if got != tc.want || ok != tc.wantOK {
				t.Errorf("Input() = %q, %t, want %q, %t", got, ok, tc.want, tc.wantOK)
			}
		})
	}
}

func TestCodeUnitsUnmarshalJSON(t *testing.T) {
	t.Parallel()
	var got conformance.CodeUnits
	if err := json.Unmarshal([]byte(`"0061 D800 FFFF"`), &got); err != nil {
		t.Fatalf("json.Unmarshal() failed: %v", err)
	}
	want := conformance.CodeUnits{0x0061, 0xD800, 0xFFFF}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("json.Unmarshal() mismatch (-want +got):\n%s", diff)
	}
}

func TestBytesRejectsOtherForms(t *testing.T) {
	t.Parallel()
	for _, input := range []string{
		`""`,       // No number.
		`" 61"`,    // A leading space.
		`"61  62"`, // Two spaces.
		`"6"`,      // Too few digits.
		`"616"`,    // Too many digits.
		`"ff"`,     // Lowercase digits.
		`"+F"`,     // A sign.
		`"GG"`,     // Not hexadecimal.
		`97`,       // Not a string.
	} {
		var b conformance.Bytes
		if err := json.Unmarshal([]byte(input), &b); err == nil {
			t.Errorf("json.Unmarshal(%s) succeeded, want an error", input)
		}
	}
}
