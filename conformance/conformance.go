// Copyright 2026 Taisei Kon
// SPDX-License-Identifier: Apache-2.0

// Package conformance provides the language-neutral conformance test data for
// AIP-160 filtering implementations.
//
// The data is JSON under testdata/. README.md in this directory documents the
// file format, and schema/test_file.schema.json defines it. The expected
// results follow the specification in docs/spec.md.
package conformance

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// Testdata holds the test files under testdata/.
//
//go:embed testdata
var Testdata embed.FS

// File is the content of one test file.
type File struct {
	// Suite identifies the file. It is the path of the file under testdata/,
	// without the .json extension.
	Suite string `json:"suite"`
	// Tests lists the tests of the suite.
	Tests []Test `json:"tests"`
}

// Test describes one filter and the result that a conforming implementation
// produces for it.
//
// A test has exactly one of Filter, FilterUTF8, and FilterUTF16, and exactly
// one of Tree and Error. A test with FilterUTF8 or FilterUTF16 has an Error,
// because its filter is not a sequence of Unicode scalar values.
type Test struct {
	// Name identifies the test within its suite.
	Name string `json:"name"`
	// Rules lists the identifiers of the rules in docs/spec.md that the test
	// checks, such as "TOKEN-3".
	Rules []string `json:"rules"`
	// Filter is the filter to parse.
	Filter *string `json:"filter"`
	// FilterUTF8 is a filter whose bytes are not valid UTF-8, which a JSON string
	// cannot hold.
	FilterUTF8 Bytes `json:"filterUtf8"`
	// FilterUTF16 is a filter whose UTF-16 code units include a lone surrogate,
	// which a Go string cannot hold.
	FilterUTF16 CodeUnits `json:"filterUtf16"`
	// LengthLimit is the length limit of the parse, as LIMIT-1 in docs/spec.md
	// defines it. It is nil when the parse has the default limit.
	LengthLimit *int `json:"lengthLimit"`
	// DepthLimit is the depth limit of the parse, as LIMIT-2 in docs/spec.md
	// defines it. It is nil when the parse has the default limit.
	DepthLimit *int `json:"depthLimit"`
	// Tree is the tree of the filter, in the encoding of TREE-5 in docs/spec.md,
	// as encoding/json decodes it. It is nil when the filter is invalid.
	Tree map[string]any `json:"tree"`
	// Canonical is the canonical form of the filter. It is nil when the filter is
	// invalid or when the test does not check the canonical form.
	Canonical *string `json:"canonical"`
	// Error is the error that parsing reports. It is nil when the filter is
	// valid.
	Error *Error `json:"error"`
}

// ID returns the identifier of t in the given suite, such as
// "parse/expressions/empty_filter". Expected-failure lists use this form.
func (t Test) ID(suite string) string {
	return suite + "/" + t.Name
}

// Input returns the filter of t as a Go string. The bytes of the string are not
// valid UTF-8 when t has FilterUTF8. Input returns false when t has
// FilterUTF16, because UTF-8 cannot encode a lone surrogate.
func (t Test) Input() (string, bool) {
	switch {
	case t.Filter != nil:
		return *t.Filter, true
	case t.FilterUTF8 != nil:
		return string(t.FilterUTF8), true
	default:
		return "", false
	}
}

// Error describes an expected syntax error.
type Error struct {
	// Code is the error code.
	Code string `json:"code"`
	// Start is the position at which the span of the error starts, in characters
	// from the start of the filter.
	Start int `json:"start"`
	// End is the position at which the span of the error ends, in characters from
	// the start of the filter.
	End int `json:"end"`
}

// Bytes is a sequence of bytes, which a test file writes as two-digit
// hexadecimal numbers separated by spaces, such as "61 FF 62".
type Bytes []byte

// UnmarshalJSON decodes the hexadecimal form of the bytes.
func (b *Bytes) UnmarshalJSON(data []byte) error {
	numbers, err := decodeHex(data, 2)
	if err != nil {
		return err
	}
	*b = make(Bytes, len(numbers))
	for i, n := range numbers {
		(*b)[i] = byte(n) // #nosec G115 -- Two hexadecimal digits fit in a byte.
	}
	return nil
}

// CodeUnits is a sequence of UTF-16 code units, which a test file writes as
// four-digit hexadecimal numbers separated by spaces, such as "0061 D800 0062".
type CodeUnits []uint16

