// Copyright 2026 Taisei Kon
// SPDX-License-Identifier: Apache-2.0

package filter

import "fmt"

// The codes of a [SyntaxError]. ERROR-1 in docs/spec.md defines each code and
// its span.
const (
	// CodeFilterTooLong means that the filter is longer than the length limit.
	// The span is from the limit to the end of the filter.
	CodeFilterTooLong = "FILTER_TOO_LONG"
	// CodeInvalidEncoding means that the filter is not valid UTF-8. The span is
	// the first byte that is not part of a valid UTF-8 sequence.
	CodeInvalidEncoding = "INVALID_ENCODING"
	// CodeInvalidCharacter means that a character cannot appear at its place,
	// such as a control character or a "!" that no "=" follows. The span is the
	// character.
	CodeInvalidCharacter = "INVALID_CHARACTER"
	// CodeUnterminatedString means that a STRING has no closing quote. The span
	// is from the opening quote to the end of the filter.
	CodeUnterminatedString = "UNTERMINATED_STRING"
	// CodeInvalidEscape means that a STRING has an escape that the specification
	// does not list. The span is the escape, or for \u, the part of it up to the
	// first character that is not a hexadecimal digit.
	CodeInvalidEscape = "INVALID_ESCAPE"
	// CodeUnexpectedToken means that the grammar does not allow a token at its
	// place. The span is the token.
	CodeUnexpectedToken = "UNEXPECTED_TOKEN"
	// CodeUnexpectedEnd means that the filter ends where the grammar needs more.
	// The span is empty and at the end of the filter.
	CodeUnexpectedEnd = "UNEXPECTED_END"
	// CodeNestingTooDeep means that parentheses nest deeper than the depth limit.
	// The span is the first "(" that is too deep.
	CodeNestingTooDeep = "NESTING_TOO_DEEP"
)

// SyntaxError describes why [Parse] rejected a filter.
type SyntaxError struct {
	// Code is a stable, machine-readable identifier for the kind of error, such
	// as [CodeUnexpectedToken].
	Code string
	// Start is the byte offset in the source at which the span of the error
	// starts.
	Start int
	// End is the byte offset in the source at which the span of the error ends.
	// The span is empty when End equals Start.
	End int
	// Message describes the error for a person. Its wording can change between
	// releases.
	Message string
}

// Error returns the code of e, the start of its span, and its message.
func (e *SyntaxError) Error() string {
	return fmt.Sprintf("%s at offset %d: %s", e.Code, e.Start, e.Message)
}
