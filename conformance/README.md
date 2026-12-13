# AIP-160 conformance tests

This directory holds test data for libraries that parse and format [AIP-160]
filter expressions. The data is JSON, so it does not depend on a programming
language. The Go and TypeScript libraries in this repository run every test, and
another implementation can run the same files. The [filter syntax specification]
decides the expected results.

The tests and their file format are a draft, like the specification.

[AIP-160]: https://google.aip.dev/160
[filter syntax specification]: ../docs/spec.md

<a id="layout"></a>

## Directory layout

Path                           | Content
------------------------------ | ---------------------------------------------------
`testdata/`                    | The test files, one for each suite
`schema/test_file.schema.json` | The JSON Schema of a test file
`conformance.go`               | The Go package that embeds and loads the test files
`coverage_test.go`             | The test that checks that each rule has a test
`differential_test.go`         | The test that compares the two libraries

<a id="file-format"></a>

## Test file format

A test file holds one suite. The following example has two tests of the suite
`parse/strings`, one for a valid filter and one for an invalid filter:

```json
{
  "suite": "parse/strings",
  "tests": [
    {
      "name": "string_argument",
      "rules": ["STRING-7"],
      "filter": "a = \"foo\"",
      "tree": {
        "kind": "filter",
        "expression": {
          "kind": "restriction",
          "start": 0,
          "end": 9,
          "comparable": {"kind": "text", "start": 0, "end": 1, "value": "a"},
          "comparator": "=",
          "argument": {"kind": "string", "start": 4, "end": 9, "value": "foo"}
        }
      }
    },
    {
      "name": "unterminated_double_quoted_string",
      "rules": ["STRING-5"],
      "filter": "a = \"foo",
      "error": {"code": "UNTERMINATED_STRING", "start": 4, "end": 8}
    }
  ]
}
```

The specification defines the JSON encoding of a tree in [TREE-5], the canonical
form in [CANON-1], and the error codes and their spans in [ERROR-1].

Property              | Type    | Description
--------------------- | ------- | ------------------------------------------------------------------------
`suite`               | String  | The path of the file under `testdata/`, without the `.json` extension
`tests`               | Array   | The tests of the suite, of which there is at least one
`tests[].name`        | String  | The name of the test, which is unique within the suite
`tests[].rules`       | Array   | The identifiers of the rules in the specification that the test checks
`tests[].filter`      | String  | The filter to parse
`tests[].filterUtf8`  | String  | The filter as UTF-8 bytes in hexadecimal, such as `61 FF 62`
`tests[].filterUtf16` | String  | The filter as UTF-16 code units in hexadecimal, such as `0061 D800 0062`
`tests[].lengthLimit` | Integer | The length limit of the parse
`tests[].depthLimit`  | Integer | The depth limit of the parse
`tests[].tree`        | Object  | The tree of the filter
`tests[].canonical`   | String  | The canonical form of the filter
`tests[].error`       | Object  | The error that parsing reports
`tests[].error.code`  | String  | The error code
`tests[].error.start` | Integer | The start of the span of the error
`tests[].error.end`   | Integer | The end of the span of the error

The format has these rules:

*   A test has exactly one of `filter`, `filterUtf8`, and `filterUtf16`. It has
    `filterUtf8` only for bytes that are not valid UTF-8, which a JSON string
    cannot hold, and `filterUtf16` only for code units with a lone surrogate,
    which JSON parsers decode in different ways. Such a filter is invalid
    ([CHAR-1]), so the test has `error`.
*   A test can set the limits of [LIMIT-1] and [LIMIT-2] for its parse in
    `lengthLimit` and `depthLimit`, each a positive integer. A limit that the
    test leaves out has its default. A test of a limit sets a low limit, so that
    its filter stays short.
*   A test has `tree` when the filter is valid and `error` when the filter is
    invalid. It never has both. It can have `canonical` only with `tree`.
*   Positions in a tree and the span of an error count characters from the
    start of the filter, so the numbers do not depend on how a language encodes
    strings. Each Unicode code point counts as one character, and so does each
    byte outside a valid UTF-8 sequence ([LIMIT-1]).
*   A suite name starts with `parse/`. Apart from that slash, a suite name or
    a test name uses only lowercase letters, digits, and the `_` character.
*   Each rule of the specification has at least one test, and `rules` names
    only rules that the specification defines. `coverage_test.go` checks
    both.
*   The ID of a test is the suite and the test name joined by a slash, such as
    `parse/strings/string_argument`.
*   A file has no properties other than the ones in the table and in [TREE-5].

[CANON-1]: ../docs/spec.md#canon-1
[CHAR-1]: ../docs/spec.md#char-1
[ERROR-1]: ../docs/spec.md#error-1
[LIMIT-1]: ../docs/spec.md#limit-1
[LIMIT-2]: ../docs/spec.md#limit-2
[TREE-5]: ../docs/spec.md#tree-5

