#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
#
# Runs a Go tool at the version that the project uses, locally and in CI.
# For example: go-tool.sh golangci-lint run
set -euo pipefail

case "$1" in
  golangci-lint) package=github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 ;;
  govulncheck) package=golang.org/x/vuln/cmd/govulncheck@v1.11.0 ;;
  *)
    echo "unknown tool: $1" >&2
    exit 2
    ;;
esac
shift
exec go run "$package" "$@"
