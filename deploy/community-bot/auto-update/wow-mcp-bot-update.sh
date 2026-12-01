#!/bin/sh
# SPDX-License-Identifier: GPL-3.0-or-later
# Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.
#
# Keeps the community bot at the project's newest stable release. Runs on the cluster host from a systemd timer:
# the host pulls, so nothing outside it holds a credential for the cluster.
#
# It changes one thing, image.tag in the values file, and only upward: a newer stable release whose image is already
# published. The chart itself is never updated here. A failed upgrade is rolled back and the old tag restored.
set -eu

REPO=${REPO:-Piekario/wow-mcp}
IMAGE=${IMAGE:-piekario/wow-mcp-community-bot}
DIR=${DIR:-/root/wow-mcp-community-bot}
CHART=${CHART:-$DIR/deploy/helm/community-bot}
VALUES=${VALUES:-$DIR/values.yaml}
RELEASE=${RELEASE:-wow-mcp-community-bot}
NAMESPACE=${NAMESPACE:-wow-mcp-community-bot}
export KUBECONFIG="${KUBECONFIG:-/etc/rancher/k3s/k3s.yaml}"

log() { echo "wow-mcp-bot-update: $*"; }

json_string() { sed -n "s/.*\"$1\": *\"\\([^\"]*\\)\".*/\\1/p" | head -n 1; }

latest_release() {
	curl -fsS --max-time 20 -H 'Accept: application/vnd.github+json' \
		"https://api.github.com/repos/$REPO/releases/latest" | json_string tag_name | sed 's/^v//'
}

current_tag() { sed -n 's/^  tag: *"\{0,1\}\([^"]*\)"\{0,1\} *$/\1/p' "$VALUES"; }

image_published() {
	token=$(curl -fsS --max-time 20 "https://ghcr.io/token?scope=repository:$IMAGE:pull" | json_string token)
	[ -n "$token" ] && curl -fsS --max-time 20 -o /dev/null -H "Authorization: Bearer $token" \
		-H 'Accept: application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.list.v2+json' \
		"https://ghcr.io/v2/$IMAGE/manifests/$1"
}

newer() { [ "$1" != "$2" ] && [ "$(printf '%s\n%s\n' "$1" "$2" | sort -V | tail -n 1)" = "$1" ]; }

latest=$(latest_release)
# The tag goes into a file and a command line, so only a plain version is accepted.
if ! printf '%s' "$latest" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+$'; then
	log "no stable release found (got '$latest')"
	exit 1
fi

current=$(current_tag)
if [ "$(printf '%s\n' "$current" | grep -c .)" != 1 ]; then
	log "expected exactly one image tag in $VALUES; nothing changed"
	exit 1
fi
if ! newer "$latest" "$current"; then
	exit 0
fi
if ! image_published "$latest"; then
	log "release $latest has no published image yet; trying again later"
	exit 0
fi

log "upgrading $current -> $latest"
cp "$VALUES" "$VALUES.before-$latest"
sed -i "s/^  tag: .*/  tag: \"$latest\"/" "$VALUES"
if helm upgrade "$RELEASE" "$CHART" -n "$NAMESPACE" -f "$VALUES" --atomic --timeout 5m; then
	log "now at $latest"
else
	cp "$VALUES.before-$latest" "$VALUES"
	log "upgrade to $latest failed and was rolled back; still at $current"
	exit 1
fi
