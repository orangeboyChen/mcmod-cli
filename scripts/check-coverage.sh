#!/usr/bin/env bash
# File: scripts/check-coverage.sh
# Created: 2026-12-13
# Description: Checks package and total Go statement coverage against the repository floor.

set -euo pipefail

report="$(mktemp)"
trap 'rm -f "$report"' EXIT

go test ./... -coverprofile=coverage.out -covermode=count | tee "$report"
go tool cover -func=coverage.out

failed=0
awk '
  /^ok[[:space:]]/ && index($2, "/internal/") > 0 && $2 !~ /testutil$/ {
    for (i = 1; i <= NF; i++) {
      if ($i == "coverage:") {
        value = $(i + 1)
        sub(/%.*/, "", value)
        if (value + 0 < 90) {
          printf "%s coverage %.1f%% is below 90.0%%\n", $2, value > "/dev/stderr"
          failed = 1
        }
      }
    }
  }
  END { exit failed }
' "$report" || failed=1

total="$(go tool cover -func=coverage.out | awk '/^total:/ { gsub(/%/, "", $NF); print $NF }')"
awk -v total="$total" 'BEGIN {
  if (total + 0 < 90) {
    printf "Total coverage %.1f%% is below 90.0%%\n", total > "/dev/stderr"
    exit 1
  }
}' || failed=1

exit "$failed"
