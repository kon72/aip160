/**
 * @license
 * Copyright 2026 Taisei Kon
 * SPDX-License-Identifier: Apache-2.0
 */

/**
 * @fileoverview The parser, which builds the tree of a filter from its tokens.
 * The specification in docs/spec.md defines the grammar and the tree.
 */

import type {
  CallNode,
  Comparator,
  MemberNode,
  Node,
  StringNode,
  TextNode,
} from './ast.ts';
import {FilterSyntaxError} from './errors.ts';
import {type Token, TokenKind} from './lexer.ts';

/**
 * A parsed operand: its node and the offsets of its text in the source. For a
 * group, the text includes the parentheses, and the node keeps the offsets of
 * the expression inside them.
 */
interface Operand<T extends Node = Node> {
  readonly node: T;
  readonly start: number;
  readonly end: number;
}

/**
 * A recursive-descent parser over the tokens of a filter. It has a method for
 * each production of the grammar.
 */
export class Parser {
  /** The index of the next token to read. */
  private next = 0;
  /** The number of open parentheses. */
  private depth = 0;

  /**
   * @param tokens The tokens of the filter, which end with an `END` token.
   * @param depthLimit The maximum depth of nested parentheses.
   */
  constructor(
    private readonly tokens: readonly Token[],
    private readonly depthLimit: number,
  ) {}

  /**
   * Parses a whole filter.
   *
   * Throws a `FilterSyntaxError` for the first error in the grammar.
   *
   * @return The node of the expression, or `undefined` for the empty filter.
   */
  filter(): Node | undefined {
    this.skipWhitespace();
    if (this.peek(0).kind === TokenKind.END) {
      return undefined;
    }
    const e = this.expression();
    this.skipWhitespace();
    const t = this.peek(0);
    if (t.kind !== TokenKind.END) {
      throw unexpected(t);
    }
    return e.node;
  }

  /** Returns the token at an index, or the end token past the end. */
  private at(i: number): Token {
    const t = this.tokens[Math.min(i, this.tokens.length - 1)];
    if (t === undefined) {
      throw new Error('the token list is empty');
    }
    return t;
  }

  /** Returns the token `k` places after the next token. */
  private peek(k: number): Token {
    return this.at(this.next + k);
  }

  /** Returns whether the token `k` places after the next one is `word`. */
  private isKeyword(k: number, word: string): boolean {
    const t = this.peek(k);
    return t.kind === TokenKind.KEYWORD && t.value === word;
  }

  /** Skips the next token if it is whitespace. */
  private skipWhitespace(): void {
    if (this.peek(0).kind === TokenKind.WHITESPACE) {
      this.next++;
    }
  }

  /**
   * Returns whether whitespace, the keyword `word`, and whitespace come next.
   */
  private atJoiner(word: string): boolean {
    return (
      this.peek(0).kind === TokenKind.WHITESPACE &&
      this.isKeyword(1, word) &&
      this.peek(2).kind === TokenKind.WHITESPACE
    );
  }

  /** Parses sequences joined by `AND`. */
  private expression(): Operand {
    const operands = [this.sequence()];
    while (this.atJoiner('AND')) {
      this.next += 3;
      operands.push(this.sequence());
    }
    return join('and', operands);
  }

  /** Parses factors with whitespace between them. */
  private sequence(): Operand {
    const operands = [this.factor()];
    while (this.peek(0).kind === TokenKind.WHITESPACE && this.startsFactor(1)) {
      this.next++;
      operands.push(this.factor());
    }
    return join('sequence', operands);
  }

  /**
   * Returns whether the token `k` places after the next token can start a
   * factor of a sequence. Before whitespace, `AND` joins sequences and `OR`
   * joins terms instead.
   */
  private startsFactor(k: number): boolean {
    const t = this.peek(k);
    switch (t.kind) {
      case TokenKind.END:
      case TokenKind.RIGHT_PAREN:
      case TokenKind.COMMA:
        return false;
      case TokenKind.KEYWORD:
        return (
          t.value === 'NOT' || this.peek(k + 1).kind !== TokenKind.WHITESPACE
        );
      default:
        return true;
    }
  }

