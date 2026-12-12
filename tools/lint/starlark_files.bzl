# Copyright 2026 Taisei Kon
# SPDX-License-Identifier: Apache-2.0

"""A rule that keeps the Starlark files of its sources.

On Windows, buildifier_test of buildifier_prebuilt 10.2.0 checks every file of
its srcs, and elsewhere it checks only the files with a Starlark name. With this
rule in between, it checks the same files on every platform.
"""

_EXTENSIONS = ["BUILD", "bazel", "bzl", "sky", "star"]
_NAMES = ["BUILD", "WORKSPACE", "WORKSPACE.bzlmod"]

def _starlark_files_impl(ctx):
    files = [
        f
        for f in ctx.files.srcs
        if f.extension in _EXTENSIONS or f.basename in _NAMES
    ]
    return [DefaultInfo(files = depset(files))]

starlark_files = rule(
    implementation = _starlark_files_impl,
    attrs = {
        "srcs": attr.label_list(allow_files = True),
    },
    doc = "Keeps the files of srcs that have the name of a Starlark file.",
)
