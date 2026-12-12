/**
 * @license
 * Copyright 2026 Taisei Kon
 * SPDX-License-Identifier: Apache-2.0
 */

/**
 * @fileoverview The tree encoding of the conformance tests, for the conformance
 * runner and the testee program. TREE-5 in docs/spec.md defines the encoding.
 */

import type {Filter, Node} from '../index.ts';

/** A node in the encoding of the conformance tests. */
export interface EncodedNode {
  readonly kind: string;
  readonly start: number;
  readonly end: number;
  readonly [property: string]: unknown;
}

/** The root of a tree in the encoding of the conformance tests. */
export interface Tree {
  readonly kind: 'filter';
  readonly expression?: EncodedNode;
}

/**
 * Returns the tree of a filter in the encoding of the conformance tests.
 *
 * The positions in the tree count code points. An offset between the two code
 * units of a surrogate pair becomes the position -1, so that no comparison with
 * a valid tree can pass.
 *
 * @param filter The filter that `parse` returned for `source`.
 * @param source The filter expression.
 * @return The root of the tree.
 */
export function treeOf(filter: Filter, source: string): Tree {
  if (filter.expression === undefined) {
    return {kind: 'filter'};
  }
  const positions = codePointPositions(source);
  const encode = (node: Node): EncodedNode => {
    const span = {
      kind: node.kind,
      start: positions[node.start] ?? -1,
      end: positions[node.end] ?? -1,
    };
    switch (node.kind) {
      case 'and':
      case 'sequence':
      case 'or':
        return {...span, operands: node.operands.map(encode)};
      case 'not':
        return {
          ...span,
          operator: node.operator,
          operand: encode(node.operand),
        };
      case 'restriction':
        return {
          ...span,
          comparable: encode(node.comparable),
          comparator: node.comparator,
          argument: encode(node.argument),
        };
      case 'member':
        return {
          ...span,
          value: encode(node.value),
          fields: node.fields.map(encode),
        };
      case 'call':
        return {
          ...span,
          name: node.name,
          arguments: node.arguments.map(encode),
        };
      case 'text':
      case 'string':
        return {...span, value: node.value};
      default: {
        const unexpected: never = node;
        throw new TypeError(`unexpected node ${JSON.stringify(unexpected)}`);
      }
    }
  };
  return {kind: 'filter', expression: encode(filter.expression)};
}

/**
 * Returns the position in code points of each offset in UTF-16 code units, from
 * 0 to the length of the text. A lone surrogate counts as one code point, and
 * the offset between the two code units of a pair has the position -1.
 */
function codePointPositions(text: string): number[] {
  const positions: number[] = [];
  let position = 0;
  for (const codePoint of text) {
    positions.push(position);
    if (codePoint.length === 2) {
      positions.push(-1);
    }
    position++;
  }
  positions.push(position);
  return positions;
}
