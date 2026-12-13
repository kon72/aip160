/**
 * @license
 * Copyright 2026 Taisei Kon
 * SPDX-License-Identifier: Apache-2.0
 */

import assert from 'node:assert/strict';
import {test} from 'node:test';

import {parse} from '../javascript/filter/index.ts';
import {
  type ValidAnalysis,
  analyze,
  EXAMPLES,
  filterFromFragment,
  fragmentOf,
} from './model.ts';

/** Returns the analysis of a filter, and fails if the filter is invalid. */
function analyzeValid(source: string): ValidAnalysis {
  const analysis = analyze(source);
  assert.ok(analysis.valid, `${source} is invalid`);
  return analysis;
}

test('each example of the grammar is valid', () => {
  assert.equal(EXAMPLES.length, 18);
  for (const example of EXAMPLES) {
    analyzeValid(example);
  }
});

test('analyze writes the canonical form', () => {
  assert.equal(
    analyzeValid('package=com.google').canonical,
    'package = com.google',
  );
});

test('analyze describes each node on a line with its span', () => {
  assert.equal(
    analyzeValid('a b AND c AND d').tree,
    [
      'and [0, 15)',
      '  sequence [0, 3)',
      '    text "a" [0, 1)',
      '    text "b" [2, 3)',
      '  text "c" [8, 9)',
      '  text "d" [14, 15)',
    ].join('\n'),
  );
});

test('analyze labels a node with its operator, comparator, or name', () => {
  assert.equal(
    analyzeValid('NOT (a OR b)').tree,
    [
      'not NOT [0, 12)',
      '  or [5, 11)',
      '    text "a" [5, 6)',
      '    text "b" [10, 11)',
    ].join('\n'),
  );
  assert.equal(
    analyzeValid("msg != 'hello'").tree,
    [
      'restriction != [0, 14)',
      '  text "msg" [0, 3)',
      '  string "hello" [7, 14)',
    ].join('\n'),
  );
  assert.equal(
    analyzeValid("math.mem('30mb')").tree,
    ['call math.mem [0, 16)', '  string "30mb" [9, 15)'].join('\n'),
  );
});

test('analyze lists the value and the fields of a member', () => {
  assert.equal(
    analyzeValid('expr.type_map.1.type').tree,
    [
      'member [0, 20)',
      '  text "expr" [0, 4)',
      '  text "type_map" [5, 13)',
      '  text "1" [14, 15)',
      '  text "type" [16, 20)',
    ].join('\n'),
  );
});

test('analyze writes the tree that parse returns as JSON', () => {
  for (const example of EXAMPLES) {
    assert.deepEqual(JSON.parse(analyzeValid(example).json), parse(example));
  }
});

test('analyze describes an empty filter', () => {
  assert.deepEqual(analyze(''), {
    valid: true,
    canonical: '',
    tree: '',
    json: '{}',
  });
});

test('analyze returns the code and the span of a syntax error', () => {
  const analysis = analyze("a = 'b");
  assert.ok(!analysis.valid);
  assert.equal(analysis.code, 'UNTERMINATED_STRING');
  assert.equal(analysis.start, 4);
  assert.equal(analysis.end, 6);
  assert.match(analysis.message, /^UNTERMINATED_STRING at offset 4: /);
});

test('analyze returns an empty span at the end of an unfinished filter', () => {
  const analysis = analyze('(a');
  assert.ok(!analysis.valid);
  assert.equal(analysis.code, 'UNEXPECTED_END');
  assert.equal(analysis.start, 2);
  assert.equal(analysis.end, 2);
});

test('a fragment holds any filter', () => {
  for (const filter of [
    '',
    'prod',
    'a b AND c AND d',
    "msg != 'hello'",
    '-file:".java"',
    'a=b&c=d#e+f%20g',
    'café \u{1f600}',
  ]) {
    assert.equal(filterFromFragment(fragmentOf(filter)), filter, filter);
  }
});

test('fragmentOf writes a filter parameter', () => {
  assert.equal(fragmentOf('a b'), '#filter=a+b');
  assert.equal(fragmentOf("msg != 'hello'"), '#filter=msg+%21%3D+%27hello%27');
});

test('filterFromFragment reads a fragment with or without its #', () => {
  assert.equal(filterFromFragment('#filter=a+b'), 'a b');
  assert.equal(filterFromFragment('filter=a%20b'), 'a b');
});

test('filterFromFragment returns undefined without a filter parameter', () => {
  assert.equal(filterFromFragment(''), undefined);
  assert.equal(filterFromFragment('#'), undefined);
  assert.equal(filterFromFragment('#other=prod'), undefined);
});
