#!/bin/sh
# SPDX-License-Identifier: GPL-3.0-or-later
# Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.
# Refuses files that must not be in this public repository. Reads paths (relative to the repository root, one per
# line) on stdin and fails with a list of the ones that are outside the source directories, look like local data
# (dump history, databases, binaries, logs, archives, keys) or are larger than 2 MB.
# The git hooks in .githooks/ run it on what is about to be committed or pushed, and CI runs it on every tracked file.
# Usage: git diff --cached --name-only --diff-filter=ACMR | scripts/check-paths.sh
#        scripts/check-paths.sh --self-test
set -eu
root=$(cd "$(dirname "$0")/.." && pwd)
max_bytes=2097152

# Sets why to the reason a path is refused, or to nothing when it is fine. No subshell: this runs once per file.
judge() {
	why=
	case "$1" in
	.github/* | .githooks/* | addon/* | assets/* | deploy/* | docs/* | npm/* | scripts/* | server/* | worker/*) ;;
	.claude/settings.json) ;;
	*/*)
		why="outside the source directories"
		return
		;;
	.gitattributes | .gitignore | .luacheckrc | .pkgmeta | LICENSE | NOTICE | Makefile | install.ps1 | install.sh | *.md) ;;
	*)
		why="not a known file of the repository root"
		return
		;;
	esac
	case "$1" in
	*.db | *.db-shm | *.db-wal | *.sqlite | *.exe | *.dll | *.log | *.bak | *.zip | *.gz | *.tgz | *.pem | *.key)
		why="a database, binary, log, archive or key"
		;;
	.env | */.env | .env.* | */.env.* | *.secrets | */.secrets/* | */SavedVariables/*)
		why="local configuration or game data"
		;;
	esac
}

self_test() {
	failed=0
	while IFS='|' read -r path want; do
		judge "$path"
		if { [ "$want" = ok ] && [ -n "$why" ]; } || { [ "$want" = refuse ] && [ -z "$why" ]; }; then
			echo "self-test: $path: expected $want, got '${why:-ok}'" >&2
			failed=1
		fi
	done <<'EOF'
server/main.go|ok
addon/WowMcp/WowMcp.lua|ok
server/testdata/shared/wow-mcp-dump-hunter-22-20261115-224301.json|ok
README.md|ok
.claude/settings.json|ok
.claude/settings.local.json|refuse
.gitignore|ok
bin/history-backup-002134/Ana/1795902047.json|refuse
bin/wow-mcp.exe|refuse
backup/addon-20261129/Core.lua|refuse
history/Ana/1.json|refuse
notes.txt|refuse
server/history.db|refuse
server/tmp/server.log|refuse
worker/.env|refuse
deploy/keys/id.pem|refuse
EOF
	return "$failed"
}

if [ "${1:-}" = "--self-test" ]; then
	self_test
	exit $?
fi

status=0
accepted=$(mktemp)
trap 'rm -f "$accepted"' EXIT INT TERM
while IFS= read -r path; do
	[ -n "$path" ] || continue
	judge "$path"
	if [ -n "$why" ]; then
		echo "REFUSED: $path ($why)" >&2
		status=1
	elif [ -f "$root/$path" ]; then
		printf '%s\0' "$path" >>"$accepted"
	fi
done
# One pass over the sizes: a process per file would make the hook slow on Windows.
big=$(cd "$root" && xargs -0 -r wc -c <"$accepted" | awk -v max="$max_bytes" '$2 != "total" && $1 > max { $1 = ""; print substr($0, 2) }')
if [ -n "$big" ]; then
	echo "$big" | while IFS= read -r path; do echo "REFUSED: $path (larger than 2 MB)" >&2; done
	status=1
fi
if [ "$status" -ne 0 ]; then
	echo "These files must not go into the public repository. Unstage them (git restore --staged <path>) or, if one really belongs here, add it to scripts/check-paths.sh in the same change." >&2
fi
exit "$status"
