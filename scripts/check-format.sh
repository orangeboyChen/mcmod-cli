#!/usr/bin/env bash
# File: scripts/check-format.sh
# Created: 2026-12-13
# Description: Fails when golangci-lint formatters would change Go source files.

set -euo pipefail

diff_output="$(golangci-lint fmt --diff ./...)"
if [ -n "$diff_output" ]; then
  printf '%s\n' "$diff_output"
  exit 1
fi
