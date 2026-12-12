/**
 * @license
 * Copyright 2026 Taisei Kon
 * SPDX-License-Identifier: Apache-2.0
 */

/**
 * @fileoverview Property tests for the parser and the printer. The tests of
 * strings check the same properties as the Go fuzz targets, and one more test
 * formats random trees.
 */

import assert from 'node:assert/strict';
import {test} from 'node:test';

import * as fc from 'fast-check';

import {
  type CallNode,
  type Filter,
  type MemberNode,
  type Node,
  type RestrictionNode,
  type StringNode,
  type TextNode,
  FilterSyntaxError,
  format,
  parse,
} from './index.ts';
import {codePointOffset} from './testing/offsets.ts';

/**
 * Generates strings of arbitrary UTF-16 code units, which include lone
 * surrogates. The predefined units of fast-check leave those out.
 */
const anyString = fc.string({
  unit: fc
    .integer({min: 0, max: 0xffff})
    .map(codeUnit => String.fromCharCode(codeUnit)),
});

/**
 * Generates strings of pieces of filters, so that more of them are valid
 * filters than among arbitrary strings.
 */
const filterLikeString = fc
  .array(
    fc.constantFrom(
      ' ',
      '(',
      ')',
      ',',
      '.',
      '-',
      ':',
      '=',
      '!=',
      '<',
      '>=',
      'AND',
      'OR',
      'NOT',
      'a',
      'b',
      '30',
      '"x"',
      "'y'",
      String.raw`"\n"`,
      'f(',
    ),
  )
  .map(pieces => pieces.join(''));

/**
 * Generates string nodes without offsets, of any code points but surrogates. A
 * third of the characters are from U+0000 to U+00FF, so that quotes,
 * backslashes, and control characters are common.
 */
const stringNode: fc.Arbitrary<StringNode> = fc
  .string({
    unit: fc
      .oneof(
        fc.integer({min: 0, max: 0xff}),
        fc.integer({min: 0, max: 0xd7ff}),
        fc.integer({min: 0xe000, max: 0x10ffff}),
      )
      .map(codePoint => String.fromCodePoint(codePoint)),
    maxLength: 4,
  })
  .map(value => ({kind: 'string', start: 0, end: 0, value}));

/** Generates text nodes without offsets, with one of the given values. */
function textNode(...values: string[]): fc.Arbitrary<TextNode> {
  return fc
    .constantFrom(...values)
    .map(value => ({kind: 'text', start: 0, end: 0, value}));
}

/**
 * Generates trees without offsets that `parse` can return. A keyword is only a
 * field or part of a function name, and a TEXT that starts with `-` is only an
 * argument.
 */
const tree: fc.Arbitrary<Node> = fc.letrec<{
  node: Node;
  comparable: RestrictionNode['comparable'];
  argument: Node;
}>(tie => {
  const depth = {
    depthIdentifier: fc.createDepthIdentifier(),
    depthSize: 'small',
    maxDepth: 5,
  } as const;
  const value = fc.oneof(textNode('a', 'b', '30', '*'), stringNode);
  const operands = fc.array(tie('node'), {minLength: 2, maxLength: 3});
  const field = fc.oneof(textNode('c', '1', 'AND', 'NOT'), stringNode);
  const member = fc
    .tuple(value, fc.array(field, {minLength: 1, maxLength: 2}))
    .map(([value, fields]): MemberNode => ({
      kind: 'member',
      start: 0,
      end: 0,
      value,
      fields,
    }));
  const call = fc
    .tuple(
      fc.constantFrom('f', 'math.mem', 'NOT', 'AND', 'OR', 'a.NOT'),
      fc.array(tie('argument'), {maxLength: 2}),
    )
    .map(([name, args]): CallNode => ({
      kind: 'call',
      start: 0,
      end: 0,
      name,
      arguments: args,
    }));
  return {
    node: fc.oneof(
      depth,
      tie('comparable'),
      operands.map((operands): Node => ({
        kind: 'and',
        start: 0,
        end: 0,
        operands,
      })),
      operands.map((operands): Node => ({
        kind: 'sequence',
        start: 0,
        end: 0,
        operands,
      })),
      operands.map((operands): Node => ({
        kind: 'or',
        start: 0,
        end: 0,
        operands,
      })),
      fc
        .tuple(fc.constantFrom('NOT', '-'), tie('node'))
        .map(([operator, operand]): Node => ({
          kind: 'not',
          start: 0,
          end: 0,
          operator,
          operand,
        })),
      fc
        .tuple(
          tie('comparable'),
          fc.constantFrom('<=', '<', '>=', '>', '!=', '=', ':'),
          tie('argument'),
        )
        .map(([comparable, comparator, argument]): Node => ({
          kind: 'restriction',
          start: 0,
          end: 0,
          comparable,
          comparator,
          argument,
        })),
    ),
    comparable: fc.oneof(depth, value, member, call),
    argument: fc.oneof(depth, value, textNode('-30'), tie('node')),
  };
}).node;

