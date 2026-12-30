#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")"
work="$(mktemp -d "${TMPDIR:-/tmp}/retail-stats-from.XXXXXXXX")"
trap 'rc=$?; trap - EXIT; rm -rf -- "$work"; exit "$rc"' EXIT
export TEAQL_LOG_ENDPOINT="$work/runtime.log"
GOWORK=off "${GO:-go}" run . | tee "$work/output"
sed -n '/^{/p' "$work/output" > "$work/rows.jsonl"
diff -u expected.jsonl "$work/rows.jsonl"
echo "PASS: Go retail statsFrom"
