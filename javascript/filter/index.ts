/**
 * @license
 * Copyright 2026 Taisei Kon
 * SPDX-License-Identifier: Apache-2.0
 */

/**
 * @fileoverview The public API of the `aip160` package, which parses and
 * formats AIP-160 filter expressions. For the definition of the filtering
 * language, see {@link https://google.aip.dev/160 | AIP-160}.
 */

export type {
  AndNode,
  CallNode,
  Comparator,
  Filter,
  MemberNode,
  Node,
  NotNode,
  OrNode,
  RestrictionNode,
  SequenceNode,
  Span,
  StringNode,
  TextNode,
} from './ast.ts';
export {type ErrorCode, FilterSyntaxError} from './errors.ts';
export {parse, type ParseOptions} from './filter.ts';
export {format} from './printer.ts';
