# Contribute to aip160

This guide describes how to build, test, format, and lint the repository, which
style rules a change follows, and how a release happens.

<a id="setup"></a>

## Set up your machine

Install Git and [Bazelisk]. Bazel downloads everything else: the Go SDK,
Node.js, pnpm, and the formatters and linters.

On Windows, turn on Developer Mode or run Bazel as an administrator, so that
Bazel can create symbolic links, as [Using Bazel on Windows] describes. There,
`bazel test //...` skips the TypeScript tests and
`//conformance:conformance_test`, because the compile of the TypeScript tests
needs the Bazel sandbox, which Windows does not have. The TypeScript tests
therefore run only on Linux and macOS. Bazel also skips the ESLint check, the
golangci-lint check, and the Starlark format check, which CI runs on Linux, and
`bazel run //:bazel_env` does not work.

To use the pinned tools from your shell and your editor, run the following
command:

```shell
bazel run //:bazel_env
```

The command links the tools under `tools/.bazel_env/bin`. If you use [direnv],
run `direnv allow` once, and the `.envrc` file puts that directory on `PATH`.
The commands in this guide assume that the tools are on `PATH`. You can also use
your own installations of Go 1.26 or later and of Node.js 22 or later.

[Bazelisk]: https://github.com/bazelbuild/bazelisk
[direnv]: https://direnv.net/
[Using Bazel on Windows]: https://bazel.build/configure/windows#symlink

<a id="build-and-test"></a>

## Build and test

Task                           | Command
------------------------------ | -------------------------------
Build and test everything      | `bazel test //...`
Test the Go code without Bazel | `go test ./...`
Build the playground           | `bazel build //playground:site`

`bazel test //...` runs the unit tests, the conformance tests, the differential
test, the format checks, and the lint checks.
[The conformance README](conformance/README.md) describes the test data, the
expected-failure lists, and the differential test.

Only Bazel builds and tests the TypeScript library. Each TypeScript test file
has one test target for each of Node.js 22, 24, and 26, and the name of the
target ends in the version, as in `//javascript/filter:filter_test_node22`.
`MODULE.bazel` pins the three releases.

The `package_test` targets in `//javascript` check the npm package as a user
gets it. They pack the package with npm, check the archive with `publint` and
`@arethetypeswrong/core`, install it in an empty project, and run the
conformance tests against the installed copy.

The playground in `playground/` is a web page that parses filters with the
TypeScript library. Its site target writes the page and the compiled modules to
`bazel-bin/playground/site`. To preview the page, serve that directory with a
local web server, such as the one of Python:

```shell
python3 -m http.server --directory bazel-bin/playground/site
```

Then open `http://localhost:8000/`. The `site_test` targets check that each
address in the page and each import of a module names a file of the site.

<a id="format-and-lint"></a>

## Format and lint

`bazel run //:format` formats every file in place. `bazel test //...` fails when
a file is not formatted or when a linter reports a problem.

Vale warnings do not fail the Bazel test. Only Vale errors do. To see the
warnings, run `vale sync` once, and then run the following command:

```shell
git ls-files | xargs vale
```

<a id="build-files"></a>

## Update the BUILD files

Gazelle writes the `BUILD.bazel` files of the Go packages. Run it after you add
or rename a Go file, change an import, or add a conformance data file:

```shell
bazel run //:gazelle
```

Gazelle does not add a new Go package to the lint test. List the `go_test`
target of the package in the `srcs` of `golangci_lint_test` in
`tools/lint/BUILD.bazel`, and give the target
`visibility = ["//tools/lint:__pkg__"]`. When the `go_test` has no `embed`
attribute, list the library too. Without these entries, golangci-lint skips the
package, and `bazel test //...` does not check its format. The lint tests stay
out of the library packages, so that a module that depends on aip160 can load
those packages without rules_lint.

The targets in `javascript/filter/BUILD.bazel` are handwritten. They find the
sources with `glob`, so they need no change for a new TypeScript file in that
directory.

Each package also has a handwritten `all_files` target that holds its files,
and its parent package lists that target. The tests that check every file take
their files from `//:all_files`. For a new package, add an `all_files` target to
it, and list the target in the parent package. For a new directory in the
repository root that has no `BUILD.bazel` file, add the directory to
`//:all_files`. `//tools:all_files_test` fails when Git has a file that
`//:all_files` lacks.

