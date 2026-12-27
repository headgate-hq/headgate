#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
#
# Runs every fuzz target. The argument is the time for each one, 60s by default.
set -euo pipefail

count=0
for package in $(go list ./...); do
  for target in $(go test -list '^Fuzz' "$package" | grep '^Fuzz' || true); do
    echo "== $target"
    go test -run '^$' -fuzz "^$target\$" -fuzztime "${1:-60s}" -fuzzminimizetime 10x "$package"
    count=$((count + 1))
  done
done

if ((count == 0)); then
  echo "there are no fuzz targets" >&2
  exit 1
fi
