/**
 * @license
 * Copyright 2026 Taisei Kon
 * SPDX-License-Identifier: Apache-2.0
 */

/**
 * @fileoverview The testee program for the differential test. It reads one JSON
 * object from each line of standard input and writes one JSON object to
 * standard output for it. A request holds a filter, and it can hold the limits
 * of the parse. A response holds the tree and the canonical form of a valid
 * filter, or the syntax error of an invalid filter. Positions count Unicode
 * code points. README.md in the conformance directory documents the protocol.
 */

import {text} from 'node:stream/consumers';

import {
  type Filter,
  FilterSyntaxError,
  format,
  parse,
  type ParseOptions,
} from '../index.ts';

import {codePointOffset} from './offsets.ts';
import {type Tree, treeOf} from './tree.ts';

/** One request: a filter and the limits of its parse. */
interface Request {
  readonly filter: string;
  readonly options: ParseOptions;
}

/** The answer to one request: a tree and a canonical form, or an error. */
interface Response {
  readonly tree?: Tree;
  readonly canonical?: string;
  readonly error?: {
    readonly code: string;
    readonly start: number;
    readonly end: number;
  };
}

/**
 * Returns the filter and the limits in a request line.
 *
 * Throws an `Error` if the line is not a request.
 */
function readRequest(line: string, lineNumber: number): Request {
  const request: unknown = JSON.parse(line);
  if (typeof request === 'object' && request !== null) {
    const {filter, lengthLimit, depthLimit, ...others} = request as Record<
      string,
      unknown
    >;
    if (
      typeof filter === 'string' &&
      isLimit(lengthLimit) &&
      isLimit(depthLimit) &&
      Object.keys(others).length === 0
    ) {
      return {filter, options: {lengthLimit, depthLimit}};
    }
  }
  throw new Error(
    `request ${lineNumber} is not an object with a filter and optional limits`,
  );
}

/** Returns whether a property of a request is absent or a positive integer. */
function isLimit(value: unknown): value is number | undefined {
  return (
    value === undefined ||
    (typeof value === 'number' && Number.isSafeInteger(value) && value >= 1)
  );
}

/** Parses a filter with the given limits and describes the result. */
function respond(source: string, options: ParseOptions): Response {
  let filter: Filter;
  try {
    filter = parse(source, options);
  } catch (err: unknown) {
    if (!(err instanceof FilterSyntaxError)) {
      throw err;
    }
    return {
      error: {
        code: err.code,
        start: codePointOffset(source, err.start),
        end: codePointOffset(source, err.end),
      },
    };
  }
  return {tree: treeOf(filter, source), canonical: format(filter)};
}

const responses: string[] = [];
// Split on line feeds only. A JSON string can hold other line terminators, such
// as U+2028, without an escape.
const lines = (await text(process.stdin)).split('\n');
for (const [index, line] of lines.entries()) {
  if (line.trim() !== '') {
    const {filter, options} = readRequest(line, index + 1);
    responses.push(JSON.stringify(respond(filter, options)) + '\n');
  }
}
process.stdout.write(responses.join(''));
