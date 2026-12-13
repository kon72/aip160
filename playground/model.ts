/**
 * @license
 * Copyright 2026 Taisei Kon
 * SPDX-License-Identifier: Apache-2.0
 */

/**
 * @fileoverview The part of the playground that does not use the page. It
 * parses a filter, describes the result as text, and keeps the filter in the
 * fragment of the page address.
 */

import {
  type ErrorCode,
  type Filter,
  FilterSyntaxError,
  format,
  type Node,
  parse,
} from '../javascript/filter/index.ts';

/** The example filters of the AIP-160 grammar, in the order of the grammar. */
export const EXAMPLES: readonly string[] = [
  'a b AND c AND d',
  'New York Giants OR Yankees',
  'a < 10 OR a >= 100',
  'NOT (a OR b)',
  '-file:".java"',
  '-30',
  'package=com.google',
  "msg != 'hello'",
  '1 > 0',
  '2.5 >= 2.4',
  'yesterday < request.time',
  'experiment.rollout <= cohort(request.user)',
  'map:key',
  'prod',
  'expr.type_map.1.type',
  "regex(m.key, '^.*prod.*$')",
  "math.mem('30mb')",
  "(msg.endsWith('world') AND retries < 10)",
];

/** The result of `analyze` for a valid filter. */
export interface ValidAnalysis {
  readonly valid: true;
  /** The canonical form of the filter, which `format` writes. */
  readonly canonical: string;
  /** The tree of the filter, one node on each line. */
  readonly tree: string;
  /** The tree of the filter as JSON. */
  readonly json: string;
}

/** The result of `analyze` for an invalid filter. */
export interface InvalidAnalysis {
  readonly valid: false;
  /** The code of the syntax error. */
  readonly code: ErrorCode;
  /** The offset in UTF-16 code units at which the span of the error starts. */
  readonly start: number;
  /** The offset in UTF-16 code units at which the span of the error ends. */
  readonly end: number;
  /** The message of the syntax error. */
  readonly message: string;
}

/** The result of `analyze`. */
export type Analysis = ValidAnalysis | InvalidAnalysis;

/**
 * Parses a filter with the default limits and describes the result.
 *
 * @param source The filter.
 * @return The canonical form and the tree of the filter, or its syntax error.
 */
export function analyze(source: string): Analysis {
  let filter: Filter;
  try {
    filter = parse(source);
  } catch (e: unknown) {
    if (!(e instanceof FilterSyntaxError)) {
      throw e;
    }
    return {
      valid: false,
      code: e.code,
      start: e.start,
      end: e.end,
      message: e.message,
    };
  }
  return {
    valid: true,
    canonical: format(filter),
    tree: filter.expression === undefined ? '' : describe(filter.expression, 0),
    json: JSON.stringify(filter, undefined, 2),
  };
}

/**
 * Describes a node and the nodes below it, one node on each line. A line has
 * the kind of the node, its operator, comparator, name, or value, and its span.
 * The lines of the nodes below a node follow its line, indented by two more
 * spaces.
 */
function describe(node: Node, depth: number): string {
  const [label, children] = summarize(node);
  const line = `${'  '.repeat(depth)}${label} [${node.start}, ${node.end})`;
  return [line, ...children.map(child => describe(child, depth + 1))].join(
    '\n',
  );
}

/** Returns the label of a node and the nodes right below it. */
function summarize(node: Node): [string, readonly Node[]] {
  switch (node.kind) {
    case 'and':
    case 'or':
    case 'sequence':
      return [node.kind, node.operands];
    case 'not':
      return [`not ${node.operator}`, [node.operand]];
    case 'restriction':
      return [
        `restriction ${node.comparator}`,
        [node.comparable, node.argument],
      ];
    case 'member':
      return ['member', [node.value, ...node.fields]];
    case 'call':
      return [`call ${node.name}`, node.arguments];
    case 'text':
    case 'string':
      return [`${node.kind} ${JSON.stringify(node.value)}`, []];
    default: {
      // The type of `node` is `never` here, because `parse` returns no other
      // kind.
      const unexpected: never = node;
      const kind: unknown = (unexpected as {readonly kind?: unknown}).kind;
      throw new TypeError(`unexpected node kind ${String(kind)}`);
    }
  }
}

/** The name of the parameter of the fragment that holds the filter. */
const FRAGMENT_PARAMETER = 'filter';

/**
 * Reads the filter from the fragment of the page address, such as
 * `#filter=prod`.
 *
 * @param fragment The fragment, with or without its leading `#`.
 * @return The filter, or undefined if the fragment has none.
 */
export function filterFromFragment(fragment: string): string | undefined {
  const parameters = new URLSearchParams(
    fragment.startsWith('#') ? fragment.slice(1) : fragment,
  );
  return parameters.get(FRAGMENT_PARAMETER) ?? undefined;
}

/**
 * Writes a filter as the fragment of the page address. The address is UTF-8,
 * so a lone surrogate in the filter becomes U+FFFD.
 *
 * @param filter The filter.
 * @return The fragment, with its leading `#`.
 */
export function fragmentOf(filter: string): string {
  const parameters = new URLSearchParams({[FRAGMENT_PARAMETER]: filter});
  return `#${parameters.toString()}`;
}
