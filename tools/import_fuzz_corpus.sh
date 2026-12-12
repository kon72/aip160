#!/bin/bash
# Copyright 2026 Taisei Kon
# SPDX-License-Identifier: Apache-2.0
#
# Copies the fuzz corpus from the Go build cache to the testdata/fuzz
# directories of the packages. `go test -fuzz` stores the inputs that it finds
# in the cache. After the copy, the seed corpus tests and the differential test
# replay those inputs.
#
# Usage:
#   tools/import_fuzz_corpus.sh
#
# Do not commit the whole corpus. Commit only the inputs that reproduce a
# failure.

set -euo pipefail

main() {
  cd "$(dirname "${BASH_SOURCE[0]}")/.."

  local module
  module="$(go list -m)"
  local cache
  cache="$(go env GOCACHE)/fuzz/${module}"
  if [[ ! -d "${cache}" ]]; then
    echo "The Go build cache has no fuzz corpus for ${module}."
    return
  fi

  # The cache holds one directory for each fuzz target, at the path
  # PACKAGE/TARGET under the module path.
  local count=0
  local file
  local target_dir
  local dest
  while IFS= read -r -d '' file; do
    target_dir="$(dirname "${file#"${cache}/"}")"
    dest="$(dirname "${target_dir}")/testdata/fuzz/$(basename "${target_dir}")"
    mkdir -p "${dest}"
    cp "${file}" "${dest}/"
    count=$((count + 1))
  done < <(find "${cache}" -type f -print0 || true)
  echo "Copied ${count} corpus files."
}

main "$@"