// UnmarshalJSON decodes the hexadecimal form of the code units.
func (u *CodeUnits) UnmarshalJSON(data []byte) error {
	numbers, err := decodeHex(data, 4)
	if err != nil {
		return err
	}
	*u = numbers
	return nil
}

// decodeHex decodes a JSON string of hexadecimal numbers separated by single
// spaces. Each number has the given count of uppercase digits.
func decodeHex(data []byte, digits int) ([]uint16, error) {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("cannot decode the hexadecimal numbers: %w", err)
	}
	fields := strings.Split(s, " ")
	numbers := make([]uint16, len(fields))
	for i, field := range fields {
		n, err := strconv.ParseUint(field, 16, 16)
		if err != nil || len(field) != digits || field != strings.ToUpper(field) {
			return nil, fmt.Errorf("%q is not a number of %d uppercase hexadecimal digits", field, digits)
		}
		numbers[i] = uint16(n)
	}
	return numbers, nil
}

// Load reads every test file in [Testdata].
//
// Load fails when a file is not a test file, when a file has a property that
// this package does not define, or when the content of a file is inconsistent.
// A runner therefore cannot silently skip part of the data.
func Load() ([]File, error) {
	var files []File
	walk := func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		f, err := loadFile(path)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		files = append(files, f)
		return nil
	}
	if err := fs.WalkDir(Testdata, "testdata", walk); err != nil {
		return nil, err //nolint:wrapcheck // The error already names the path.
	}
	if len(files) == 0 {
		return nil, errors.New("testdata contains no test files")
	}
	return files, nil
}

func loadFile(path string) (File, error) {
	suite, ok := strings.CutSuffix(strings.TrimPrefix(path, "testdata/"), ".json")
	if !ok {
		return File{}, errors.New("not a .json file")
	}
	data, err := Testdata.ReadFile(path)
	if err != nil {
		return File{}, fmt.Errorf("cannot read the file: %w", err)
	}
	var f File
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return File{}, fmt.Errorf("cannot decode the file: %w", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return File{}, errors.New("unexpected data after the top-level value")
	}
	if f.Suite != suite {
		return File{}, fmt.Errorf("suite is %q, want %q to match the path", f.Suite, suite)
	}
	if len(f.Tests) == 0 {
		return File{}, errors.New("file has no tests")
	}
	seen := make(map[string]bool)
	for i, t := range f.Tests {
		if t.Name == "" {
			return File{}, fmt.Errorf("test %d has no name", i)
		}
		if seen[t.Name] {
			return File{}, fmt.Errorf("test name %q appears more than once", t.Name)
		}
		seen[t.Name] = true
		if err := checkTest(t); err != nil {
			return File{}, err
		}
	}
	return f, nil
}

// checkTest reports an error when t breaks a rule of the file format that
// decoding does not check.
func checkTest(t Test) error {
	inputs := 0
	for _, set := range []bool{
		t.Filter != nil,
		t.FilterUTF8 != nil,
		t.FilterUTF16 != nil,
	} {
		if set {
			inputs++
		}
	}
	switch {
	case len(t.Rules) == 0:
		return fmt.Errorf("test %q cites no rules", t.Name)
	case inputs != 1:
		return fmt.Errorf("test %q must set exactly one of filter, filterUtf8, and filterUtf16", t.Name)
	case t.FilterUTF8 != nil && utf8.Valid(t.FilterUTF8):
		return fmt.Errorf("test %q must move its valid UTF-8 to filter", t.Name)
	case t.FilterUTF16 != nil && wellFormed(t.FilterUTF16):
		return fmt.Errorf("test %q must move its valid UTF-16 to filter", t.Name)
	case badLimit(t.LengthLimit) || badLimit(t.DepthLimit):
		return fmt.Errorf("test %q must set each limit to at least 1", t.Name)
	case (t.Tree == nil) == (t.Error == nil):
		return fmt.Errorf("test %q must set exactly one of tree and error", t.Name)
	case t.Canonical != nil && t.Tree == nil:
		return fmt.Errorf("test %q must set tree when it sets canonical", t.Name)
	case t.Filter == nil && t.Error == nil:
		return fmt.Errorf("test %q must set error, because CHAR-1 rejects its filter", t.Name)
	}
	return nil
}

// badLimit reports whether a test sets a limit below 1.
func badLimit(limit *int) bool {
	return limit != nil && *limit < 1
}

// wellFormed reports whether u is valid UTF-16, in which every surrogate is
// part of a pair.
func wellFormed(u CodeUnits) bool {
	return slices.Equal(utf16.Encode(utf16.Decode(u)), []uint16(u))
}
