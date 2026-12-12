/**
 * @license
 * Copyright 2026 Taisei Kon
 * SPDX-License-Identifier: Apache-2.0
 */

/**
 * @fileoverview The nodes of a parsed filter. The "Trees" section of the
 * specification in docs/spec.md defines them.
 */

/** The root of a parsed filter expression. */
export interface Filter {
  /** The node of the expression. The empty filter has none. */
  readonly expression?: Node;
}

/**
 * A node of the tree below the root. The property `kind` distinguishes the
 * kinds of nodes.
 */
export type Node =
  | AndNode
  | SequenceNode
  | OrNode
  | NotNode
  | RestrictionNode
  | MemberNode
  | CallNode
  | TextNode
  | StringNode;

/**
 * The offsets in the source, in UTF-16 code units, at which a node starts and
 * ends. A node covers its first token, its last token, and everything between
 * them. The parentheses of a group among its operands are inside the node, and
 * the parentheses of a group around the node are outside it.
 */
export interface Span {
  /** The offset at which the node starts. */
  readonly start: number;
  /** The offset at which the node ends. */
  readonly end: number;
}

/** Two or more operands joined by `AND`, such as `a b AND c AND d`. */
export interface AndNode extends Span {
  /** The kind of the node. */
  readonly kind: 'and';
  /** The nodes of the operands. */
  readonly operands: readonly Node[];
}

/**
 * Two or more operands with whitespace between them, such as
 * `New York Giants OR Yankees`.
 */
export interface SequenceNode extends Span {
  /** The kind of the node. */
  readonly kind: 'sequence';
  /** The nodes of the operands. */
  readonly operands: readonly Node[];
}

/** Two or more operands joined by `OR`, such as `a < 10 OR a >= 100`. */
export interface OrNode extends Span {
  /** The kind of the node. */
  readonly kind: 'or';
  /** The nodes of the operands. */
  readonly operands: readonly Node[];
}

/** A negation, such as `NOT (a OR b)` or `-file:".java"`. */
export interface NotNode extends Span {
  /** The kind of the node. */
  readonly kind: 'not';
  /** The operator of the negation. */
  readonly operator: 'NOT' | '-';
  /** The node of the negated operand. */
  readonly operand: Node;
}

/** The comparators of a restriction. */
export type Comparator = '<=' | '<' | '>=' | '>' | '!=' | '=' | ':';

/** A comparison, such as `msg != 'hello'`. */
export interface RestrictionNode extends Span {
  /** The kind of the node. */
  readonly kind: 'restriction';
  /** The node of the comparable. */
  readonly comparable: TextNode | StringNode | MemberNode | CallNode;
  /** The comparator. */
  readonly comparator: Comparator;
  /** The node of the argument. */
  readonly argument: Node;
}

/**
 * A value and one or more fields joined by dots, such as
 * `expr.type_map.1.type`.
 */
export interface MemberNode extends Span {
  /** The kind of the node. */
  readonly kind: 'member';
  /** The node of the value. */
  readonly value: TextNode | StringNode;
  /** The nodes of the fields. A keyword that is a field is a text node. */
  readonly fields: ReadonlyArray<TextNode | StringNode>;
}

/** A function call, such as `math.mem('30mb')`. */
export interface CallNode extends Span {
  /** The kind of the node. */
  readonly kind: 'call';
  /**
   * The function name, with its parts joined by `.`, such as `math.mem`.
   */
  readonly name: string;
  /** The nodes of the arguments. */
  readonly arguments: readonly Node[];
}

/** A TEXT, such as a field name or a number. */
export interface TextNode extends Span {
  /** The kind of the node. */
  readonly kind: 'text';
  /** The characters of the TEXT. */
  readonly value: string;
}

/** A STRING, a quoted value such as `'hello'`. Its span has the quotes. */
export interface StringNode extends Span {
  /** The kind of the node. */
  readonly kind: 'string';
  /** The value of the STRING, with each escape replaced by its character. */
  readonly value: string;
}