  /** Parses terms joined by `OR`. */
  private factor(): Operand {
    const operands = [this.term()];
    while (this.atJoiner('OR')) {
      this.next += 3;
      operands.push(this.term());
    }
    return join('or', operands);
  }

  /** Parses a simple expression and an optional negation before it. */
  private term(): Operand {
    const t = this.peek(0);
    let operator: 'NOT' | '-';
    if (
      this.isKeyword(0, 'NOT') &&
      this.peek(1).kind === TokenKind.WHITESPACE
    ) {
      operator = 'NOT';
      this.next += 2;
    } else if (t.kind === TokenKind.MINUS) {
      operator = '-';
      this.next++;
    } else {
      return this.simple();
    }
    const o = this.simple();
    return operand(
      {kind: 'not', start: t.start, end: o.end, operator, operand: o.node},
      t.start,
      o.end,
    );
  }

  /** Parses a restriction or a group. */
  private simple(): Operand {
    if (this.peek(0).kind === TokenKind.LEFT_PAREN) {
      return this.group();
    }
    return this.restriction();
  }

  /**
   * Reads the `(` of a group or a call and counts it toward the depth limit.
   */
  private open(): void {
    const t = this.peek(0);
    this.depth++;
    if (this.depth > this.depthLimit) {
      throw new FilterSyntaxError(
        'NESTING_TOO_DEEP',
        t.start,
        t.end,
        `parentheses nest deeper than the limit of ${this.depthLimit}`,
      );
    }
    this.next++;
  }

  /** Parses an expression in parentheses. */
  private group(): Operand {
    const start = this.peek(0).start;
    this.open();
    this.skipWhitespace();
    const e = this.expression();
    this.skipWhitespace();
    const t = this.peek(0);
    if (t.kind !== TokenKind.RIGHT_PAREN) {
      throw unexpected(t);
    }
    this.next++;
    this.depth--;
    return operand(e.node, start, t.end);
  }

  /**
   * Parses a comparable and an optional comparator and argument after it.
   */
  private restriction(): Operand {
    const left = this.comparable(this.peek(0), this.next + 1);
    const k = this.peek(0).kind === TokenKind.WHITESPACE ? 1 : 0;
    const comparator = this.peek(k);
    if (comparator.kind !== TokenKind.COMPARATOR) {
      return left;
    }
    this.next += k + 1;
    this.skipWhitespace();
    const right = this.argument();
    return operand(
      {
        kind: 'restriction',
        start: left.start,
        end: right.end,
        comparable: left.node,
        // The lexer makes a COMPARATOR token only for a comparator.
        comparator: comparator.value as Comparator,
        argument: right.node,
      },
      left.start,
      right.end,
    );
  }

  /**
   * Parses the argument of a restriction or a call. A `-` that a digit follows
   * directly starts a TEXT there, such as `-30`.
   */
  private argument(): Operand {
    const t = this.peek(0);
    if (t.kind === TokenKind.LEFT_PAREN) {
      return this.group();
    }
    if (t.kind === TokenKind.MINUS) {
      const next = this.peek(1);
      if (next.kind !== TokenKind.TEXT || !/^[0-9]/.test(next.value)) {
        throw new FilterSyntaxError(
          'UNEXPECTED_TOKEN',
          t.start,
          t.end,
          'a "-" in an argument must be followed by a digit',
        );
      }
      const merged: Token = {
        kind: TokenKind.TEXT,
        value: '-' + next.value,
        start: t.start,
        end: next.end,
      };
      return this.comparable(merged, this.next + 2);
    }
    return this.comparable(t, this.next + 1);
  }

