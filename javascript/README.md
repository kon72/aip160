# aip160

A TypeScript parser and printer for [AIP-160] filter expressions, the filtering
language that Google APIs use in list requests. The package has no runtime
dependencies and uses no Node.js API, so it also runs in browsers.

The package follows the [filter syntax specification], which decides what
AIP-160 leaves open and defines the canonical form of a filter.

<a id="install"></a>

## Install

```shell
npm install aip160
```

The package contains ECMAScript modules only and needs Node.js 22 or later.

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
of the input.

`format` returns the canonical form of a filter: a filter with the same tree,
written in one way. For example, `format(parse('package=com.google'))` returns
`package = com.google`. `format` ignores the spans, so a program can also build
a tree and format it. It writes the value of a `text` node as is and quotes the
value of a `string` node, so such a program must put arbitrary text, such as
user input, in a `string` node.

<a id="license"></a>

## License

[Apache License 2.0](https://www.apache.org/licenses/LICENSE-2.0)

[AIP-160]: https://google.aip.dev/160
[filter syntax specification]: https://github.com/kon72/aip160/blob/main/docs/spec.md
