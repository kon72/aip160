// Copyright 2026 Taisei Kon
// SPDX-License-Identifier: Apache-2.0

package filter

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// tokenKind is the kind of a token.
type tokenKind int

const (
	tokenEnd tokenKind = iota
	tokenWhitespace
	tokenLeftParen
	tokenRightParen
	tokenComma
	tokenDot
	tokenComparator
	tokenMinus
	tokenString
	tokenText
	tokenKeyword
)

// The keywords of the filter language.
const (
	keywordAnd = "AND"
	keywordOr  = "OR"
	keywordNot = "NOT"
)

// token is a token of a filter. The lexer adds a token of kind tokenEnd after
// the last character.
type token struct {
	kind tokenKind
	// value is the comparator of a tokenComparator, the characters of a tokenText
	// or tokenKeyword, and the value of a tokenString.
	value string
	// start and end are the byte offsets of the token in the source.
	start, end int
}

// lex splits src into tokens. It returns the first error in the characters and
// the tokens of src, from left to right.
func lex(src string) ([]token, error) {
	var tokens []token
	add := func(kind tokenKind, value string, start, end int) {
		tokens = append(tokens, token{kind, value, start, end})
	}
	for i := 0; i < len(src); {
		start := i
		switch c := src[i]; c {
		case ' ', '\t', '\n', '\r':
			for i < len(src) && isWhitespace(src[i]) {
				i++
			}
			add(tokenWhitespace, "", start, i)
		case '(':
			i++
			add(tokenLeftParen, "(", start, i)
		case ')':
			i++
			add(tokenRightParen, ")", start, i)
		case ',':
			i++
			add(tokenComma, ",", start, i)
		case '.':
			i++
			add(tokenDot, ".", start, i)
		case '<', '>', '!':
			i++
			if i < len(src) && src[i] == '=' {
				i++
			} else if c == '!' {
				return nil, &SyntaxError{
					Code:    CodeInvalidCharacter,
					Start:   start,
					End:     i,
					Message: `"!" must be followed by "="`,
				}
			}
			add(tokenComparator, src[start:i], start, i)
		case '=', ':':
			i++
			add(tokenComparator, src[start:i], start, i)
		case '-':
			i++
			add(tokenMinus, "-", start, i)
		case '"', '\'':
			value, end, err := lexString(src, start)
			if err != nil {
				return nil, err
			}
			i = end
			add(tokenString, value, start, i)
		default:
			for i < len(src) && !isWhitespace(src[i]) && !isDelimiter(src[i]) {
				size, err := checkCharacter(src, i)
				if err != nil {
					return nil, err
				}
				i += size
			}
			value := src[start:i]
			kind := tokenText
			if value == keywordAnd || value == keywordOr || value == keywordNot {
				kind = tokenKeyword
			}
			add(kind, value, start, i)
		}
	}
	add(tokenEnd, "", len(src), len(src))
	return tokens, nil
}

// lexString returns the value of the STRING whose opening quote is at the byte
// offset start of src, and the offset after its closing quote.
func lexString(src string, start int) (string, int, error) {
	quote := src[start]
	var value strings.Builder
	for i := start + 1; ; {
		if i >= len(src) {
			return "", 0, unterminatedString(src, start)
		}
		switch c := src[i]; c {
		case quote:
			return value.String(), i + 1, nil
		case '\\':
			if i+1 >= len(src) {
				return "", 0, unterminatedString(src, start)
			}
			switch e := src[i+1]; e {
			case '\\', '"', '\'':
				value.WriteByte(e)
			case 'b':
				value.WriteByte('\b')
			case 'f':
				value.WriteByte('\f')
			case 'n':
				value.WriteByte('\n')
			case 'r':
				value.WriteByte('\r')
			case 't':
				value.WriteByte('\t')
			case 'u':
				r, err := lexUnicodeEscape(src, start, i)
				if err != nil {
					return "", 0, err
				}
				value.WriteRune(r)
				i += 6
				continue
			default:
				r, size, err := decodeRune(src, i+1)
				if err != nil {
					return "", 0, err
				}
				return "", 0, &SyntaxError{
					Code:    CodeInvalidEscape,
					Start:   i,
					End:     i + 1 + size,
					Message: fmt.Sprintf("a backslash followed by %q is not an escape", r),
				}
			}
			i += 2
		default:
			r, size, err := decodeRune(src, i)
			if err != nil {
				return "", 0, err
			}
			if isControl(r) {
				return "", 0, &SyntaxError{
					Code:    CodeInvalidCharacter,
					Start:   i,
					End:     i + size,
					Message: fmt.Sprintf("the control character %U cannot appear in a string; use an escape", r),
				}
			}
			value.WriteString(src[i : i+size])
			i += size
		}
	}
}

