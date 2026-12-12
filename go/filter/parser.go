// Copyright 2026 Taisei Kon
// SPDX-License-Identifier: Apache-2.0

package filter

import (
	"fmt"
	"strings"
)

// parser is a recursive-descent parser over the tokens of a filter. It has a
// method for each production of the grammar.
type parser struct {
	tokens []token
	// next is the index of the next token to read.
	next int
	// depth is the number of open parentheses.
	depth      int
	depthLimit int
}

// operand is a parsed operand: its node and the byte offsets of its text in the
// source. For a group, the text includes the parentheses, and the node keeps
// the offsets of the expression inside them.
type operand struct {
	node       Node
	start, end int
}

// at returns the token at an index, or the end token for an index past the end.
func (p *parser) at(i int) token {
	if i < len(p.tokens) {
		return p.tokens[i]
	}
	return p.tokens[len(p.tokens)-1]
}

// peek returns the token k places after the next token.
func (p *parser) peek(k int) token {
	return p.at(p.next + k)
}

// isKeyword reports whether the token k places after the next token is the
// keyword word.
func (p *parser) isKeyword(k int, word string) bool {
	t := p.peek(k)
	return t.kind == tokenKeyword && t.value == word
}

// skipWhitespace skips the next token if it is whitespace.
func (p *parser) skipWhitespace() {
	if p.peek(0).kind == tokenWhitespace {
		p.next++
	}
}

// filter parses a whole filter.
func (p *parser) filter() (*Filter, error) {
	p.skipWhitespace()
	if p.peek(0).kind == tokenEnd {
		return &Filter{}, nil
	}
	e, err := p.expression()
	if err != nil {
		return nil, err
	}
	p.skipWhitespace()
	if t := p.peek(0); t.kind != tokenEnd {
		return nil, unexpected(t)
	}
	return &Filter{Expression: e.node}, nil
}

// expression parses sequences joined by AND.
func (p *parser) expression() (operand, error) {
	first, err := p.sequence()
	if err != nil {
		return operand{}, err
	}
	operands := []operand{first}
	for p.peek(0).kind == tokenWhitespace && p.isKeyword(1, keywordAnd) && p.peek(2).kind == tokenWhitespace {
		p.next += 3
		o, err := p.sequence()
		if err != nil {
			return operand{}, err
		}
		operands = append(operands, o)
	}
	return join(operands, func(nodes []Node, start, end int) Node {
		return &And{Operands: nodes, Start: start, End: end}
	}), nil
}

// sequence parses factors with whitespace between them.
func (p *parser) sequence() (operand, error) {
	first, err := p.factor()
	if err != nil {
		return operand{}, err
	}
	operands := []operand{first}
	for p.peek(0).kind == tokenWhitespace && p.startsFactor(1) {
		p.next++
		o, err := p.factor()
		if err != nil {
			return operand{}, err
		}
		operands = append(operands, o)
	}
	return join(operands, func(nodes []Node, start, end int) Node {
		return &Sequence{Operands: nodes, Start: start, End: end}
	}), nil
}

// startsFactor reports whether the token k places after the next token can
// start a factor of a sequence. Before whitespace, AND joins sequences and OR
// joins terms instead.
func (p *parser) startsFactor(k int) bool {
	switch t := p.peek(k); t.kind {
	case tokenEnd, tokenRightParen, tokenComma:
		return false
	case tokenKeyword:
		return t.value == keywordNot || p.peek(k+1).kind != tokenWhitespace
	case tokenWhitespace, tokenLeftParen, tokenDot, tokenComparator, tokenMinus, tokenString, tokenText:
		return true
	default:
		panic(fmt.Sprintf("filter: unknown token kind %d", t.kind))
	}
}

// factor parses terms joined by OR.
func (p *parser) factor() (operand, error) {
	first, err := p.term()
	if err != nil {
		return operand{}, err
	}
	operands := []operand{first}
	for p.peek(0).kind == tokenWhitespace && p.isKeyword(1, keywordOr) && p.peek(2).kind == tokenWhitespace {
		p.next += 3
		o, err := p.term()
		if err != nil {
			return operand{}, err
		}
		operands = append(operands, o)
	}
	return join(operands, func(nodes []Node, start, end int) Node {
		return &Or{Operands: nodes, Start: start, End: end}
	}), nil
}

