/**
 * @license
 * Copyright 2026 Taisei Kon
 * SPDX-License-Identifier: Apache-2.0
 */

/**
 * @fileoverview Offset conversion for the conformance runner and the testee
 * program. The API reports offsets in UTF-16 code units, and the conformance
 * data counts Unicode code points.
 */

/**
 * Converts an offset in UTF-16 code units to an offset in Unicode code points.
 * A lone surrogate counts as one code point.
 *
 * Throws a `RangeError` if the offset is outside the text or between the two
 * code units of a surrogate pair. A count of the code points before such an
 * offset is the position after the pair, so a wrong offset would pass for a
 * right one.
 *
 * @param text The text that the offset points into.
 * @param utf16Offset The offset in UTF-16 code units.
 * @return The number of code points before the offset.
 */
export function codePointOffset(text: string, utf16Offset: number): number {
  if (
    !Number.isInteger(utf16Offset) ||
    utf16Offset < 0 ||
    utf16Offset > text.length
  ) {
    throw new RangeError(
      `offset ${utf16Offset} is outside the ${text.length} code units of ` +
        'the text',
    );
  }
  const before = text.charCodeAt(utf16Offset - 1);
  const after = text.charCodeAt(utf16Offset);
  if (
    0xd800 <= before &&
    before <= 0xdbff &&
    0xdc00 <= after &&
    after <= 0xdfff
  ) {
    throw new RangeError(
      `offset ${utf16Offset} is between the two code units of a surrogate pair`,
    );
  }
  return Array.from(text.slice(0, utf16Offset)).length;
}
