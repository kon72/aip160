/**
 * @license
 * Copyright 2026 Taisei Kon
 * SPDX-License-Identifier: Apache-2.0
 */

import assert from 'node:assert/strict';
import {test} from 'node:test';

import {
  type Filter,
  type MemberNode,
  type Node,
  type TextNode,
  format,
} from './index.ts';

/** Returns a text node without offsets. */
function text(value: string): TextNode {
  return {kind: 'text', start: 0, end: 0, value};
}

/** Returns a member node of text nodes without offsets. */
function member(value: string, ...fields: string[]): MemberNode {
  return {
    kind: 'member',
    start: 0,
    end: 0,
    value: text(value),
    fields: fields.map(text),
  };
}

test('format writes a tree without offsets', () => {
  // A program can build a tree without offsets.
  const filter: Filter = {
    expression: {
      kind: 'and',
      start: 0,
      end: 0,
      operands: [
        {
          kind: 'restriction',
          start: 0,
          end: 0,
          comparable: member('experiment', 'rollout'),
          comparator: '<=',
          argument: {
            kind: 'call',
            start: 0,
            end: 0,
            name: 'cohort',
            arguments: [member('request', 'user')],
          },
        },
        {
          kind: 'not',
          start: 0,
          end: 0,
          operator: '-',
          operand: {
            kind: 'restriction',
            start: 0,
            end: 0,
            comparable: text('file'),
            comparator: ':',
            argument: {kind: 'string', start: 0, end: 0, value: '.java'},
          },
        },
      ],
    },
  };
  assert.equal(
    format(filter),
    'experiment.rollout <= cohort(request.user) AND -file:".java"',
  );
});

test('format writes groups where the tree needs them', () => {
  const expression: Node = {
    kind: 'sequence',
    start: 0,
    end: 0,
    operands: [
      {kind: 'or', start: 0, end: 0, operands: [text('a'), text('b')]},
      {kind: 'and', start: 0, end: 0, operands: [text('c'), text('d')]},
      {
        kind: 'not',
        start: 0,
        end: 0,
        operator: 'NOT',
        operand: {
          kind: 'not',
          start: 0,
          end: 0,
          operator: '-',
          operand: text('e'),
        },
      },
    ],
  };
  assert.equal(format({expression}), 'a OR b (c AND d) NOT (-e)');
});

test('format escapes quotes, backslashes, and control characters', () => {
  const expression: Node = {
    kind: 'string',
    start: 0,
    end: 0,
    value: 'a"b\\c\td\x00\x7f\x85é\'',
  };
  assert.equal(
    format({expression}),
    String.raw`"a\"b\\c\td\u0000\u007f\u0085é'"`,
  );
});

test('format writes a tree that parse cannot return as it is', () => {
  const expression: Node = {
    kind: 'restriction',
    start: 0,
    end: 0,
    comparable: text('a b'),
    comparator: '=',
    argument: text('c'),
  };
  assert.equal(format({expression}), 'a b = c');
});

test('format throws a TypeError for a node of an unknown kind', () => {
  const expression = {kind: 'unknown', start: 0, end: 0} as unknown as Node;
  assert.throws(() => format({expression}), TypeError);
});