// term parses a simple expression and an optional negation before it.
func (p *parser) term() (operand, error) {
	t := p.peek(0)
	var operator string
	switch {
	case p.isKeyword(0, keywordNot) && p.peek(1).kind == tokenWhitespace:
		operator = keywordNot
		p.next += 2
	case t.kind == tokenMinus:
		operator = "-"
		p.next++
	default:
		return p.simple()
	}
	o, err := p.simple()
	if err != nil {
		return operand{}, err
	}
	n := &Not{Operator: operator, Operand: o.node, Start: t.start, End: o.end}
	return operand{n, t.start, o.end}, nil
}

// simple parses a restriction or a group.
func (p *parser) simple() (operand, error) {
	if p.peek(0).kind == tokenLeftParen {
		return p.group()
	}
	return p.restriction()
}

// open reads the "(" of a group or a call and counts it toward the depth limit.
func (p *parser) open() error {
	t := p.peek(0)
	p.depth++
	if p.depth > p.depthLimit {
		return &SyntaxError{
			Code:    CodeNestingTooDeep,
			Start:   t.start,
			End:     t.end,
			Message: fmt.Sprintf("parentheses nest deeper than the limit of %d", p.depthLimit),
		}
	}
	p.next++
	return nil
}

// group parses an expression in parentheses.
func (p *parser) group() (operand, error) {
	start := p.peek(0).start
	if err := p.open(); err != nil {
		return operand{}, err
	}
	p.skipWhitespace()
	e, err := p.expression()
	if err != nil {
		return operand{}, err
	}
	p.skipWhitespace()
	t := p.peek(0)
	if t.kind != tokenRightParen {
		return operand{}, unexpected(t)
	}
	p.next++
	p.depth--
	return operand{e.node, start, t.end}, nil
}

// restriction parses a comparable and an optional comparator and argument after
// it.
func (p *parser) restriction() (operand, error) {
	left, err := p.comparable(p.peek(0), p.next+1)
	if err != nil {
		return operand{}, err
	}
	k := 0
	if p.peek(0).kind == tokenWhitespace {
		k = 1
	}
	comparator := p.peek(k)
	if comparator.kind != tokenComparator {
		return left, nil
	}
	p.next += k + 1
	p.skipWhitespace()
	right, err := p.argument()
	if err != nil {
		return operand{}, err
	}
	n := &Restriction{
		Comparable: left.node,
		Comparator: comparator.value,
		Argument:   right.node,
		Start:      left.start,
		End:        right.end,
	}
	return operand{n, left.start, right.end}, nil
}

// argument parses the argument of a restriction or a call. A "-" that a digit
// follows directly starts a TEXT there, such as -30.
func (p *parser) argument() (operand, error) {
	t := p.peek(0)
	switch t.kind {
	case tokenLeftParen:
		return p.group()
	case tokenMinus:
		next := p.peek(1)
		if next.kind != tokenText || !isDigit(next.value[0]) {
			return operand{}, &SyntaxError{
				Code:    CodeUnexpectedToken,
				Start:   t.start,
				End:     t.end,
				Message: `a "-" in an argument must be followed by a digit`,
			}
		}
		merged := token{tokenText, "-" + next.value, t.start, next.end}
		return p.comparable(merged, p.next+2)
	case tokenString, tokenText, tokenKeyword:
		return p.comparable(t, p.next+1)
	case tokenEnd, tokenWhitespace, tokenRightParen, tokenComma, tokenDot, tokenComparator:
		return operand{}, unexpected(t)
	default:
		panic(fmt.Sprintf("filter: unknown token kind %d", t.kind))
	}
}

