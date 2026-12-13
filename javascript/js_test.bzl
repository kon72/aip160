# Copyright 2026 Taisei Kon
# SPDX-License-Identifier: Apache-2.0

"""A macro that defines a TypeScript test for each Node.js version."""

load("@aspect_rules_js//js:defs.bzl", _js_test = "js_test")

_NODE_VERSIONS = [
    "node22",
    "node24",
    "node26",
]

_NODE_PLATFORMS = {
    "@bazel_tools//src/conditions:darwin_arm64": "darwin_arm64",
    "@bazel_tools//src/conditions:darwin_x86_64": "darwin_amd64",
    "@bazel_tools//src/conditions:linux_aarch64": "linux_arm64",
    "@bazel_tools//src/conditions:linux_x86_64": "linux_amd64",
}

def js_test(name, **kwargs):
    """Defines a js_test of rules_js for each Node.js version.

    The name of a test ends in the name of its toolchain, as in
    filter_test_node22 for the name filter_test.

    Args:
        name: the start of the test names.
        **kwargs: the other attributes of each test.
    """
    for node in _NODE_VERSIONS:
        _js_test(
            name = "%s_%s" % (name, node),
            node_options = ["--enable-source-maps"],
            node_toolchain = select({
                condition: "@%s_%s//:toolchain" % (node, platform)
                for condition, platform in _NODE_PLATFORMS.items()
            }),
            target_compatible_with = select({
                "@platforms//os:windows": ["@platforms//:incompatible"],
                "//conditions:default": [],
            }),
            **kwargs
        )
