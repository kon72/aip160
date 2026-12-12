/**
 * @license
 * Copyright 2026 Taisei Kon
 * SPDX-License-Identifier: Apache-2.0
 */

/**
 * @fileoverview The lexer, which splits a filter into tokens. The "Characters,"
 * "Tokens," and "Strings" sections of the specification in docs/spec.md define
 * the tokens.
 */

import {FilterSyntaxError} from './errors.ts';

/** The kind of a token. */
export enum TokenKind {
  END,
  WHITESPACE,
  LEFT_PAREN,
  RIGHT_PAREN,
  COMMA,
  DOT,
  COMPARATOR,
  MINUS,
  STRING,
  TEXT,
  KEYWORD,
}

/** A token of a filter. The lexer adds an `END` token after the last one. */
export interface Token {
  readonly kind: TokenKind;
  /**
   * The comparator of a `COMPARATOR`, the characters of a `TEXT` or `KEYWORD`,
   * and the value of a `STRING`.
   */
  readonly value: string;
  /** The offset of the token in the source, in UTF-16 code units. */
  readonly start: number;
  /** The offset after the token in the source, in UTF-16 code units. */
  readonly end: number;
}

/** The characters other than whitespace that end a TEXT. */
const DELIMITERS = new Set(['(', ')', ',', '.', '=', ':', '<', '>', '!']);

/** The keywords. A TEXT is never one of them. */
const KEYWORDS = new Set(['AND', 'OR', 'NOT']);

/** The characters of the escapes other than `\u`. */
const ESCAPES = new Map([
  ['\\', '\\'],
  ['"', '"'],
  ["'", "'"],
  ['b', '\b'],
  ['f', '\f'],
  ['n', '\n'],
  ['r', '\r'],
  ['t', '\t'],
]);

/**
 * Splits a filter into tokens.
 *
 * Throws a `FilterSyntaxError` for the first error in the characters and the
 * tokens of the filter, from left to right.
 *
 * @param src The filter.
 * @return The tokens, which end with an `END` token.
 */
export function lex(src: string): Token[] {
  const tokens: Token[] = [];
  const add = (kind: TokenKind, start: number, end: number, value = '') => {
    tokens.push({kind, value, start, end});
  };
  let i = 0;
  while (i < src.length) {
    const start = i;
    const c = src[i];
    switch (c) {
      case ' ':
      case '\t':
      case '\n':
      case '\r':
        while (i < src.length && isWhitespace(src[i])) {
          i++;
        }
        add(TokenKind.WHITESPACE, start, i);
        break;
      case '(':
        add(TokenKind.LEFT_PAREN, start, ++i, c);
        break;
      case ')':
        add(TokenKind.RIGHT_PAREN, start, ++i, c);
        break;
      case ',':
        add(TokenKind.COMMA, start, ++i, c);
        break;
      case '.':
        add(TokenKind.DOT, start, ++i, c);
        break;
      case '<':
      case '>':
      case '!':
        i++;
        if (src[i] === '=') {
          i++;
        } else if (c === '!') {
          throw new FilterSyntaxError(
            'INVALID_CHARACTER',
            start,
            i,
            '"!" must be followed by "="',
          );
        }
        add(TokenKind.COMPARATOR, start, i, src.slice(start, i));
        break;
      case '=':
      case ':':
        add(TokenKind.COMPARATOR, start, ++i, c);
        break;
      case '-':
        add(TokenKind.MINUS, start, ++i, c);
        break;
      case '"':
      case "'": {
        const [value, end] = lexString(src, start);
        i = end;
        add(TokenKind.STRING, start, i, value);
        break;
      }
      default: {
        while (
          i < src.length &&
          !isWhitespace(src[i]) &&
          !DELIMITERS.has(src[i] ?? '')
        ) {
          i += checkCharacter(src, i);
        }
        const value = src.slice(start, i);
        const kind = KEYWORDS.has(value) ? TokenKind.KEYWORD : TokenKind.TEXT;
        add(kind, start, i, value);
      }
    }
  }
  add(TokenKind.END, src.length, src.length);
  return tokens;
}

/**
 * Returns the value of the STRING whose opening quote is at the offset `start`
 * of a filter, and the offset after its closing quote.
 */
function lexString(src: string, start: number): [string, number] {
  const quote = src[start];
  let value = '';
  // The plain characters from `plain` to `i` are not in `value` yet.
  let plain = start + 1;
  let i = plain;
  for (;;) {
    if (i >= src.length) {
      throw unterminatedString(src, start);
    }
    const c = src[i];
    if (c === quote) {
      return [value + src.slice(plain, i), i + 1];
    }
    if (c !== '\\') {
      const codePoint = codePointAt(src, i);
      if (isSurrogate(codePoint)) {
        throw invalidEncoding(i);
      }
      if (isControl(codePoint)) {
        throw new FilterSyntaxError(
          'INVALID_CHARACTER',
          i,
          i + 1,
          `the control character ${unicodeName(codePoint)} cannot appear ` +
            'in a string; use an escape',
        );
      }
      i += sizeOf(codePoint);
      continue;
    }
    value += src.slice(plain, i);
    if (i + 1 >= src.length) {
      throw unterminatedString(src, start);
    }
    const e = src[i + 1] ?? '';
    const escaped = ESCAPES.get(e);
    if (escaped !== undefined) {
      value += escaped;
      i += 2;
    } else if (e === 'u') {
      value += String.fromCodePoint(lexUnicodeEscape(src, start, i));
      i += 6;
    } else {
      const codePoint = codePointAt(src, i + 1);
      if (isSurrogate(codePoint)) {
        throw invalidEncoding(i + 1);
      }
      throw new FilterSyntaxError(
        'INVALID_ESCAPE',
        i,
        i + 1 + sizeOf(codePoint),
        `a backslash followed by ${unicodeName(codePoint)} is not an escape`,
      );
    }
    plain = i;
  }
}

