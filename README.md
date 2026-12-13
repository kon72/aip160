# aip160

Go and TypeScript libraries that parse and format [AIP-160] filter expressions.
AIP-160 is the _API Improvement Proposal_ (_AIP_) that defines the filtering
language of list requests in Google APIs. Both libraries run the same
conformance tests, so that they accept the same filters, report the same
errors, and write the same canonical forms.

Both libraries follow the [filter syntax specification](docs/spec.md), which
decides what AIP-160 leaves open and defines the canonical form of a filter.

To try a filter in your browser, open the [playground]. It shows whether the
TypeScript package accepts the filter, and it shows the canonical form and the
tree of the filter.

The two packages share one version number, and the [releases page][releases]
lists the changes of each version. Until version 1.0.0, an incompatible change
raises the second number, as in 0.2.0.

[AIP-160]: https://google.aip.dev/160
[playground]: https://kon72.github.io/aip160/
[releases]: https://github.com/kon72/aip160/releases

<a id="go"></a>

## Go package

The package needs Go 1.26 or later. To add it to your module, run the following
command:

```shell
go get github.com/kon72/aip160/go/filter
```

`Parse` returns the tree of a filter, and `Format` writes the canonical form of
a tree:

```go
package main

import (
	"fmt"

	"github.com/kon72/aip160/go/filter"
)

func main() {
	f, err := filter.Parse("package=com.google")
	if err != nil {
		// The error is a *filter.SyntaxError, which has a code and a span.
		fmt.Println(err)
		return
	}
	fmt.Println(filter.Format(f)) // package = com.google
}
```

For the nodes of a tree, the limits of a parse, and more examples, see the
[package documentation][go-doc].

[go-doc]: https://pkg.go.dev/github.com/kon72/aip160/go/filter

<a id="typescript"></a>

## TypeScript package

The package needs Node.js 22 or later, and it also runs in browsers. To install
it, run the following command:

```shell
npm install aip160
```

`parse` and `format` do the same as the Go functions:

```ts
import {format, parse} from 'aip160';

console.log(format(parse('package=com.google'))); // package = com.google
```

For the nodes of a tree, the errors, and the limits of a parse, see the
[README of the package](javascript/README.md).

<a id="conformance"></a>

## Conformance tests

The conformance tests are JSON files that do not depend on a programming
language, so another implementation of AIP-160 can run them too. Each
[release][releases] has an archive of the tests and the specification.
[The conformance README](conformance/README.md) describes the file format and
what a test runner does.

<a id="layout"></a>

## Repository layout

Path           | Content
-------------- | ----------------------------------------------------------------
`go/filter/`   | The Go package `github.com/kon72/aip160/go/filter`
`javascript/`  | The TypeScript package `aip160`
`conformance/` | The test data that both libraries run, and the differential test
`docs/`        | The filter syntax specification
`playground/`  | The playground, which GitHub Pages serves
`tools/`       | The format targets, the lint targets, and the fuzzing scripts

<a id="development"></a>

## Development

You need [Bazelisk] and Git. Bazel downloads the Go and Node.js toolchains and
every formatter and linter.

```shell
bazel test //...
```

This command builds both libraries, runs their tests, and runs every format and
lint check. For the rest of the workflow, which includes formatting, fuzzing,
and the editor setup, see [Contribute to aip160](CONTRIBUTING.md).

[Bazelisk]: https://github.com/bazelbuild/bazelisk

<a id="license"></a>

## License

[Apache License 2.0](LICENSE)
