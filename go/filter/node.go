// Copyright 2026 Taisei Kon
// SPDX-License-Identifier: Apache-2.0

package filter

// Node is a node of the tree below the root: an [*And], [*Sequence], [*Or],
// [*Not], [*Restriction], [*Member], [*Call], [*Text], or [*String].
//
// Each node has the fields Start and End, the byte offsets in the source at
// which the node starts and ends. A node covers its first token, its last
// token, and everything between them. The parentheses of a group among its
// operands are inside the node, and the parentheses of a group around the node
// are outside it.
type Node interface {
	// Span returns the byte offsets in the source at which the node starts and
	// ends.
	Span() (start, end int)

	node()
}

// And is two or more operands joined by AND, such as a b AND c AND d.
type And struct {
	// Operands holds the nodes of the operands.
	Operands []Node
	// Start and End are the byte offsets of the node in the source.
	Start, End int
}

// Sequence is two or more operands with whitespace between them, such as
// New York Giants OR Yankees.
type Sequence struct {
	// Operands holds the nodes of the operands.
	Operands []Node
	// Start and End are the byte offsets of the node in the source.
	Start, End int
}

// Or is two or more operands joined by OR, such as a < 10 OR a >= 100.
type Or struct {
	// Operands holds the nodes of the operands.
	Operands []Node
	// Start and End are the byte offsets of the node in the source.
	Start, End int
}

// Not is a negation, such as NOT (a OR b) or -file:".java".
type Not struct {
	// Operator is "NOT" or "-".
	Operator string
	// Operand is the node of the negated operand.
	Operand Node
	// Start and End are the byte offsets of the node in the source.
	Start, End int
}

// Restriction is a comparison, such as msg != 'hello'.
type Restriction struct {
	// Comparable is a [*Text], [*String], [*Member], or [*Call].
	Comparable Node
	// Comparator is "<=", "<", ">=", ">", "!=", "=", or ":".
	Comparator string
	// Argument is the node of the argument.
	Argument Node
	// Start and End are the byte offsets of the node in the source.
	Start, End int
}

// Member is a value and one or more fields joined by dots, such as
// expr.type_map.1.type.
type Member struct {
	// Value is a [*Text] or [*String].
	Value Node
	// Fields holds one or more [*Text] or [*String] nodes. A keyword that is a
	// field is a [*Text].
	Fields []Node
	// Start and End are the byte offsets of the node in the source.
	Start, End int
}

// Call is a function call, such as math.mem('30mb').
type Call struct {
	// Name is the function name, with its parts joined by ".", such as
	// "math.mem".
	Name string
	// Arguments holds the nodes of the arguments. It is empty when the call has
	// no arguments.
	Arguments []Node
	// Start and End are the byte offsets of the node in the source.
	Start, End int
}

// Text is a TEXT, such as a field name or a number.
type Text struct {
	// Value is the characters of the TEXT.
	Value string
	// Start and End are the byte offsets of the node in the source.
	Start, End int
}

// String is a STRING, a quoted value such as 'hello'.
type String struct {
	// Value is the value of the STRING, with each escape replaced by its
	// character.
	Value string
	// Start and End are the byte offsets of the node in the source, which include
	// the quotes.
	Start, End int
}

// Span returns the byte offsets of n in the source.
func (n *And) Span() (int, int) { return n.Start, n.End }

// Span returns the byte offsets of n in the source.
func (n *Sequence) Span() (int, int) { return n.Start, n.End }

// Span returns the byte offsets of n in the source.
func (n *Or) Span() (int, int) { return n.Start, n.End }

// Span returns the byte offsets of n in the source.
func (n *Not) Span() (int, int) { return n.Start, n.End }

// Span returns the byte offsets of n in the source.
func (n *Restriction) Span() (int, int) { return n.Start, n.End }

// Span returns the byte offsets of n in the source.
func (n *Member) Span() (int, int) { return n.Start, n.End }

// Span returns the byte offsets of n in the source.
func (n *Call) Span() (int, int) { return n.Start, n.End }

// Span returns the byte offsets of n in the source.
func (n *Text) Span() (int, int) { return n.Start, n.End }

// Span returns the byte offsets of n in the source.
func (n *String) Span() (int, int) { return n.Start, n.End }

func (*And) node()         {}
func (*Sequence) node()    {}
func (*Or) node()          {}
func (*Not) node()         {}
func (*Restriction) node() {}
func (*Member) node()      {}
func (*Call) node()        {}
func (*Text) node()        {}
func (*String) node()      {}
