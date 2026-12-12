#!/bin/bash
# Copyright 2026 Taisei Kon
# SPDX-License-Identifier: Apache-2.0
#
# Runs every Go fuzz target of the repository with the coverage-guided engine of
# `go test`. Bazel runs only the seed corpus of a fuzz target.
#
# Usage:
#   tools/fuzz.sh [FUZZTIME]
#
# Arguments:
#   FUZZTIME  How long each target runs, as a value for the -fuzztime flag of
#             `go test`. The default is 10s.
#
# When a target fails, `go test` writes the failing input to the testdata/fuzz
# directory of the package.

set -euo pipefail

err() {
  echo "$*" >&2
}

main() {
  local fuzztime="${1:-10s}"
  cd "$(dirname "${BASH_SOURCE[0]}")/.."

  local -a packages=()
  local pkg
  while IFS= read -r pkg; do
    packages+=("${pkg}")
  done < <(go list ./... || true)
  if [[ "${#packages[@]}" -eq 0 ]]; then
    err "go list found no packages."
    exit 1
  fi

  local count=0
  local targets
  local target
  for pkg in "${packages[@]}"; do
    # The output also has a status line for the package.
    targets="$(go test -list '^Fuzz' "${pkg}")"
    while IFS= read -r target; do
      if [[ "${target}" != Fuzz* ]]; then
        continue
      fi
      echo "Fuzzing ${target} in ${pkg} for ${fuzztime}"
      go test -run '^$' -fuzz "^${target}\$" -fuzztime "${fuzztime}" \
        "${pkg}" </dev/null
      count=$((count + 1))
    done <<<"${targets}"
  done

  if [[ "${count}" -eq 0 ]]; then
    err "No fuzz targets found."
    exit 1
  fi
}

main "$@"