<a id="runners"></a>

## Run the tests

Each library runs the tests in its own test framework:

Library    | Bazel                                                    | Without Bazel
---------- | -------------------------------------------------------- | ------------------------------------------
Go         | `bazel test //go/filter:filter_test`                     | `go test ./go/filter -run TestConformance`
TypeScript | `bazel test //javascript/filter:conformance_test_node24` | None

The TypeScript library has one such target for each of Node.js 22, 24, and 26.

Another implementation does not need the whole repository. Each [release] has
the archive `aip160-conformance-X.Y.Z.tar.gz`, where X.Y.Z is the version. The
archive holds `testdata/`, `schema/`, this README, and the specification, at
their paths in the repository, so the links in this README also work there.

A runner for another implementation follows the same rules as these two:

1.  Load every file under `testdata/`. Fail on a file that is not a test file
    and on a property or a suite kind that the runner does not recognize. A
    runner then cannot silently skip a new kind of test.
2.  Skip a test whose filter a string of the language cannot hold. The Go
    runner skips the tests with `filterUtf16`, because UTF-8 cannot encode a
    lone surrogate. The TypeScript runner skips the tests with `filterUtf8`.
3.  For each other test, parse the filter with the limits of the test.
4.  Convert the positions in a tree and the span of an error to characters.
    The Go library reports byte offsets, and the TypeScript library reports
    UTF-16 code unit offsets. Fail the test when an offset is inside a
    character, such as between the bytes of a UTF-8 sequence. A count of the
    characters before such an offset gives the position after the character,
    which can be the expected one.
5.  Compare the result with the test. When the test has `tree`, the parse must
    succeed, and the tree of the result must equal the property. When the test
    also has `canonical`, the canonical form of the result must equal it. When
    the test has `error`, the parse must fail with that code and span.
6.  Report each test by its ID, so that a person can select one test.

[release]: https://github.com/kon72/aip160/releases

<a id="expected-failures"></a>

## Expected-failure lists

Each library lists the tests that it fails:

*   `go/filter/testdata/expected_failures.txt`
*   `javascript/filter/testdata/expected_failures.txt`

A list has one test ID on each line, and a comment starts with `#`. The runners
treat a list as follows:

*   A listed test must fail. When it passes, the runner fails until you remove
    the line.
*   A line that names no test fails the runner.

Both lists must be empty at every release.

<a id="differential-test"></a>

## Differential test

The differential test sends the same filters to a Go program and a TypeScript
program and compares the answers. It catches a difference between the libraries
even when the test data expects neither answer. Run it with the following
command:

```shell
bazel test //conformance:conformance_test
```

The filters are every `filter` in the test data, each with the limits that its
test sets, and every input in the committed Go fuzz corpus under
`go/filter/testdata/fuzz/`. The test leaves out the tests with `filterUtf8` or
`filterUtf16` and each corpus input that is not valid UTF-8, because JSON cannot
carry such input to both programs. Only Bazel builds the two programs, so the
test skips itself under `go test`. On Windows, Bazel does not build the
TypeScript program, so the test does not run there.

<a id="testee-protocol"></a>

### Testee protocol

A _testee_ is a program that parses filters on request. It reads one JSON object
from each line of standard input and writes one JSON object to standard output
for it, in the same order.

A request holds a filter, and it can hold `lengthLimit` and `depthLimit`, which
set the limits of the parse as in a test file. A response holds the tree and the
canonical form of a valid filter, or the syntax error of an invalid filter.
The tree has the encoding of [TREE-5], and the positions in the tree and the
span of the error count Unicode code points.

For example, a testee reads the following requests:

```json
{"filter": ""}
{"filter": "a)"}
{"filter": "a.b.c", "lengthLimit": 3}
```

It writes the following responses:

```json
{"tree": {"kind": "filter"}, "canonical": ""}
{"error": {"code": "UNEXPECTED_TOKEN", "start": 1, "end": 2}}
{"error": {"code": "FILTER_TOO_LONG", "start": 3, "end": 5}}
```

A testee exits with status 0 after the last request. When it cannot read a
request, it writes a message to standard error and exits with another status.

The testees of this repository are `go/internal/testee` and
`javascript/filter/testing/testee.ts`.

<a id="add-test"></a>

## Add a test

1.  Add the test to a file under `testdata/`, or create a file. A file at
    `testdata/parse/NAME.json` holds the suite `parse/NAME`. List the rules of
    the specification that the test checks in `rules`.
2.  Run `bazel run //:gazelle` when you create a file, because the Go library
    lists the files that it embeds.
3.  Run both runners. When a library fails the test, add the test ID to its
    expected-failure list with a comment that gives the reason.
