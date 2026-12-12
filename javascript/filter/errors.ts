/**
 * @license
 * Copyright 2026 Taisei Kon
 * SPDX-License-Identifier: Apache-2.0
 */

/** @fileoverview The error that `parse` throws for an invalid filter. */

/**
 * The codes of a `FilterSyntaxError`. ERROR-1 of the specification in
 * docs/spec.md defines each code and its span:
 *
 * - `FILTER_TOO_LONG`: the filter is longer than the length limit. The span
 *   is from the limit to the end of the filter.
 * - `INVALID_ENCODING`: the filter has a lone surrogate, which is the span.
 * - `INVALID_CHARACTER`: a character cannot appear at its place, such as a
 *   control character or a `!` that no `=` follows. The span is the
 *   character.
 * - `UNTERMINATED_STRING`: a STRING has no closing quote. The span is from
 *   the opening quote to the end of the filter.
 * - `INVALID_ESCAPE`: a STRING has an escape that the specification does not
 *   list. The span is the escape, or for `\u`, the part of it up to the first
 *   character that is not a hexadecimal digit.
 * - `UNEXPECTED_TOKEN`: the grammar does not allow a token at its place. The
 *   span is the token.
 * - `UNEXPECTED_END`: the filter ends where the grammar needs more. The span
 *   is empty and at the end of the filter.
 * - `NESTING_TOO_DEEP`: parentheses nest deeper than the depth limit. The
 *   span is the first `(` that is too deep.
 */
export type ErrorCode =
  | 'FILTER_TOO_LONG'
  | 'INVALID_ENCODING'
  | 'INVALID_CHARACTER'
  | 'UNTERMINATED_STRING'
  | 'INVALID_ESCAPE'
  | 'UNEXPECTED_TOKEN'
  | 'UNEXPECTED_END'
  | 'NESTING_TOO_DEEP';

/** The error that `parse` throws when it rejects a filter. */
export class FilterSyntaxError extends Error {
  /**
   * @param code A stable, machine-readable identifier for the kind of error.
   * @param start The offset in the source, in UTF-16 code units, at which the
   *     span of the error starts.
   * @param end The offset in the source, in UTF-16 code units, at which the
   *     span of the error ends. The span is empty when `end` equals `start`.
   * @param description A description of the error for a person. Its wording
   *     can change between releases.
   */
  constructor(
    readonly code: ErrorCode,
    readonly start: number,
    readonly end: number,
    description: string,
  ) {
    super(`${code} at offset ${start}: ${description}`);
    this.name = 'FilterSyntaxError';
  }
}
