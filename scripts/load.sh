#!/usr/bin/env bash
set -euo pipefail
mkdir -p coverage-load
report=$(mktemp coverage-load/run.XXXXXXXX)
echo "JSON results: $report"
sh scripts/test.sh load "$@" | awk -v out="$report" '
  /^RGS_REPORT / {print substr($0,12) > out; close(out)}
  {print}
'
test -s "$report"