// comparable parses a member, a value, or a call. The token first starts it,
// and the index after is the index of the token after first.
//
// The parts joined by dots come first. When "(" follows them directly, they are
// the name of a call, and otherwise they are a member or a value.
func (p *parser) comparable(first token, after int) (operand, error) {
	if !isPart(first.kind) {
		return operand{}, unexpected(first)
	}
	parts := []token{first}
	i := after
	for p.at(i).kind == tokenDot && isPart(p.at(i+1).kind) {
		parts = append(parts, p.at(i+1))
		i += 2
	}
	if p.at(i).kind == tokenLeftParen {
		p.next = i
		return p.call(parts)
	}
	if first.kind == tokenKeyword {
		return operand{}, unexpected(first)
	}
	if p.at(i).kind == tokenDot {
		return operand{}, unexpected(p.at(i + 1))
	}
	p.next = i
	value := valueNode(first)
	if len(parts) == 1 {
		return operand{value, first.start, first.end}, nil
	}
	fields := make([]Node, len(parts)-1)
	for j, part := range parts[1:] {
		fields[j] = valueNode(part)
	}
	end := parts[len(parts)-1].end
	n := &Member{Value: value, Fields: fields, Start: first.start, End: end}
	return operand{n, first.start, end}, nil
}

// call parses the arguments of a call whose name has the given parts. The next
// token is the "(" after the name.
func (p *parser) call(parts []token) (operand, error) {
	names := make([]string, len(parts))
	for i, part := range parts {
		if part.kind == tokenString {
			return operand{}, unexpected(part)
		}
		names[i] = part.value
	}
	if err := p.open(); err != nil {
		return operand{}, err
	}
	var args []Node
	p.skipWhitespace()
	if p.peek(0).kind != tokenRightParen {
		for {
			arg, err := p.argument()
			if err != nil {
				return operand{}, err
			}
			args = append(args, arg.node)
			p.skipWhitespace()
			t := p.peek(0)
			if t.kind == tokenRightParen {
				break
			}
			if t.kind != tokenComma {
				return operand{}, unexpected(t)
			}
			p.next++
			p.skipWhitespace()
		}
	}
	start, end := parts[0].start, p.peek(0).end
	p.next++
	p.depth--
	n := &Call{
		Name:      strings.Join(names, "."),
		Arguments: args,
		Start:     start,
		End:       end,
	}
	return operand{n, start, end}, nil
}

// join returns the only operand, or an operand whose node newNode makes from
// the nodes of the operands.
func join(operands []operand, newNode func(nodes []Node, start, end int) Node) operand {
	if len(operands) == 1 {
		return operands[0]
	}
	nodes := make([]Node, len(operands))
	for i, o := range operands {
		nodes[i] = o.node
	}
	start, end := operands[0].start, operands[len(operands)-1].end
	return operand{newNode(nodes, start, end), start, end}
}

// valueNode returns the node of a TEXT, a STRING, or a keyword.
func valueNode(t token) Node { //nolint:ireturn // The node is a *Text or a *String.
	if t.kind == tokenString {
		return &String{Value: t.value, Start: t.start, End: t.end}
	}
	return &Text{Value: t.value, Start: t.start, End: t.end}
}

// isPart reports whether a token of the given kind can be a part of a member or
// of a function name.
func isPart(kind tokenKind) bool {
	return kind == tokenText || kind == tokenString || kind == tokenKeyword
}

// isDigit reports whether c is an ASCII digit.
func isDigit(c byte) bool {
	return '0' <= c && c <= '9'
}

// unexpected returns the error for a token that the grammar does not allow at
// its place.
func unexpected(t token) error {
	var what string
	switch t.kind {
	case tokenEnd:
		return &SyntaxError{
			Code:    CodeUnexpectedEnd,
			Start:   t.start,
			End:     t.end,
			Message: "unexpected end of the filter",
		}
	case tokenWhitespace:
		what = "whitespace"
	case tokenString:
		what = "string"
	case tokenText:
		what = "text"
	case tokenKeyword:
		what = "keyword " + t.value
	case tokenLeftParen, tokenRightParen, tokenComma, tokenDot, tokenComparator, tokenMinus:
		what = fmt.Sprintf("%q", t.value)
	}
	return &SyntaxError{
		Code:    CodeUnexpectedToken,
		Start:   t.start,
		End:     t.end,
		Message: "unexpected " + what,
	}
}
