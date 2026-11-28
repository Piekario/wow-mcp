#!/usr/bin/env bash
# Moves Done items of the GitHub project to Deployed when their pull request is part of a release tag.
# An issue counts through the merged pull requests that closed it. Usage: scripts/project-deployed.sh v0.23.0
# Needs gh with the `project` scope (GH_TOKEN) and the tag fetched locally.
set -euo pipefail

tag=${1:?usage: $0 <tag>}
owner=${PROJECT_OWNER:-Piekario}
number=${PROJECT_NUMBER:-5}
repo=${GITHUB_REPOSITORY:-Piekario/wow-mcp}

project_id=$(gh project view "$number" --owner "$owner" --format json --jq .id)
status='.fields[] | select(.name == "Status")'
field_id=$(gh project field-list "$number" --owner "$owner" --format json --jq "$status | .id")
deployed=$(gh project field-list "$number" --owner "$owner" --format json --jq "$status | .options[] | select(.name == \"Deployed\") | .id")

in_tag() { [ -n "$1" ] && git merge-base --is-ancestor "$1" "$tag" 2>/dev/null; }

merge_commits() {
  local kind=$1 n=$2
  if [ "$kind" = PullRequest ]; then
    gh pr view "$n" -R "$repo" --json mergeCommit --jq '.mergeCommit.oid // empty'
  else
    gh api graphql -f query='query($o:String!,$r:String!,$n:Int!){ repository(owner:$o,name:$r){ issue(number:$n){
      closedByPullRequestsReferences(first:10){ nodes { mergeCommit { oid } } } } } }' \
      -f o="${repo%/*}" -f r="${repo#*/}" -F n="$n" \
      --jq '.data.repository.issue.closedByPullRequestsReferences.nodes[].mergeCommit.oid // empty'
  fi
}

gh project item-list "$number" --owner "$owner" --limit 1000 --format json \
  --jq ".items[] | select(.status == \"Done\" and .content.repository == \"$repo\") | \"\(.id) \(.content.type) \(.content.number)\"" |
while read -r item kind n; do
  for commit in $(merge_commits "$kind" "$n"); do
    if in_tag "$commit"; then
      gh project item-edit --project-id "$project_id" --id "$item" --field-id "$field_id" --single-select-option-id "$deployed" >/dev/null
      echo "Deployed: $kind #$n"
      break
    fi
  done
done
