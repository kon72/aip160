/**
 * @license
 * Copyright 2026 Taisei Kon
 * SPDX-License-Identifier: Apache-2.0
 */

import assert from 'node:assert/strict';
import {test} from 'node:test';

import {
  type ErrorCode,
  type Node,
  FilterSyntaxError,
  format,
  parse,
} from './index.ts';

/** U+1F600, which takes two UTF-16 code units. */
const EMOJI = String.fromCodePoint(0x1f600);

/**
 * Asserts that a function throws a `FilterSyntaxError` with the given code and
 * span.
 */
function assertSyntaxError(
  fn: () => unknown,
  code: ErrorCode,
  start: number,
  end: number,
): void {
  assert.throws(fn, (err: unknown) => {
    assert.ok(err instanceof FilterSyntaxError);
    assert.deepEqual([err.code, err.start, err.end], [code, start, end]);
    return true;
  });
}

test('parse accepts the empty filter', () => {
  for (const source of ['', ' ', '\t\r\n']) {
    const filter = parse(source);
    assert.deepEqual(filter, {});
    assert.equal(format(filter), '');
  }
});

test('parse returns a tree with offsets in UTF-16 code units', () => {
  const tests: Array<[string, Node]> = [
    [
      "msg != 'hello'",
      {
        kind: 'restriction',
        start: 0,
        end: 14,
        comparable: {kind: 'text', start: 0, end: 3, value: 'msg'},
        comparator: '!=',
        argument: {kind: 'string', start: 7, end: 14, value: 'hello'},
      },
    ],
    [
      'NOT (a OR b)',
      {
        kind: 'not',
        start: 0,
        end: 12,
        operator: 'NOT',
        operand: {
          kind: 'or',
          start: 5,
          end: 11,
          operands: [
            {kind: 'text', start: 5, end: 6, value: 'a'},
            {kind: 'text', start: 10, end: 11, value: 'b'},
          ],
        },
      },
    ],
    [
      // The emoji takes two code units.
      `${EMOJI}.b:"${EMOJI}"`,
      {
        kind: 'restriction',
        start: 0,
        end: 9,
        comparable: {
          kind: 'member',
          start: 0,
          end: 4,
          value: {kind: 'text', start: 0, end: 2, value: EMOJI},
          fields: [{kind: 'text', start: 3, end: 4, value: 'b'}],
        },
        comparator: ':',
        argument: {kind: 'string', start: 5, end: 9, value: EMOJI},
      },
    ],
    [
      "math.mem('30mb')",
      {
        kind: 'call',
        start: 0,
        end: 16,
        name: 'math.mem',
        arguments: [{kind: 'string', start: 9, end: 15, value: '30mb'}],
      },
    ],
  ];
  for (const [source, expression] of tests) {
    assert.deepEqual(parse(source), {expression}, source);
  }
});

test('parse reports the span of an error in UTF-16 code units', () => {
  assertSyntaxError(() => parse(`${EMOJI}!`), 'INVALID_CHARACTER', 2, 3);
});

test('parse applies the default length limit', () => {
  const source = 'a'.repeat(100_000);
  assert.deepEqual(parse(source), {
    expression: {kind: 'text', start: 0, end: 100_000, value: source},
  });
  assertSyntaxError(
    () => parse(source + 'a'),
    'FILTER_TOO_LONG',
    100_000,
    100_001,
  );
  // The limit counts code points, and the span counts code units.
  assertSyntaxError(
    () => parse(EMOJI.repeat(100_001)),
    'FILTER_TOO_LONG',
    200_000,
    200_002,
  );
});

test('parse applies the default depth limit', () => {
  const groups = (n: number) => '('.repeat(n) + 'a' + ')'.repeat(n);
  const calls = (n: number) => 'call('.repeat(n) + 'a' + ')'.repeat(n);
  parse(groups(250));
  parse(calls(250));
  assertSyntaxError(() => parse(groups(251)), 'NESTING_TOO_DEEP', 250, 251);
  assertSyntaxError(() => parse(calls(251)), 'NESTING_TOO_DEEP', 1_254, 1_255);
});

test('parse rejects a filter that is not a string', () => {
  // A caller without type checks can pass any value. Without the check, parse
  // returns the empty filter for a value that has no length.
  const values: unknown[] = [undefined, null, 123, true, {a: '1'}, [], ['a']];
  for (const value of values) {
    assert.throws(() => parse(value as string), TypeError);
  }
});

test('parse rejects a limit that is not a positive integer', () => {
  for (const limit of [0, -1, 1.5, NaN, Infinity]) {
    assert.throws(() => parse('a', {lengthLimit: limit}), RangeError);
    assert.throws(() => parse('a', {depthLimit: limit}), RangeError);
  }
});

test('FilterSyntaxError describes the code and the start of the span', () => {
  const err = new FilterSyntaxError('UNEXPECTED_TOKEN', 7, 9, 'reason');
  assert.equal(err.name, 'FilterSyntaxError');
  assert.equal(err.start, 7);
  assert.equal(err.end, 9);
  assert.equal(err.message, 'UNEXPECTED_TOKEN at offset 7: reason');
});
