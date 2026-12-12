/**
 * @license
 * Copyright 2026 Taisei Kon
 * SPDX-License-Identifier: Apache-2.0
 */

/**
 * @fileoverview Parses AIP-160 filter expressions. `parse` follows the
 * specification in docs/spec.md of the repository, which decides what AIP-160
 * leaves open.
 */

import type {Filter} from './ast.ts';
import {FilterSyntaxError} from './errors.ts';
import {lex} from './lexer.ts';
import {Parser} from './parser.ts';

/** The default maximum length of a filter, in code points. */
const DEFAULT_LENGTH_LIMIT = 100_000;

/** The default maximum depth of nested parentheses. */
const DEFAULT_DEPTH_LIMIT = 250;

/** Options that change the limits of `parse`. */
export interface ParseOptions {
  /**
   * The maximum length of a filter in code points, a positive integer. A lone
   * surrogate counts as one code point. The default is 100,000.
   */
  readonly lengthLimit?: number | undefined;
  /**
   * The maximum depth of nested parentheses in a filter, a positive integer.
   * The parentheses of groups and of calls both count. The default is 250.
   *
   * `parse` needs stack space for each level of nesting. A limit much higher
   * than the default lets a filter exhaust the call stack, and `parse` then
   * throws a `RangeError`.
   */
  readonly depthLimit?: number | undefined;
}

/**
 * Parses an AIP-160 filter expression.
 *
 * Throws a `FilterSyntaxError` if `source` is not a valid filter. Throws a
 * `TypeError` if `source` is not a string, which a caller without type checks
 * can pass. Throws a `RangeError` if a limit in `options` is not a positive
 * integer, or if the call stack runs out, which `ParseOptions.depthLimit`
 * explains.
 *
 * @param source The filter expression.
 * @param options The limits of the parse.
 * @return The parsed filter.
 */
export function parse(source: string, options: ParseOptions = {}): Filter {
  if (typeof source !== 'string') {
    throw new TypeError(
      `the filter must be a string, not a value of type ${typeof source}`,
    );
  }
  const lengthLimit = limit(options, 'lengthLimit', DEFAULT_LENGTH_LIMIT);
  const depthLimit = limit(options, 'depthLimit', DEFAULT_DEPTH_LIMIT);
  checkLength(source, lengthLimit);
  const expression = new Parser(lex(source), depthLimit).filter();
  return expression === undefined ? {} : {expression};
}

/**
 * Returns the limit that `options` sets, or the default.
 *
 * Throws a `RangeError` if the limit is not a positive integer.
 */
function limit(
  options: ParseOptions,
  name: keyof ParseOptions,
  defaultLimit: number,
): number {
  const value = options[name];
  if (value === undefined) {
    return defaultLimit;
  }
  if (!Number.isSafeInteger(value) || value < 1) {
    throw new RangeError(`${name} must be a positive integer, not ${value}`);
  }
  return value;
}

/**
 * Throws a `FilterSyntaxError` if a filter is longer than `lengthLimit` code
 * points.
 */
function checkLength(source: string, lengthLimit: number): void {
  // A code point has at least one code unit.
  if (source.length <= lengthLimit) {
    return;
  }
  let i = 0;
  for (let n = 0; n < lengthLimit && i < source.length; n++) {
    i += isSurrogatePair(source, i) ? 2 : 1;
  }
  if (i < source.length) {
    throw new FilterSyntaxError(
      'FILTER_TOO_LONG',
      i,
      source.length,
      `the filter is longer than the limit of ${lengthLimit} characters`,
    );
  }
}

/** Returns whether a surrogate pair starts at the offset `i` of a string. */
function isSurrogatePair(text: string, i: number): boolean {
  const high = text.charCodeAt(i);
  const low = text.charCodeAt(i + 1);
  return 0xd800 <= high && high <= 0xdbff && 0xdc00 <= low && low <= 0xdfff;
}
