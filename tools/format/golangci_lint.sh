#!/bin/bash
# Copyright 2026 Taisei Kon
# SPDX-License-Identifier: Apache-2.0
#
# Runs golangci-lint with the go command of the Bazel Go SDK first on PATH.
# golangci-lint and some of its formatters run `go`. Without this script, the
# format target depends on the go command of the machine, which can be missing.
#
# This file is a template. Bazel replaces the two names in braces with runfiles
# paths, and the launcher of the sh_binary target provides rlocation.

set -euo pipefail

go="$(rlocation '{{GO}}')"
golangci_lint="$(rlocation '{{GOLANGCI_LINT}}')"

PATH="$(dirname "${go}"):${PATH}"
exec "${golangci_lint}" "$@"
