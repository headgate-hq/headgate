#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
#
# Finds workflow mistakes that actionlint accepts. The first two stop GitHub
# from starting the workflow, so no check would report them.
set -euo pipefail

cd "${1:-.}/.github/workflows"
failed=0
report() {
  echo "$1" >&2
  failed=1
}

# Keep this list in step with the allowed actions of the organization.
allowed='(actions|github)/[^@]+|step-security/harden-runner|ossf/scorecard-action'
if grep -nE '^[[:space:]-]*uses:' ./*.yml | grep -vE "uses: ($allowed)@[0-9a-f]{40} # v[0-9.]+\$"; then
  report "action that is not allowed, or not pinned to a commit with its version"
fi

if grep -nE '^[^#]*pull_request_target' ./*.yml; then
  report "GitHub blocks pull_request_target in public repositories"
fi

# "ci (required)" is the only job of ci.yml that main requires.
jobs=$(sed -n '/^jobs:/,$ s/^  \([A-Za-z_][A-Za-z0-9_-]*\):.*$/\1/p' ci.yml | grep -vx required | sort)
needed=$(sed -n 's/^    needs: \[\(.*\)\]$/\1/p' ci.yml | tr -d ' ' | tr ',' '\n' | sort)
if [[ -z "$jobs" || "$jobs" != "$needed" ]]; then
  report "the required job in ci.yml must need every other job"
fi

exit "$failed"
