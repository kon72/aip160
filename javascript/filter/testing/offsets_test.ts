/**
 * @license
 * Copyright 2026 Taisei Kon
 * SPDX-License-Identifier: Apache-2.0
 */

import assert from 'node:assert/strict';
import {test} from 'node:test';

import {codePointOffset} from './offsets.ts';

test('codePointOffset counts a surrogate pair as one code point', () => {
  // U+1F600 takes two UTF-16 code units.
  const text = 'a\u{1F600}b';
  assert.equal(codePointOffset(text, 0), 0);
  assert.equal(codePointOffset(text, 1), 1);
  assert.equal(codePointOffset(text, 3), 2);
  assert.equal(codePointOffset(text, 4), 3);
});

test('codePointOffset counts a lone surrogate as one code point', () => {
  assert.equal(codePointOffset('\uD83Da', 1), 1);
  assert.equal(codePointOffset('a\uDE00', 2), 2);
  // The first high surrogate is alone, and the second one starts a pair.
  assert.equal(codePointOffset('\uD83D\u{1F600}', 1), 1);
  assert.equal(codePointOffset('\uD83D\u{1F600}', 3), 2);
});

test('codePointOffset rejects an offset inside a surrogate pair', () => {
  assert.throws(() => codePointOffset('a\u{1F600}', 2), RangeError);
  assert.throws(() => codePointOffset('\uD83D\u{1F600}', 2), RangeError);
});

test('codePointOffset rejects an offset outside the text', () => {
  assert.throws(() => codePointOffset('ab', 3), RangeError);
  assert.throws(() => codePointOffset('ab', -1), RangeError);
  assert.throws(() => codePointOffset('ab', 0.5), RangeError);
});
