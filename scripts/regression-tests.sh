#!/bin/bash

set -euo pipefail

usage='Usage: scripts/regression-tests.sh [run|update|help]

Build fbdl with make build before running the tests.

  run     Compare each issue fixture with its golden.json (default).
  update  Replace golden.json after a successful compiler run.
  help    Display this message.'

if (( $# > 1 )); then
	printf '%s\n' "$usage" >&2
	exit 1
fi

command=${1:-run}
case "$command" in
	run|update) ;;
	help|-h|--help)
		printf '%s\n' "$usage"
		exit 0
		;;
	*)
		printf 'Unknown command %s\n%s\n' "$command" "$usage" >&2
		exit 1
		;;
esac

repo_root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
if [[ ! -x "$repo_root/fbdl" ]]; then
	printf 'Build fbdl with make build before running the regression tests.\n' >&2
	exit 1
fi

shopt -s nullglob
fixtures=("$repo_root"/tests/regression/issue-*/)
if (( ${#fixtures[@]} == 0 )); then
	printf 'No issue fixtures found in tests/regression.\n' >&2
	exit 1
fi

actual=$(mktemp)
trap 'rm -f -- "$actual"' EXIT

printf '\nRunning regression tests\n\n'
for fixture in "${fixtures[@]}"; do
	fixture=${fixture%/}
	printf '  %s\n' "${fixture##*/}"
	(cd -- "$fixture" && "$repo_root/fbdl" bus.fbd) > "$actual"

	if [[ $command == update ]]; then
		cp -- "$actual" "$fixture/golden.json"
	else
		diff -u -- "$fixture/golden.json" "$actual"
	fi
done

if [[ $command == update ]]; then
	printf '\nUpdated %d golden files.\n' "${#fixtures[@]}"
else
	printf '\nAll (%d) PASSED!\n' "${#fixtures[@]}"
fi