/**
 * Returns the code point of the `\u` escape whose backslash is at the offset
 * `at` of a filter. The STRING of the escape starts at the offset `start`.
 */
function lexUnicodeEscape(src: string, start: number, at: number): number {
  for (let i = at + 2; i < at + 6; i++) {
    if (i >= src.length) {
      throw unterminatedString(src, start);
    }
    if (!isHexDigit(src[i])) {
      if (isSurrogate(codePointAt(src, i))) {
        throw invalidEncoding(i);
      }
      throw new FilterSyntaxError(
        'INVALID_ESCAPE',
        at,
        i,
        String.raw`"\u" must be followed by four hexadecimal digits`,
      );
    }
  }
  const escape = src.slice(at, at + 6);
  const codePoint = parseInt(escape.slice(2), 16);
  if (isSurrogate(codePoint)) {
    throw new FilterSyntaxError(
      'INVALID_ESCAPE',
      at,
      at + 6,
      `the escape ${escape} is a surrogate, not a character`,
    );
  }
  return codePoint;
}

/**
 * Returns the size in UTF-16 code units of the character at the offset `i` of a
 * filter.
 *
 * Throws a `FilterSyntaxError` if the character cannot appear outside a STRING.
 */
function checkCharacter(src: string, i: number): number {
  const codePoint = codePointAt(src, i);
  if (isSurrogate(codePoint)) {
    throw invalidEncoding(i);
  }
  if (isControl(codePoint)) {
    throw new FilterSyntaxError(
      'INVALID_CHARACTER',
      i,
      i + 1,
      `the control character ${unicodeName(codePoint)} cannot appear here`,
    );
  }
  if (isOtherSpace(codePoint)) {
    throw new FilterSyntaxError(
      'INVALID_CHARACTER',
      i,
      i + 1,
      `the space character ${unicodeName(codePoint)} cannot appear outside ` +
        'a string',
    );
  }
  return sizeOf(codePoint);
}

/**
 * Returns the code point at the offset `i` of a string, which must be inside
 * the string. A lone surrogate is a code point of its own.
 */
function codePointAt(src: string, i: number): number {
  const unit = src.charCodeAt(i);
  if (0xd800 <= unit && unit <= 0xdbff) {
    const next = src.charCodeAt(i + 1);
    if (0xdc00 <= next && next <= 0xdfff) {
      return (unit - 0xd800) * 0x400 + (next - 0xdc00) + 0x10000;
    }
  }
  return unit;
}

/** Returns the number of UTF-16 code units of a code point. */
function sizeOf(codePoint: number): number {
  return codePoint > 0xffff ? 2 : 1;
}

/** Returns the error for a lone surrogate at the offset `i`. */
function invalidEncoding(i: number): FilterSyntaxError {
  return new FilterSyntaxError(
    'INVALID_ENCODING',
    i,
    i + 1,
    'a lone surrogate is not a character',
  );
}

/**
 * Returns the error for the STRING whose opening quote is at the offset `start`
 * of a filter.
 */
function unterminatedString(src: string, start: number): FilterSyntaxError {
  return new FilterSyntaxError(
    'UNTERMINATED_STRING',
    start,
    src.length,
    'the string has no closing quote',
  );
}

/** Returns a code point in the form U+0041. */
function unicodeName(codePoint: number): string {
  return `U+${codePoint.toString(16).toUpperCase().padStart(4, '0')}`;
}

/** Returns whether a character is one of the four whitespace characters. */
function isWhitespace(c: string | undefined): boolean {
  return c === ' ' || c === '\t' || c === '\n' || c === '\r';
}

/** Returns whether a character is a hexadecimal digit. */
function isHexDigit(c: string | undefined): boolean {
  return c !== undefined && /^[0-9A-Fa-f]$/.test(c);
}

/** Returns whether a code point is a surrogate. */
function isSurrogate(codePoint: number): boolean {
  return 0xd800 <= codePoint && codePoint <= 0xdfff;
}

/** Returns whether a code point is a control character. */
export function isControl(codePoint: number): boolean {
  return codePoint <= 0x1f || (0x7f <= codePoint && codePoint <= 0x9f);
}

/**
 * Returns whether a code point is a space character other than the four
 * whitespace characters. These are the other characters with the Unicode
 * property White_Space, three of which are control characters, and U+FEFF,
 * which the whitespace class of JavaScript adds.
 */
function isOtherSpace(codePoint: number): boolean {
  switch (codePoint) {
    case 0x0b:
    case 0x0c:
    case 0x85:
    case 0xa0:
    case 0x1680:
    case 0x2028:
    case 0x2029:
    case 0x202f:
    case 0x205f:
    case 0x3000:
    case 0xfeff:
      return true;
    default:
      return 0x2000 <= codePoint && codePoint <= 0x200a;
  }
}
