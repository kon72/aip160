// Copyright 2026 Taisei Kon
// SPDX-License-Identifier: Apache-2.0

package filter_test

import (
	"errors"
	"fmt"

	"github.com/kon72/aip160/go/filter"
)

func ExampleParse() {
	src := "a < 10 OR a >= 100"
	f, err := filter.Parse(src)
	if err != nil {
		fmt.Println(err)
		return
	}
	or, ok := f.Expression.(*filter.Or)
	if !ok {
		fmt.Println("the expression is not an OR")
		return
	}
	for _, operand := range or.Operands {
		start, end := operand.Span()
		fmt.Printf("%q from %d to %d\n", src[start:end], start, end)
	}
	// Output:
	// "a < 10" from 0 to 6
	// "a >= 100" from 10 to 18
}

// The error of an invalid filter has a code and a span.
func ExampleParse_syntaxError() {
	_, err := filter.Parse(`a.b.c = "foo`)
	if syntaxErr, ok := errors.AsType[*filter.SyntaxError](err); ok {
		fmt.Println(syntaxErr.Code, syntaxErr.Start, syntaxErr.End)
	}
	// Output: UNTERMINATED_STRING 8 12
}

func ExampleFormat() {
	f, err := filter.Parse("package=com.google")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(filter.Format(f))
	// Output: package = com.google
}

// A program can also build a tree. Text from a user belongs in a String node,
// whose value Format quotes.
func ExampleFormat_tree() {
	f := &filter.Filter{
		Expression: &filter.Restriction{
			Comparable: &filter.Text{Value: "msg"},
			Comparator: "!=",
			Argument:   &filter.String{Value: "hello"},
		},
	}
	fmt.Println(filter.Format(f))
	// Output: msg != "hello"
}

func ExampleLengthLimit() {
	_, err := filter.Parse("a.b.c", filter.LengthLimit(3))
	if syntaxErr, ok := errors.AsType[*filter.SyntaxError](err); ok {
		fmt.Println(syntaxErr.Code, syntaxErr.Start, syntaxErr.End)
	}
	// Output: FILTER_TOO_LONG 3 5
}

// The parentheses of the group and of the call both count, so the call is at
// depth 2.
func ExampleDepthLimit() {
	src := "(msg.endsWith('world') AND retries < 10)"
	_, err := filter.Parse(src, filter.DepthLimit(1))
	if syntaxErr, ok := errors.AsType[*filter.SyntaxError](err); ok {
		fmt.Println(syntaxErr.Code, syntaxErr.Start, syntaxErr.End)
	}
	// Output: NESTING_TOO_DEEP 13 14
}

// A type switch distinguishes the kinds of nodes. This example prints an
// outline of a tree.
func ExampleNode() {
	f, err := filter.Parse("a b AND c AND d")
	if err != nil {
		fmt.Println(err)
		return
	}

	var outline func(n filter.Node, indent string)
	list := func(name string, nodes []filter.Node, indent string) {
		fmt.Println(indent + name)
		for _, n := range nodes {
			outline(n, indent+"  ")
		}
	}
	outline = func(n filter.Node, indent string) {
		switch n := n.(type) {
		case *filter.And:
			list("and", n.Operands, indent)
		case *filter.Sequence:
			list("sequence", n.Operands, indent)
		case *filter.Or:
			list("or", n.Operands, indent)
		case *filter.Not:
			list("not", []filter.Node{n.Operand}, indent)
		case *filter.Restriction:
			list("restriction "+n.Comparator, []filter.Node{n.Comparable, n.Argument}, indent)
		case *filter.Member:
			list("member", append([]filter.Node{n.Value}, n.Fields...), indent)
		case *filter.Call:
			list("call "+n.Name, n.Arguments, indent)
		case *filter.Text:
			fmt.Println(indent + "text " + n.Value)
		case *filter.String:
			fmt.Println(indent + "string " + n.Value)
		}
	}
	outline(f.Expression, "")
	// Output:
	// and
	//   sequence
	//     text a
	//     text b
	//   text c
	//   text d
}
