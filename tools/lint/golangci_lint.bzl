# Copyright 2026 Taisei Kon
# SPDX-License-Identifier: Apache-2.0

"""A lint aspect that runs golangci-lint on a Go target.

golangci-lint loads packages through a library that runs `go list`, and a Bazel
action has no module cache and no network. The lint action sets
GOPACKAGESDRIVER, so the library runs //tools/lint/gopackagesdriver in place of
`go list`. That program answers from the files that rules_go builds for the
target and its dependencies.

golangci-lint learns the Go version of a module only from `go list`. With a
driver, it checks each file at the Go version that built golangci-lint, so a
check that depends on the version in go.mod can give a different result.

The aspect reads GoPkgInfo and GoStdLib, which rules_go does not document.
"""

# GoStdLib is the only route to the compiled standard library.
# buildifier: disable=bzl-visibility
load("@rules_go//go/private:providers.bzl", "GoStdLib")
load(
    "@rules_go//go/tools/gopackagesdriver:aspect.bzl",
    "GoPkgInfo",
    "go_pkg_info_aspect",
)

_GO_TOOLCHAIN = "@rules_go//go:toolchain"
_MNEMONIC = "GolangciLint"
_RULE_KINDS = ["go_binary", "go_library", "go_test"]

# The first argument is the GOROOT directory, the second one is the report file,
# and the others are the golangci-lint command. golangci-lint asks the go
# command for its environment, and it runs that command only from an absolute
# directory of PATH. It keeps its caches in the home directory, or in the local
# application data directory on Windows, and a lock file in the temporary
# directory, so each action gives it a new one for both.
_COMMAND = """\
tmp="$(mktemp -d)" || exit 1
trap 'rm -rf "$tmp"' EXIT
export HOME="$tmp" LOCALAPPDATA="$tmp" TMPDIR="$tmp" TMP="$tmp" TEMP="$tmp"
export GOROOT="$PWD/$1" PATH="$PWD/$1/bin:$PATH"
report="$2"
shift 2
"$@" >"$report" 2>&1
echo "$?" >"$report.exit_code"
"""

def _golangci_lint_aspect_impl(target, ctx):
    if ctx.rule.kind not in _RULE_KINDS:
        return []

    name = "%s.%s" % (target.label.name, _MNEMONIC)
    toolchain = ctx.toolchains[_GO_TOOLCHAIN]
    sdk = toolchain.sdk
    pkg_info = target[GoPkgInfo]
    stdlib_archives = ctx.attr._stdlib[GoStdLib].libs

    # The arguments of the driver, which the comment in its main.go describes.
    manifest = ctx.actions.declare_file(name + ".manifest")
    manifest_args = ctx.actions.args()
    manifest_args.set_param_file_format("multiline")
    manifest_args.add("--root", str(target.label))
    manifest_args.add("--stdlib", pkg_info.stdlib_json_file)
    manifest_args.add_all(
        "--stdlib_archives",
        stdlib_archives,
        expand_directories = False,
        format_each = "%s/{}_{}".format(
            toolchain.default_goos,
            toolchain.default_goarch,
        ),
    )
    manifest_args.add_all(pkg_info.pkg_json_files)
    ctx.actions.write(manifest, manifest_args)

    report = ctx.actions.declare_file(name + ".out")
    exit_code = ctx.actions.declare_file(name + ".out.exit_code")
    args = ctx.actions.args()
    args.add(sdk.root_file.dirname)
    args.add(report)
    args.add(ctx.executable._golangci_lint)
    args.add("run")
    args.add("--config", ctx.file._config)
    ctx.actions.run_shell(
        arguments = [args],
        command = _COMMAND,
        env = {
            "GOARCH": toolchain.default_goarch,
            "GOOS": toolchain.default_goos,
            "GOPACKAGESDRIVER": ctx.executable._driver.path,
            "GOPACKAGESDRIVER_MANIFEST": manifest.path,
            # Keeps the go command off the network.
            "GOPROXY": "off",
        },
        inputs = depset(
            [ctx.file._config, manifest, pkg_info.stdlib_json_file, sdk.go],
            transitive = [
                pkg_info.compiled_go_files,
                pkg_info.export_files,
                pkg_info.pkg_json_files,
                pkg_info.stdlib_cache_dir,
                sdk.srcs,
                stdlib_archives,
            ],
        ),
        mnemonic = _MNEMONIC,
        outputs = [report, exit_code],
        progress_message = "Linting %{label} with golangci-lint",
        toolchain = _GO_TOOLCHAIN,
        tools = [ctx.executable._driver, ctx.executable._golangci_lint],
    )

    # The lint_test rule of rules_lint reads this output group.
    return [OutputGroupInfo(rules_lint_human = depset([report, exit_code]))]

def lint_golangci_lint_aspect(binary, config):
    """Creates a lint aspect that runs golangci-lint on a Go target.

    Args:
        binary: the label of the golangci-lint program.
        config: the label of the golangci-lint configuration file.

    Returns:
        An aspect for the lint_test function of rules_lint.
    """
    return aspect(
        implementation = _golangci_lint_aspect_impl,
        attrs = {
            "_config": attr.label(
                allow_single_file = True,
                default = config,
            ),
            "_driver": attr.label(
                cfg = "exec",
                default = Label("//tools/lint/gopackagesdriver"),
                executable = True,
            ),
            "_golangci_lint": attr.label(
                cfg = "exec",
                default = binary,
                executable = True,
            ),
            "_stdlib": attr.label(
                default = Label("@rules_go//:stdlib"),
                providers = [GoStdLib],
            ),
        },
        requires = [go_pkg_info_aspect],
        toolchains = [_GO_TOOLCHAIN],
    )
