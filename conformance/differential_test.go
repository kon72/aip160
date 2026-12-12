// Copyright 2026 Taisei Kon
// SPDX-License-Identifier: Apache-2.0

package conformance_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/google/go-cmp/cmp"
	"github.com/kon72/aip160/conformance"
)

// Bazel sets these variables for the differential test. Each one holds
// space-separated paths relative to the runfiles directory.
const (
	// testeesEnv names the testee programs to compare.
	testeesEnv = "AIP160_TESTEES"
	// fuzzCorpusEnv names the Go fuzz corpus files to replay.
	fuzzCorpusEnv = "AIP160_FUZZ_CORPUS"
)

// request is a request of the testee protocol: a filter and the limits of its
// parse. A limit of zero is the default limit, which the request leaves out.
type request struct {
	Filter      string `json:"filter"`
	LengthLimit int    `json:"lengthLimit,omitempty"`
	DepthLimit  int    `json:"depthLimit,omitempty"`
}

// TestDifferential sends the same requests to every testee program and compares
// the answers. The requests hold the filters and the limits of the conformance
// tests and the filters of the committed fuzz corpus.
//
// Only Bazel builds the testee programs, so the test skips itself under
// `go test`.
func TestDifferential(t *testing.T) {
	t.Parallel()
	testees := strings.Fields(os.Getenv(testeesEnv))
	if len(testees) == 0 {
		t.Skipf(
			"%s is not set; run `bazel test //conformance:conformance_test`",
			testeesEnv,
		)
	}
	if len(testees) < 2 {
		t.Fatalf("%s names %d testee, want at least 2", testeesEnv, len(testees))
	}
	requests := collectRequests(t)
	var input bytes.Buffer
	enc := json.NewEncoder(&input)
	enc.SetEscapeHTML(false)
	for _, req := range requests {
		if err := enc.Encode(req); err != nil {
			t.Fatalf("cannot encode the request %+v: %v", req, err)
		}
	}
	// JSON escapes a line feed in a string, so each request is one line.
	lines := strings.Split(strings.TrimSuffix(input.String(), "\n"), "\n")

	want := runTestee(t, testees[0], input.Bytes(), len(requests))
	for _, testee := range testees[1:] {
		got := runTestee(t, testee, input.Bytes(), len(requests))
		for i, line := range lines {
			if diff := cmp.Diff(want[i], got[i]); diff != "" {
				t.Errorf("testees disagree on the request %s (-%s +%s):\n%s", line, testees[0], testee, diff)
			}
		}
	}
}

// collectRequests returns the requests to send, without duplicates.
func collectRequests(t *testing.T) []request {
	t.Helper()
	var requests []request
	seen := make(map[request]bool)
	add := func(req request) {
		if !seen[req] {
			seen[req] = true
			requests = append(requests, req)
		}
	}

	files, err := conformance.Load()
	if err != nil {
		t.Fatalf("conformance.Load() failed: %v", err)
	}
	for _, file := range files {
		for _, tc := range file.Tests {
			// JSON cannot carry the filter of a test with filterUtf8 or filterUtf16
			// to both testees.
			if tc.Filter == nil {
				continue
			}
			req := request{Filter: *tc.Filter}
			if tc.LengthLimit != nil {
				req.LengthLimit = *tc.LengthLimit
			}
			if tc.DepthLimit != nil {
				req.DepthLimit = *tc.DepthLimit
			}
			add(req)
		}
	}
	for path := range strings.FieldsSeq(os.Getenv(fuzzCorpusEnv)) {
		f, err := readCorpusFile(runfile(t, path))
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		// A JSON string cannot hold invalid UTF-8, and neither can a JavaScript
		// string, so only the Go fuzz target covers such input.
		if !utf8.ValidString(f) {
			t.Logf("skipping %s, which is not valid UTF-8", path)
			continue
		}
		add(request{Filter: f})
	}
	return requests
}

// readCorpusFile returns the string argument in a Go fuzz corpus file.
func readCorpusFile(path string) (string, error) {
	data, err := os.ReadFile(path) // #nosec G304 -- Bazel names the corpus files.
	if err != nil {
		return "", fmt.Errorf("cannot read the file: %w", err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 2 || lines[0] != "go test fuzz v1" {
		return "", errors.New("not a corpus file with one argument")
	}
	quoted, ok := strings.CutPrefix(lines[1], "string(")
	if !ok {
		return "", errors.New("the argument is not a string")
	}
	quoted, ok = strings.CutSuffix(quoted, ")")
	if !ok {
		return "", errors.New("the argument has no closing parenthesis")
	}
	s, err := strconv.Unquote(quoted)
	if err != nil {
		return "", fmt.Errorf("cannot unquote the argument: %w", err)
	}
	return s, nil
}

// runTestee sends input to the testee program at the given runfiles path and
// returns its decoded responses.
func runTestee(t *testing.T, path string, input []byte, want int) []any {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), runfile(t, path)) // #nosec G204 -- Bazel names the testee programs.
	cmd.Stdin = bytes.NewReader(input)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("testee %s failed: %v\n%s", path, err, stderr.String())
	}
	var responses []any
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var resp any
		if err := dec.Decode(&resp); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			t.Fatalf("testee %s wrote invalid JSON: %v", path, err)
		}
		responses = append(responses, resp)
	}
	if len(responses) != want {
		t.Fatalf("testee %s wrote %d responses, want %d", path, len(responses), want)
	}
	return responses
}

// runfile returns the absolute path of a file in the runfiles directory.
func runfile(t *testing.T, path string) string {
	t.Helper()
	dir := os.Getenv("TEST_SRCDIR")
	if dir == "" {
		t.Fatalf("TEST_SRCDIR is not set, so %s cannot be found", path)
	}
	return filepath.Join(dir, path)
}