<a id="dependencies"></a>

## Change a dependency

Dependency                  | Where the version lives                                              | After a change
--------------------------- | -------------------------------------------------------------------- | ---------------------------------------------
Bazel                       | `.bazelversion`                                                      | `bazel run //tools:preset.update`
Bazel rule sets, Node.js    | `MODULE.bazel`                                                       | `bazel mod tidy`
Go SDK, Go packages         | `go.mod`                                                             | `bazel mod tidy`, then `bazel run //:gazelle`
npm packages, pnpm          | `package.json`, `javascript/package.json`, `playground/package.json` | `pnpm install`
Tools from release binaries | `tools/multitool.lock.json`                                          | None
Vale style package          | `MODULE.bazel` and `.vale.ini`                                       | `vale sync`
GitHub Actions              | The `uses` lines in `.github/workflows/`                             | None

Commit the files that these commands update. CI fails when one of them is stale.

When you update Vale in `tools/multitool.lock.json`, also update the Vale
grammars in `MODULE.bazel`.

<a id="fuzzing"></a>

## Fuzz the parsers

`tools/fuzz.sh` runs each Go fuzz target for 10 seconds, or for the time that
you pass, such as `1m`. When a target fails, `go test` writes the failing input
under `testdata/fuzz/`. Commit that file with the fix, so that `bazel test`
replays it. `tools/import_fuzz_corpus.sh` copies the inputs that the fuzzer
found to the same directories, so that the tests replay them. Do not commit the
whole corpus.

For the TypeScript property tests, the `AIP160_PROPERTY_RUNS` variable sets the
number of inputs for each property, and the default is 100:

```shell
bazel test --test_env=AIP160_PROPERTY_RUNS=100000 \
  //javascript/filter:property_test_node24
```

<a id="style"></a>

## Follow the style rules

The code follows the Google [Go style guide][go-style],
[TypeScript style guide][ts-style], [JSON style guide][json-style],
[Markdown style guide][md-style], and [Shell style guide][sh-style]. Comments
and documentation follow the
[Google developer documentation style guide][dev-docs].

Two rules of this repository come before the guides:

*   A line has at most 80 columns, except a line of Go code or a Go directive.
*   A tab counts as 2 columns.

Prettier wraps TypeScript, JavaScript, and JSON code, but not comments or
strings, and markdownlint-cli2 reports a long line in a Markdown file. Keep the
other lines to the limit by hand.

The repository deviates from the guides in two places:

*   Go line length: the Go guide sets no line limit and advises against
    splitting a line before an indentation change, such as in a function
    declaration. In this repository, a comment has at most 80 columns. A line of
    code or a directive, such as `//nolint`, should have at most 120 columns,
    but no check enforces that limit. When a line of code is too long, refactor
    the code or split the line.
*   JSON property names: a file whose schema belongs to a tool, such as
    `package.json`, keeps that tool's names.

Every source file of a type that addlicense knows starts with a license header,
which a test checks. addlicense skips the other types, such as JSON, Markdown,
and `.bazelrc`. Copy the header from an existing file of the same type.

[go-style]: https://google.github.io/styleguide/go/
[ts-style]: https://google.github.io/styleguide/tsguide.html
[json-style]: https://google.github.io/styleguide/jsoncguide.html
[md-style]: https://google.github.io/styleguide/docguide/style.html
[sh-style]: https://google.github.io/styleguide/shellguide.html
[dev-docs]: https://developers.google.com/style

<a id="json-configuration"></a>

### JSON configuration files

The JSON guide forbids comments, so the JSON configuration files have none. The
explanations are here:

