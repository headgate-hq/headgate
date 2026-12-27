#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
#
# Runs every fuzz target at the same time. The argument is the time for each
# one, 60s by default.
set -euo pipefail

logs=$(mktemp -d)
trap 'rm -rf "$logs"' EXIT

targets=()
packages=$(go list ./...)
for package in $packages; do
  names=$(go test -list '^Fuzz' "$package")
  while IFS= read -r name; do
    if [[ "$name" == Fuzz* ]]; then
      targets+=("$name $package")
    fi
  done <<< "$names"
done
if ((${#targets[@]} == 0)); then
  echo "there are no fuzz targets" >&2
  exit 1
fi

pids=()
for target in "${targets[@]}"; do
  read -r name package <<< "$target"
  go test -run '^$' -fuzz "^$name\$" -fuzztime "${1:-60s}" -fuzzminimizetime 10x -parallel 2 "$package" \
    > "$logs/$name" 2>&1 &
  pids+=("$!")
done

failed=0
for i in "${!pids[@]}"; do
  read -r name package <<< "${targets[$i]}"
  wait "${pids[$i]}" || failed=1
  echo "== $name ($package)"
  tail -n 40 "$logs/$name"
done
exit "$failed"