  /**
   * Parses a member, a value, or a call. The token `first` starts it, and
   * `after` is the index of the token after `first`.
   *
   * The parts joined by dots come first. When `(` follows them directly, they
   * are the name of a call, and otherwise they are a member or a value.
   */
  private comparable(
    first: Token,
    after: number,
  ): Operand<TextNode | StringNode | MemberNode | CallNode> {
    if (!isPart(first)) {
      throw unexpected(first);
    }
    const parts = [first];
    let i = after;
    while (this.at(i).kind === TokenKind.DOT && isPart(this.at(i + 1))) {
      parts.push(this.at(i + 1));
      i += 2;
    }
    if (this.at(i).kind === TokenKind.LEFT_PAREN) {
      this.next = i;
      return this.call(parts);
    }
    if (first.kind === TokenKind.KEYWORD) {
      throw unexpected(first);
    }
    if (this.at(i).kind === TokenKind.DOT) {
      throw unexpected(this.at(i + 1));
    }
    this.next = i;
    const value = valueNode(first);
    if (parts.length === 1) {
      return operand(value, first.start, first.end);
    }
    const end = parts[parts.length - 1]?.end ?? first.end;
    return operand(
      {
        kind: 'member',
        start: first.start,
        end,
        value,
        fields: parts.slice(1).map(valueNode),
      },
      first.start,
      end,
    );
  }

  /**
   * Parses the arguments of a call whose name has the given parts. The next
   * token is the `(` after the name.
   */
  private call(parts: readonly Token[]): Operand<CallNode> {
    for (const part of parts) {
      if (part.kind === TokenKind.STRING) {
        throw unexpected(part);
      }
    }
    this.open();
    const args: Node[] = [];
    this.skipWhitespace();
    if (this.peek(0).kind !== TokenKind.RIGHT_PAREN) {
      for (;;) {
        args.push(this.argument().node);
        this.skipWhitespace();
        const t = this.peek(0);
        if (t.kind === TokenKind.RIGHT_PAREN) {
          break;
        }
        if (t.kind !== TokenKind.COMMA) {
          throw unexpected(t);
        }
        this.next++;
        this.skipWhitespace();
      }
    }
    const start = parts[0]?.start ?? 0;
    const end = this.peek(0).end;
    this.next++;
    this.depth--;
    return operand(
      {
        kind: 'call',
        start,
        end,
        name: parts.map(part => part.value).join('.'),
        arguments: args,
      },
      start,
      end,
    );
  }
}

/** Returns an operand. */
function operand<T extends Node>(
  node: T,
  start: number,
  end: number,
): Operand<T> {
  return {node, start, end};
}

/**
 * Returns the only operand, or an operand whose node of the given kind joins
 * the operands.
 */
function join(
  kind: 'and' | 'sequence' | 'or',
  operands: readonly Operand[],
): Operand {
  const [first] = operands;
  const last = operands[operands.length - 1];
  if (first === undefined || last === undefined) {
    throw new Error('an operation needs operands');
  }
  if (operands.length === 1) {
    return first;
  }
  const nodes = operands.map(o => o.node);
  return operand(
    {kind, start: first.start, end: last.end, operands: nodes},
    first.start,
    last.end,
  );
}

/** Returns the node of a TEXT, a STRING, or a keyword. */
function valueNode(t: Token): TextNode | StringNode {
  return {
    kind: t.kind === TokenKind.STRING ? 'string' : 'text',
    start: t.start,
    end: t.end,
    value: t.value,
  };
}

/** Returns whether a token can be a part of a member or a function name. */
function isPart(t: Token): boolean {
  return (
    t.kind === TokenKind.TEXT ||
    t.kind === TokenKind.STRING ||
    t.kind === TokenKind.KEYWORD
  );
}

/**
 * Returns the error for a token that the grammar does not allow at its place.
 */
function unexpected(t: Token): FilterSyntaxError {
  if (t.kind === TokenKind.END) {
    return new FilterSyntaxError(
      'UNEXPECTED_END',
      t.start,
      t.end,
      'unexpected end of the filter',
    );
  }
  let what: string;
  switch (t.kind) {
    case TokenKind.WHITESPACE:
      what = 'whitespace';
      break;
    case TokenKind.STRING:
      what = 'string';
      break;
    case TokenKind.TEXT:
      what = 'text';
      break;
    case TokenKind.KEYWORD:
      what = `keyword ${t.value}`;
      break;
    default:
      what = JSON.stringify(t.value);
  }
  return new FilterSyntaxError(
    'UNEXPECTED_TOKEN',
    t.start,
    t.end,
    `unexpected ${what}`,
  );
}
