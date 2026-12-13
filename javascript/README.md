# aip160

A TypeScript parser and printer for [AIP-160] filter expressions, the filtering
language that Google APIs use in list requests. The package has no runtime
dependencies and uses no Node.js API, so it also runs in browsers.

The package follows the [filter syntax specification], which decides what
AIP-160 leaves open and defines the canonical form of a filter. The
[repository] also has a Go package, and both packages pass the same conformance
tests. To try a filter in your browser, open the [playground].

<a id="install"></a>

## Install

```shell
npm install aip160
```

The package contains ECMAScript modules only and needs Node.js 22 or later. It
includes its type declarations.

<a id="usage"></a>

## Usage

```ts
import {FilterSyntaxError, parse} from 'aip160';

try {
  const filter = parse('a < 10 OR a >= 100');
  console.log(filter.expression?.kind); // or
} catch (err: unknown) {
  if (err instanceof FilterSyntaxError) {
    console.error(`${err.code} from ${err.start} to ${err.end}`);
  } else {
    throw err;
  }
}
```

`parse` returns a `Filter`, whose `expression` is the root node of the tree.
The empty filter has no expression. Each node has a `kind`, such as `or` or
`restriction`, and a span from `start` to `end`. When the input is not a valid
filter, `parse` throws a `FilterSyntaxError`. The error has a stable `code` and
a span from `start` to `end`. Both spans count UTF-16 code units from the start
of the input. The specification lists the codes in [ERROR-1].

`format` returns the canonical form of a filter: a filter with the same tree,
written in one way. For example, `format(parse('package=com.google'))` returns
`package = com.google`. `format` ignores the spans, so a program can also build
a tree and format it. It writes the value of a `text` node as is and quotes the
value of a `string` node, so such a program must put arbitrary text, such as
user input, in a `string` node.

<a id="nodes"></a>

### Nodes

A tree has nine kinds of nodes, and the `kind` of a node determines which
properties the node has. The following function returns the nodes directly below
a node:

```ts
import {type Node, parse} from 'aip160';

function children(node: Node): readonly Node[] {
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
  }
}

const {expression} = parse('a b AND c AND d');
if (expression !== undefined) {
  console.log(children(expression).map(child => child.kind));
  // ['sequence', 'text', 'text']
}
```

<a id="limits"></a>

### Limits

`parse` rejects a filter that is longer than 100,000 Unicode code points or
that nests parentheses deeper than 250 levels. The options `lengthLimit` and
`depthLimit` change these limits:

```ts
import {parse} from 'aip160';

parse('a.b.c', {lengthLimit: 3}); // Throws an error with FILTER_TOO_LONG.
```

<a id="versions"></a>

## Versions

The [releases page] of the repository lists the changes of each version. Until
version 1.0.0, an incompatible change raises the second number, as in 0.2.0.

<a id="license"></a>

## License

[Apache License 2.0](https://www.apache.org/licenses/LICENSE-2.0)

[AIP-160]: https://google.aip.dev/160
[ERROR-1]: https://github.com/kon72/aip160/blob/main/docs/spec.md#error-1
[filter syntax specification]: https://github.com/kon72/aip160/blob/main/docs/spec.md
[playground]: https://kon72.github.io/aip160/
[releases page]: https://github.com/kon72/aip160/releases
[repository]: https://github.com/kon72/aip160
