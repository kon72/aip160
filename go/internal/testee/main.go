// Copyright 2026 Taisei Kon
// SPDX-License-Identifier: Apache-2.0

// The testee command parses filters for the differential test.
//
// It reads one JSON object from each line of standard input and writes one JSON
// object to standard output for it. A request holds a filter, and it can hold
// the limits of the parse. A response holds the tree and the canonical form of
// a valid filter, or the syntax error of an invalid filter.
//
// For example, the command reads the following requests:
//
//	{"filter": ""}
//	{"filter": "a)"}
//	{"filter": "a.b.c", "lengthLimit": 3}
//
// It writes the following responses:
//
//	{"tree": {"kind": "filter"}, "canonical": ""}
//	{"error": {"code": "UNEXPECTED_TOKEN", "start": 1, "end": 2}}
//	{"error": {"code": "FILTER_TOO_LONG", "start": 3, "end": 5}}
//
// Positions count Unicode code points. README.md in the conformance directory
// documents the protocol.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/kon72/aip160/go/filter"
	"github.com/kon72/aip160/go/internal/tree"
)

type request struct {
	Filter      *string `json:"filter"`
	LengthLimit *int    `json:"lengthLimit"`
	DepthLimit  *int    `json:"depthLimit"`
}

// options returns the parse options that set the limits of r. It fails when r
// sets a limit below 1.
func (r request) options() ([]filter.ParseOption, error) {
	var opts []filter.ParseOption
	if r.LengthLimit != nil {
		if *r.LengthLimit < 1 {
			return nil, errors.New("lengthLimit is below 1")
		}
		opts = append(opts, filter.LengthLimit(*r.LengthLimit))
	}
	if r.DepthLimit != nil {
		if *r.DepthLimit < 1 {
			return nil, errors.New("depthLimit is below 1")
		}
		opts = append(opts, filter.DepthLimit(*r.DepthLimit))
	}
	return opts, nil
}

type response struct {
	Tree      map[string]any `json:"tree,omitempty"`
	Canonical *string        `json:"canonical,omitempty"`
	Error     *responseError `json:"error,omitempty"`
}

type responseError struct {
	Code  string `json:"code"`
	Start int    `json:"start"`
	End   int    `json:"end"`
}

func main() {
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "testee:", err)
		os.Exit(1)
	}
}

// run answers every request in r and writes the responses to w.
func run(r io.Reader, w io.Writer) error {
	out := bufio.NewWriter(w)
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	enc := json.NewEncoder(out)
	enc.SetEscapeHTML(false)
	for n := 1; ; n++ {
		var req request
		if err := dec.Decode(&req); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return fmt.Errorf("request %d: %w", n, err)
		}
		if req.Filter == nil {
			return fmt.Errorf("request %d has no filter", n)
		}
		opts, err := req.options()
		if err != nil {
			return fmt.Errorf("request %d: %w", n, err)
		}
		resp, err := respond(*req.Filter, opts)
		if err != nil {
			return fmt.Errorf("request %d: %w", n, err)
		}
		if err := enc.Encode(resp); err != nil {
			return fmt.Errorf("response %d: %w", n, err)
		}
	}
	if err := out.Flush(); err != nil {
		return fmt.Errorf("cannot write the responses: %w", err)
	}
	return nil
}

// respond parses src with opts and describes the result.
func respond(src string, opts []filter.ParseOption) (response, error) {
	f, err := filter.Parse(src, opts...)
	if err == nil {
		canonical := filter.Format(f)
		return response{Tree: tree.Encode(f, src), Canonical: &canonical}, nil
	}
	var syntaxErr *filter.SyntaxError
	if !errors.As(err, &syntaxErr) {
		return response{}, fmt.Errorf("filter.Parse returned a %T: %w", err, err)
	}
	// The API reports byte offsets, and the protocol counts code points.
	start, end, err := tree.Span(syntaxErr, src)
	if err != nil {
		return response{}, fmt.Errorf("filter.Parse reported %w", err)
	}
	return response{Error: &responseError{Code: syntaxErr.Code, Start: start, End: end}}, nil
}
