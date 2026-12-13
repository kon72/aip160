// Copyright 2026 Taisei Kon
// SPDX-License-Identifier: Apache-2.0

// Package filter parses and formats AIP-160 filter expressions.
//
// [Parse] follows the [specification] in docs/spec.md of the repository, which
// decides what AIP-160 leaves open. It returns a tree of [Node] values, and
// each node records its byte offsets in the source. [Format] writes the
// canonical form of a tree, which the specification also defines.
//
// For the definition of the filtering language, see [AIP-160].
//
// [AIP-160]: https://google.aip.dev/160
// [specification]: https://github.com/kon72/aip160/blob/main/docs/spec.md
package filter

import (
	"fmt"
	"unicode/utf8"
)

// The default limits of [Parse].
const (
	defaultLengthLimit = 100_000
	defaultDepthLimit  = 250
)

// Filter is the root of a parsed filter expression.
type Filter struct {
	// Expression is the node of the expression, or nil for the empty filter.
	Expression Node
}

// ParseOption changes a limit of [Parse].
type ParseOption func(*parseOptions)

// parseOptions holds the limits of a parse.
type parseOptions struct {
	lengthLimit int
	depthLimit  int
}

// LengthLimit returns an option that sets the maximum length of a filter to n
// runes, in place of the default of 100,000. Each byte outside a valid UTF-8
// sequence counts as one rune.
//
// LengthLimit panics if n is less than 1.
func LengthLimit(n int) ParseOption {
	if n < 1 {
		panic(fmt.Sprintf("filter: LengthLimit(%d): the limit is less than 1", n))
	}
	return func(o *parseOptions) { o.lengthLimit = n }
}

// DepthLimit returns an option that sets the maximum depth of nested
// parentheses in a filter to n, in place of the default of 250. The parentheses
// of groups and of calls both count.
//
// Parse needs stack space for each level of nesting. A limit much higher than
// the default lets a long filter exhaust the stack, which ends the program.
//
// DepthLimit panics if n is less than 1.
func DepthLimit(n int) ParseOption {
	if n < 1 {
		panic(fmt.Sprintf("filter: DepthLimit(%d): the limit is less than 1", n))
	}
	return func(o *parseOptions) { o.depthLimit = n }
}

// Parse parses an AIP-160 filter expression. The options change the limits of
// the parse.
//
// If src is not a valid filter, the returned error is a [*SyntaxError].
func Parse(src string, opts ...ParseOption) (*Filter, error) {
	limits := parseOptions{
		lengthLimit: defaultLengthLimit,
		depthLimit:  defaultDepthLimit,
	}
	for _, opt := range opts {
		opt(&limits)
	}
	if err := checkLength(src, limits.lengthLimit); err != nil {
		return nil, err
	}
	tokens, err := lex(src)
	if err != nil {
		return nil, err
	}
	p := parser{tokens: tokens, depthLimit: limits.depthLimit}
	return p.filter()
}

// checkLength returns an error if src is longer than limit runes.
func checkLength(src string, limit int) error {
	// A rune has at least one byte.
	if len(src) <= limit {
		return nil
	}
	i := 0
	for range limit {
		_, size := utf8.DecodeRuneInString(src[i:])
		i += size
	}
	if i == len(src) {
		return nil
	}
	return &SyntaxError{
		Code:    CodeFilterTooLong,
		Start:   i,
		End:     len(src),
		Message: fmt.Sprintf("the filter is longer than the limit of %d characters", limit),
	}
}
