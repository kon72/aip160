# Copyright 2026 Taisei Kon
# SPDX-License-Identifier: Apache-2.0

"""Lint aspects and the test rules that run them.

A lint aspect visits the targets of one language and runs a linter on their
sources. A BUILD.bazel file turns the result into a test, for example:

    load(":linters.bzl", "eslint_test")

    eslint_test(
        name = "eslint_test",
        srcs = ["//javascript/filter"],
    )

The addlicense aspect visits a filegroup and checks the license header of each
file in it.

The Vale aspect visits a filegroup that has the lint-with-vale tag. Vale needs
the StylesPath directory of .vale.ini, where the vocabulary is. The lint action
has that directory only when the filegroup holds its files, as //:all_files
does.

The golangci-lint aspect lints one Go target in each action. A go_test that
embeds a go_library covers the files of both, so list the go_test alone. When
golangci-lint sees the library without its tests, the unused linter reports
each helper that only the tests call.

The ShellCheck aspect visits a filegroup and checks each file in it whose name
ends in .sh or .bash.
"""

load("@aspect_rules_lint//lint:eslint.bzl", "lint_eslint_aspect")
load("@aspect_rules_lint//lint:lint_test.bzl", "lint_test")
load("@aspect_rules_lint//lint:vale.bzl", "lint_vale_aspect")
load(":addlicense.bzl", "lint_addlicense_aspect")
load(":golangci_lint.bzl", "lint_golangci_lint_aspect")
load(":shellcheck.bzl", "lint_shellcheck_aspect")

addlicense = lint_addlicense_aspect(
    binary = Label("@multitool//tools/addlicense"),
    args = [
        # pnpm writes this file, so it has no header.
        "-ignore",
        "pnpm-lock.yaml",
    ],
)

license_test = lint_test(aspect = addlicense)

eslint = lint_eslint_aspect(
    binary = Label("//tools/lint:eslint"),
    configs = [
        Label("//:eslint_config"),
        # The project service of typescript-eslint reads these files.
        Label("//javascript:tsconfig"),
        Label("//playground:tsconfig"),
    ],
)

eslint_test = lint_test(aspect = eslint)

golangci_lint = lint_golangci_lint_aspect(
    binary = Label("@multitool//tools/golangci-lint"),
    config = Label("//:.golangci.yaml"),
)

golangci_lint_test = lint_test(aspect = golangci_lint)

shellcheck = lint_shellcheck_aspect(
    binary = Label("@aspect_rules_lint//lint:shellcheck_bin"),
    config = Label("//:.shellcheckrc"),
)

shellcheck_test = lint_test(aspect = shellcheck)

vale = lint_vale_aspect(
    binary = Label("@multitool//tools/vale"),
    config = Label("//:.vale.ini"),
    styles = Label("//tools/lint:vale_styles"),
    args = [
        "--minAlertLevel=error",
        "--no-wrap",
    ],
)

vale_test = lint_test(aspect = vale)