/**
 * The number of inputs that each property gets. The nightly fuzzing workflow
 * raises it through the environment.
 */
const numRuns = Number(process.env['AIP160_PROPERTY_RUNS'] ?? '100');
assert.ok(
  Number.isInteger(numRuns) && numRuns > 0,
  'AIP160_PROPERTY_RUNS must be a positive integer',
);

/** Returns the children of a node in the order of the source. */
function childrenOf(node: Node): readonly Node[] {
  switch (node.kind) {
    case 'and':
    case 'sequence':
    case 'or':
      return node.operands;
    case 'not':
      return [node.operand];
    case 'restriction':
      return [node.comparable, node.argument];
    case 'member':
      return [node.value, ...node.fields];
    case 'call':
      return node.arguments;
    case 'text':
    case 'string':
      return [];
    default: {
      const unexpected: never = node;
      throw new TypeError(`unexpected node ${JSON.stringify(unexpected)}`);
    }
  }
}

/**
 * Checks a node of the tree of `source` and the nodes below it. The span of the
 * node is not empty and inside the bounds, which are the span of its parent. A
 * text node holds the characters of its span, and the span of a string node
 * starts and ends with the same quote.
 */
function checkNode(node: Node, source: string, min: number, max: number) {
  assert.ok(Number.isInteger(node.start) && Number.isInteger(node.end));
  assert.ok(
    min <= node.start && node.start < node.end && node.end <= max,
    `the span of a ${node.kind} node is from ${node.start} to ${node.end}, ` +
      `outside the bounds from ${min} to ${max}`,
  );
  if (node.kind === 'text') {
    assert.equal(node.value, source.slice(node.start, node.end));
  }
  if (node.kind === 'string') {
    const quote = source[node.start];
    assert.ok(quote === '"' || quote === "'");
    assert.ok(node.end - node.start >= 2);
    assert.equal(source[node.end - 1], quote);
  }
  // The children do not overlap.
  let start = node.start;
  for (const child of childrenOf(node)) {
    checkNode(child, source, start, node.end);
    start = child.end;
  }
}

/**
 * Checks that `parse` returns a filter or throws a syntax error for a string,
 * and checks the tree or the span of the error.
 */
function checkParse(source: string): void {
  let filter: Filter;
  try {
    filter = parse(source);
  } catch (err: unknown) {
    assert.ok(err instanceof FilterSyntaxError);
    assert.ok(Number.isInteger(err.start) && Number.isInteger(err.end));
    assert.ok(
      0 <= err.start && err.start <= err.end && err.end <= source.length,
    );
    // The conversion throws for an offset inside a surrogate pair.
    codePointOffset(source, err.start);
    codePointOffset(source, err.end);
    return;
  }
  if (filter.expression !== undefined) {
    checkNode(filter.expression, source, 0, source.length);
  }
}

/** Returns a copy of a tree without the offsets of its nodes. */
function withoutOffsets(value: unknown): unknown {
  if (Array.isArray(value)) {
    return value.map(withoutOffsets);
  }
  if (typeof value === 'object' && value !== null) {
    return Object.fromEntries(
      Object.entries(value)
        .filter(([key]) => key !== 'start' && key !== 'end')
        .map(([key, child]) => [key, withoutOffsets(child)]),
    );
  }
  return value;
}

/**
 * Checks that the canonical form of a filter is a filter with the same tree,
 * apart from the offsets, and that it is its own canonical form.
 */
function checkFormat(filter: Filter): void {
  const canonical = format(filter);
  // The canonical form can be longer than the source of the filter.
  const reparsed = parse(canonical, {lengthLimit: canonical.length + 1});
  assert.deepEqual(withoutOffsets(reparsed), withoutOffsets(filter));
  assert.equal(format(reparsed), canonical);
}

test('parse returns a filter or a syntax error for any string', () => {
  fc.assert(fc.property(anyString, checkParse), {numRuns});
});

test('parse returns a valid tree or a syntax error for pieces of filters', () => {
  fc.assert(fc.property(filterLikeString, checkParse), {numRuns});
});

test('format writes a filter with the same tree for pieces of filters', () => {
  fc.assert(
    fc.property(filterLikeString, source => {
      let filter: Filter;
      try {
        filter = parse(source);
      } catch (err: unknown) {
        if (err instanceof FilterSyntaxError) {
          return;
        }
        throw err;
      }
      checkFormat(filter);
    }),
    {numRuns},
  );
});

test('format writes a filter with the same tree for random trees', () => {
  fc.assert(
    fc.property(tree, expression => {
      checkFormat({expression});
    }),
    {numRuns},
  );
});
