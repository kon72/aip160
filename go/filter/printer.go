// Copyright 2026 Taisei Kon
// SPDX-License-Identifier: Apache-2.0

package filter

import (
	"fmt"
	"strings"
)

// The binding levels of the kinds of node, from the loosest to the tightest. A
// place in the tree holds a node of its level or a tighter one without a group.
const (
	levelAnd = iota
	levelSequence
	levelOr
	levelNot
	levelRestriction
	// levelValue is the level of a member, a call, a TEXT, and a STRING.
	levelValue
)

// hexDigits holds the digits of a \u escape.
const hexDigits = "0123456789abcdef"

// Format returns the canonical form of f, as the specification in docs/spec.md
// of the repository defines it. The canonical form of a filter that [Parse]
// returns is a filter with the same tree, apart from the offsets, such as
// "package = com.google" for "package=com.google". It can be longer than the
// source, so a parse of it can need a higher [LengthLimit].
//
// Format writes any tree, also one that Parse cannot return, such as a [*Text]
// whose value has a space. A parse of the result can then fail or return
// another tree. Format panics if a node of the tree is nil, except the
// expression of the empty filter.
//
// Format writes the value of a *Text as is, and it quotes the value of a
// [*String]. A program that builds a tree must therefore put arbitrary text,
// such as user input, in a *String.
func Format(f *Filter) string {
	if f.Expression == nil {
		return ""
	}
	var b strings.Builder
	format(&b, f.Expression, levelAnd)
	return b.String()
}

// format writes the canonical form of n to b. It puts n in a group when n binds
// less tightly than its place allows.
func format(b *strings.Builder, n Node, place int) {
	if level(n) < place {
		b.WriteByte('(')
		format(b, n, levelAnd)
		b.WriteByte(')')
		return
	}
	switch n := n.(type) {
	case *And:
		formatList(b, n.Operands, " AND ", levelSequence)
	case *Sequence:
		formatList(b, n.Operands, " ", levelOr)
	case *Or:
		formatList(b, n.Operands, " OR ", levelNot)
	case *Not:
		if n.Operator == "-" {
			b.WriteByte('-')
		} else {
			b.WriteString("NOT ")
		}
		format(b, n.Operand, levelRestriction)
	case *Restriction:
		format(b, n.Comparable, levelValue)
		if n.Comparator == ":" {
			b.WriteString(n.Comparator)
		} else {
			b.WriteByte(' ')
			b.WriteString(n.Comparator)
			b.WriteByte(' ')
		}
		format(b, n.Argument, levelValue)
	case *Member:
		format(b, n.Value, levelValue)
		for _, field := range n.Fields {
			b.WriteByte('.')
			format(b, field, levelValue)
		}
	case *Call:
		b.WriteString(n.Name)
		b.WriteByte('(')
		formatList(b, n.Arguments, ", ", levelValue)
		b.WriteByte(')')
	case *Text:
		b.WriteString(n.Value)
	case *String:
		quote(b, n.Value)
	default:
		panic(fmt.Sprintf("filter: Format: unexpected node %T", n))
	}
}

// formatList writes the canonical form of each node to b, with sep between two
// nodes.
func formatList(b *strings.Builder, nodes []Node, sep string, place int) {
	for i, n := range nodes {
		if i > 0 {
			b.WriteString(sep)
		}
		format(b, n, place)
	}
}

// level returns the binding level of n.
func level(n Node) int {
	switch n.(type) {
	case *And:
		return levelAnd
	case *Sequence:
		return levelSequence
	case *Or:
		return levelOr
	case *Not:
		return levelNot
	case *Restriction:
		return levelRestriction
	}
	return levelValue
}

// quote writes s to b as a STRING in double quotes. A quote, a backslash, and a
// control character in s become escapes.
func quote(b *strings.Builder, s string) {
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"', '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if !isControl(r) {
				b.WriteRune(r)
				continue
			}
			// A control character is at most U+009F, so its escape is "u00" and two
			// digits.
			b.WriteByte('\\')
			b.WriteString("u00")
			b.WriteByte(hexDigits[r>>4])
			b.WriteByte(hexDigits[r&0xF])
		}
	}
	b.WriteByte('"')
}
