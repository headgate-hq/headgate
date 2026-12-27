#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
#
# Runs the tests and fails when a statement in internal/ is not covered.
# Arguments are passed to go test, for example: check-coverage.sh -race
set -euo pipefail

profile=$(mktemp)
trap 'rm -f "$profile"' EXIT

go test "$@" -coverpkg=./internal/... -coverprofile="$profile" ./...

# A block appears once per test binary, so add up its counts first.
awk 'NR > 1 { statements[$1] = $2; hits[$1] += $3 }
  END {
    for (block in statements)
      if (statements[block] > 0 && hits[block] == 0) { print "not covered: " block; missing = 1 }
    if (length(statements) == 0) { print "empty coverage profile"; missing = 1 }
    exit missing
  }' "$profile" >&2
echo "internal/ is fully covered"