File                                    | Notes
--------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------
`.prettierrc.json`                      | The four options come from gts, the Google TypeScript style package
`package.json`                          | Holds the development tools. The ESLint report format of rules_lint needs `chalk`, and `packageManager` carries the hash that Bazel checks.
`javascript/tsconfig-build.json`        | Compiles the library alone, without the Node.js types, so that it cannot use a Node.js API. Bazel builds the npm package with it.
`javascript/tsconfig-test.json`         | Adds the Node.js types and the test sources. Bazel compiles the tests with it.
`javascript/tsconfig.json`              | Editors and ESLint read this file. With `noEmit`, `tsc -p javascript` checks the types and writes no file.
`playground/package.json`               | Makes the playground a package of the pnpm workspace, so that its tests get the Node.js types.
`playground/tsconfig-build.json`        | Adds the DOM types to `javascript/tsconfig-build.json` for the modules of the page. Bazel builds the site with it.
`playground/tsconfig-test.json`         | Adds the Node.js types and the test sources. Bazel compiles the tests with it.
`playground/tsconfig.json`              | Editors and ESLint read this file. With `noEmit`, `tsc -p playground` checks the types and writes no file.
`.github/release-please-config.json`    | The `go` release type writes only the changelog, so `extra-files` names `javascript/package.json` for the version of the npm package. `initial-version` makes the first release 0.1.0, and `bump-minor-pre-major` keeps an incompatible change below version 1.0.0.
`.github/.release-please-manifest.json` | Holds the version of the last release, which release-please updates in the release pull request.

<a id="vscode"></a>

## Optional: Set up VS Code

1.  Open the repository folder, and install the recommended extensions when VS
    Code offers them.
2.  Run `bazel run //:bazel_env`. The workspace settings point to the tools in
    `tools/.bazel_env/bin`.
3.  Run `pnpm install`. The ESLint extension, the Prettier extension, and the
    TypeScript language service load their packages from `node_modules`.
4.  Run `vale sync`. The Vale extension reads the style package from
    `.vale/styles`, and Git ignores the downloaded files.

<a id="ci"></a>

## Continuous integration

`.github/workflows/ci.yaml` runs on every pull request and on every push to the
`main` branch. Besides `bazel test //...` on Linux, macOS, and Windows, it runs
`golangci-lint run`, a short fuzz run, and the Go tests without Bazel on two Go
versions.

Every night, `.github/workflows/fuzz.yaml` fuzzes the Go targets for longer,
runs the property tests with more inputs, and opens an issue when it fails.

On every push to `main`, `.github/workflows/pages.yaml` builds and tests the
playground and publishes it to GitHub Pages, at
<https://kon72.github.io/aip160/>.

<a id="pull-requests"></a>

## Send a pull request

Before you send a pull request, do the following:

1.  To format every file, run `bazel run //:format`.
2.  To build and test everything, run `bazel test //...`.
3.  Write the commit messages and the title of the pull request in the
    [Conventional Commits] format, such as
    `feat: add Go and TypeScript libraries for AIP-160 filters`. The type of a
    commit decides whether the commit causes a release, as
    [Release a version](#release) describes.

[Conventional Commits]: https://www.conventionalcommits.org/en/v1.0.0/

<a id="release"></a>

## Release a version

The Go package and the npm package share one version, and
`.github/workflows/release.yaml` releases them together:

1.  On every push to `main`, [release-please] updates the release pull request.
    It takes the next version and the changelog from the commit messages since
    the last release. A `fix`, `perf`, or `revert` commit raises the patch
    version, and a `feat` commit raises the minor version. Until version
    1.0.0, a commit that marks an incompatible change, as in `feat!:`, also
    raises the minor version. A commit of another type, such as `docs`,
    `build`, or `ci`, causes no release.
2.  A maintainer approves the workflow runs of the release pull request, so
    that CI checks it. GitHub holds these runs back, because a workflow opened
    the pull request.
3.  A maintainer merges the release pull request. Both
    [expected-failure lists](conformance/README.md#expected-failures) must be
    empty at that time. The workflow then creates the tag `vX.Y.Z` and the
    GitHub release, publishes the npm package, asks the Go module proxy for the
    new version, and attaches the archive of the conformance tests to the
    release.

The tag is the release of the Go module. The workflow publishes the npm package
with `bazel run //javascript:pkg.publish`, and npm accepts it without a token,
because the package names the workflow as a [trusted publisher]. When the
publish job fails, fix the cause and run the job again.

`CHANGELOG.md` comes from release-please, so the formatter and the linters skip
that file. Do not edit it by hand.

[release-please]: https://github.com/googleapis/release-please
[trusted publisher]: https://docs.npmjs.com/trusted-publishers
