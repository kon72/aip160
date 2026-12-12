#!/bin/bash
# Copyright 2026 Taisei Kon
# SPDX-License-Identifier: Apache-2.0
#
# Fails when Git knows a file that //:all_files does not have. The tests that
# check every file of the workspace get their files from that target, so a file
# outside it would go unchecked.
#
# The test reads the source tree in place and lists the files with Git, so Bazel
# cannot sandbox or cache it.
#
# Usage:
#   all_files_test.sh MARKER FILE...
#
# Arguments:
#   MARKER  A runfile that links to a file in the workspace root.
#   FILE    A file of //:all_files, as a path from the workspace root.

set -euo pipefail

err() {
  echo "$*" >&2
}

main() {
  local marker
  marker="$(realpath "$1")"
  local workspace
  workspace="$(dirname "${marker}")"
  shift

  # Bazel writes "./" before a file in the root directory.
  local declared
  declared="$(printf '%s\n' "${@#./}" | LC_ALL=C sort)"

  cd "${workspace}"

  # The list holds tracked files and new files that Git does not ignore. A
  # deleted file stays in the index until someone stages the deletion.
  local listed=''
  local file
  while IFS= read -r -d '' file; do
    if [[ -f "${file}" ]]; then
      listed+="${file}"$'\n'
    fi
  done < <(git ls-files -z --cached --others --exclude-standard || true)
  if [[ -z "${listed}" ]]; then
    err "Git lists no files in ${workspace}."
    exit 1
  fi
  listed="$(printf '%s' "${listed}" | LC_ALL=C sort)"

  local missing
  missing="$(LC_ALL=C comm -13 <(echo "${declared}") <(echo "${listed}"))"
  if [[ -n "${missing}" ]]; then
    err "No all_files target has these files:"
    err "${missing}"
    err
    err "A new package needs an all_files target, and its parent package"
    err "lists that target. A new directory of the root package needs an"
    err "entry in //:all_files."
    exit 1
  fi
}

main "$@"
