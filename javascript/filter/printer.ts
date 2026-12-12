/**
 * @license
 * Copyright 2026 Taisei Kon
 * SPDX-License-Identifier: Apache-2.0
 */

/**
 * @fileoverview Writes the canonical form of a filter, which the
 * "Canonical form" section of the specification in docs/spec.md defines.
 */

import type {Filter, Node} from './ast.ts';
import {isControl} from './lexer.ts';

/**
 * The binding levels of the kinds of node, from the loosest to the tightest. A
 * place in the tree holds a node of its level or a tighter one without a group.
 */
const LEVELS = {
  and: 0,
  sequence: 1,
  or: 2,
  not: 3,
  restriction: 4,
  member: 5,
  call: 5,
  text: 5,
  string: 5,
} as const satisfies Record<Node['kind'], number>;

/** The level of a member, a call, a TEXT, and a STRING. */
const VALUE_LEVEL = 5;

/** The characters that have a short escape in a STRING, and their escapes. */
const SHORT_ESCAPES: ReadonlyMap<string, string> = new Map([
  ['"', '\\"'],
  ['\\', '\\\\'],
  ['\b', '\\b'],
  ['\f', '\\f'],
  ['\n', '\\n'],
  ['\r', '\\r'],
  ['\t', '\\t'],
]);

/**
 * Returns the canonical form of a filter, as the specification in docs/spec.md
 * of the repository defines it. The canonical form of a filter that `parse`
 * returns is a filter with the same tree, apart from the offsets, such as
 * `package = com.google` for `package=com.google`. It can be longer than the
 * source, so a parse of it can need a higher `ParseOptions.lengthLimit`.
 *
 * The function writes any tree, also one that `parse` cannot return, such as a
 * text node whose value has a space. A parse of the result can then fail or
 * return another tree. Throws a `TypeError` if the tree has a node of an
 * unknown kind, or no node where it needs one.
 *
 * The function writes the value of a text node as is, and it quotes the value
 * of a string node. A program that builds a tree must therefore put arbitrary
 * text, such as user input, in a string node.
 *
 * @param filter The filter to format.
 * @return The canonical form of the filter.
 */
export function format(filter: Filter): string {
  if (filter.expression === undefined) {
    return '';
  }
  return formatNode(filter.expression, LEVELS.and);
}

/**
 * Returns the canonical form of a node. Puts the node in a group when it binds
 * less tightly than its place allows.
 */
function formatNode(node: Node, place: number): string {
  if (LEVELS[node.kind] < place) {
    return `(${formatNode(node, LEVELS.and)})`;
  }
  switch (node.kind) {
    case 'and':
      return formatList(node.operands, ' AND ', LEVELS.sequence);
    case 'sequence':
      return formatList(node.operands, ' ', LEVELS.or);
    case 'or':
      return formatList(node.operands, ' OR ', LEVELS.not);
    case 'not': {
      const operator = node.operator === '-' ? '-' : 'NOT ';
      return operator + formatNode(node.operand, LEVELS.restriction);
    }
    case 'restriction': {
      const comparator = node.comparator === ':' ? ':' : ` ${node.comparator} `;
      return (
        formatNode(node.comparable, VALUE_LEVEL) +
        comparator +
        formatNode(node.argument, VALUE_LEVEL)
      );
    }
    case 'member':
      return formatList([node.value, ...node.fields], '.', VALUE_LEVEL);
    case 'call':
      return `${node.name}(${formatList(node.arguments, ', ', VALUE_LEVEL)})`;
    case 'text':
      return node.value;
    case 'string':
      return quote(node.value);
    default: {
      // The type of `node` is `never` here, but a caller can pass any object.
      const unexpected: never = node;
      const kind: unknown = (unexpected as {readonly kind?: unknown}).kind;
      throw new TypeError(`unexpected node kind ${String(kind)}`);
    }
  }
}

/**
 * Returns the canonical forms of some nodes, with `separator` between two of
 * them.
 */
function formatList(
  nodes: readonly Node[],
  separator: string,
  place: number,
): string {
  return nodes.map(node => formatNode(node, place)).join(separator);
}

/**
 * Returns a STRING in double quotes for a value. A quote, a backslash, and a
 * control character in the value become escapes.
 */
function quote(value: string): string {
  let result = '"';
  for (const char of value) {
    const codePoint = char.codePointAt(0) ?? 0;
    const escape = SHORT_ESCAPES.get(char);
    if (escape !== undefined) {
      result += escape;
    } else if (isControl(codePoint)) {
      result += `\\u${codePoint.toString(16).padStart(4, '0')}`;
    } else {
      result += char;
    }
  }
  return `${result}"`;
}
