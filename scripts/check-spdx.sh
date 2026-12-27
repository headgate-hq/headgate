#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
#
# Fails when a tracked source file has no SPDX license header.
set -euo pipefail

header='SPDX-License-Identifier: Apache-2.0'
missing=0

while IFS= read -r -d '' file; do
  if ! head -n 5 "$file" | grep -qF "$header"; then
    echo "missing SPDX header: $file" >&2
    missing=1
  fi
done < <(git ls-files -z -- '*.go' '*.py' '*.ts' '*.tsx' '*.sql' '*.sh')

exit "$missing"
