#!/usr/bin/env bash
# Moves Done items of the GitHub project to Deployed when their pull request is part of a release tag.
# An issue counts through the merged pull requests that closed it. Usage: scripts/project-deployed.sh v0.23.0
# Needs the existing project-scoped token and fetched release tags.
set -euo pipefail

tag=${1:?usage: $0 <tag>}
owner=${PROJECT_OWNER:-${GITHUB_REPOSITORY_OWNER:-Piekario}}
number=${PROJECT_NUMBER:-5}
repo=${GITHUB_REPOSITORY:-Piekario/wow-mcp}

[[ "$tag" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "Invalid release tag" >&2; exit 1; }
git rev-parse --verify "refs/tags/$tag^{commit}" >/dev/null
[[ "$number" =~ ^[1-9][0-9]*$ ]] || exit 1
# Query the actual owner type, then exactly that GraphQL type. Do not select the token owner's project implicitly.
owner_type=$(gh api "users/$owner" --jq .type)
case "$owner_type" in
  User) owner_field=user ;;
  Organization) owner_field=organization ;;
  *) echo "Unsupported project owner" >&2; exit 1 ;;
esac
project=$(gh api graphql -f query="query(\$login:String!,\$number:Int!){$owner_field(login:\$login){projectV2(number:\$number){id number owner{... on User{login} ... on Organization{login}} fields(first:100){nodes{... on ProjectV2SingleSelectField{id name options{id name}}}}}}}" -f login="$owner" -F number="$number")
project_id=$(jq -er --arg field "$owner_field" --arg owner "$owner" --argjson number "$number" '.data[$field].projectV2 | select((.owner.login|ascii_downcase)==($owner|ascii_downcase) and .number==$number) | .id' <<< "$project")
field_id=$(jq -er --arg field "$owner_field" '.data[$field].projectV2.fields.nodes[] | select(.name=="Status") | .id' <<< "$project")
deployed=$(jq -er --arg field "$owner_field" '.data[$field].projectV2.fields.nodes[] | select(.name=="Status") | .options[] | select(.name=="Deployed") | .id' <<< "$project")
# gh's user lookup probes organizations; @me is safe only after matching the explicit owner to the viewer.
if [ "$owner_type" = User ]; then
  viewer=$(gh api graphql -f query='{viewer{login}}' --jq .data.viewer.login)
  [ "${viewer,,}" = "${owner,,}" ] || { echo "User project owner differs from token viewer" >&2; exit 1; }
  owner=@me
fi

in_tag() { [ -n "$1" ] && git merge-base --is-ancestor "$1" "$tag" 2>/dev/null; }

merge_commits() {
  local kind=$1 n=$2
  if [ "$kind" = PullRequest ]; then
    gh pr view "$n" -R "$repo" --json mergeCommit --jq '.mergeCommit.oid // empty'
  else
    for pr in $(gh issue view "$n" -R "$repo" --json closedByPullRequestsReferences --jq '.closedByPullRequestsReferences[].number'); do
      merge_commits PullRequest "$pr"
    done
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
