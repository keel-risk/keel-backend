#!/usr/bin/env bash
# One pass of `keel blend`, with a timestamp on every line and the exit code passed through.
# Prepared by Claude, applied by Al: this file installs nothing and schedules nothing.
#
#   KEEL_DSN   required, the Postgres DSN to write
#   KEEL_BIN   optional, the keel binary (default: keel)
#
# Extra arguments go to `keel blend`, so `weekly.sh -dry-run` reads without storing.
set -euo pipefail

: "${KEEL_DSN:?KEEL_DSN must be set}"
bin="${KEEL_BIN:-keel}"

stamp() { while IFS= read -r line; do printf '%s %s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)" "$line"; done; }

echo "blend pass starting" | stamp
set +e
"$bin" blend "$@" 2>&1 | stamp
code=${PIPESTATUS[0]}
set -e
echo "blend pass finished, exit code $code" | stamp
exit "$code"
