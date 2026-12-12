# aip160

Go and TypeScript libraries that parse and format [AIP-160] filter expressions.
AIP-160 is the _API Improvement Proposal_ (_AIP_) that defines the filtering
language of list requests in Google APIs. Both libraries run the same
conformance tests, so that they accept the same filters, report the same
errors, and write the same canonical forms.

Both libraries follow the [filter syntax specification](docs/spec.md), which
decides what AIP-160 leaves open and defines the canonical form of a filter.
The project has no releases.

[AIP-160]: https://google.aip.dev/160

<a id="layout"></a>

## Repository layout

Path           | Content
-------------- | ----------------------------------------------------------------
`go/filter/`   | The Go package `github.com/kon72/aip160/go/filter`
`javascript/`  | The TypeScript package `aip160`
`conformance/` | The test data that both libraries run, and the differential test
`docs/`        | The filter syntax specification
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