// lexUnicodeEscape returns the character of the \u escape whose backslash is at
// the byte offset at of src. The STRING of the escape starts at the byte offset
// start.
func lexUnicodeEscape(src string, start, at int) (rune, error) {
	var r rune
	for i := at + 2; i < at+6; i++ {
		if i >= len(src) {
			return 0, unterminatedString(src, start)
		}
		digit, ok := hexDigit(src[i])
		if !ok {
			if _, _, err := decodeRune(src, i); err != nil {
				return 0, err
			}
			return 0, &SyntaxError{
				Code:    CodeInvalidEscape,
				Start:   at,
				End:     i,
				Message: `"\u" must be followed by four hexadecimal digits`,
			}
		}
		r = r<<4 | digit
	}
	if 0xD800 <= r && r <= 0xDFFF {
		return 0, &SyntaxError{
			Code:    CodeInvalidEscape,
			Start:   at,
			End:     at + 6,
			Message: fmt.Sprintf("the escape %s is a surrogate, not a character", src[at:at+6]),
		}
	}
	return r, nil
}

// checkCharacter returns the size in bytes of the character at the byte offset
// start of src. It returns an error if the character cannot appear outside a
// STRING.
func checkCharacter(src string, start int) (int, error) {
	r, size, err := decodeRune(src, start)
	if err != nil {
		return 0, err
	}
	switch {
	case isControl(r):
		return 0, &SyntaxError{
			Code:    CodeInvalidCharacter,
			Start:   start,
			End:     start + size,
			Message: fmt.Sprintf("the control character %U cannot appear here", r),
		}
	case isOtherSpace(r):
		return 0, &SyntaxError{
			Code:    CodeInvalidCharacter,
			Start:   start,
			End:     start + size,
			Message: fmt.Sprintf("the space character %U cannot appear outside a string", r),
		}
	}
	return size, nil
}

// decodeRune returns the character at the byte offset start of src and its size
// in bytes. It returns an error if the byte at start is not part of a valid
// UTF-8 sequence.
func decodeRune(src string, start int) (rune, int, error) {
	r, size := utf8.DecodeRuneInString(src[start:])
	if r == utf8.RuneError && size == 1 {
		return 0, 0, &SyntaxError{
			Code:    CodeInvalidEncoding,
			Start:   start,
			End:     start + 1,
			Message: "invalid UTF-8",
		}
	}
	return r, size, nil
}

// unterminatedString returns the error for the STRING whose opening quote is at
// the byte offset start of src.
func unterminatedString(src string, start int) error {
	return &SyntaxError{
		Code:    CodeUnterminatedString,
		Start:   start,
		End:     len(src),
		Message: "the string has no closing quote",
	}
}

// isWhitespace reports whether c is one of the four whitespace characters.
func isWhitespace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

// isDelimiter reports whether c ends a TEXT. Whitespace also ends a TEXT.
func isDelimiter(c byte) bool {
	return strings.IndexByte("(),.=:<>!", c) >= 0
}

// isControl reports whether r is a control character.
func isControl(r rune) bool {
	return r <= 0x1F || (0x7F <= r && r <= 0x9F)
}

// isOtherSpace reports whether r is a space character other than the four
// whitespace characters. These are the other characters with the Unicode
// property White_Space, three of which are control characters, and U+FEFF,
// which the whitespace class of JavaScript adds.
func isOtherSpace(r rune) bool {
	switch r {
	case 0x0B, 0x0C, 0x85, 0xA0, 0x1680, 0x2028, 0x2029, 0x202F, 0x205F, 0x3000, 0xFEFF:
		return true
	}
	return 0x2000 <= r && r <= 0x200A
}

// hexDigit returns the value of the hexadecimal digit c.
func hexDigit(c byte) (rune, bool) {
	switch {
	case '0' <= c && c <= '9':
		return rune(c - '0'), true
	case 'a' <= c && c <= 'f':
		return rune(c - 'a' + 10), true
	case 'A' <= c && c <= 'F':
		return rune(c - 'A' + 10), true
	}
	return 0, false
}
