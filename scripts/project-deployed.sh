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

if [ "$owner_type" = User ]; then
  viewer=$(gh api graphql -f query='{viewer{login}}' --jq .data.viewer.login)
  [ "${viewer,,}" = "${owner,,}" ] || { echo "User project owner differs from token viewer" >&2; exit 1; }
fi

in_tag() { [ -n "$1" ] && git merge-base --is-ancestor "$1" "$tag" 2>/dev/null; }

merge_commits() {
  local kind=$1 n=$2 result
  if [ "$kind" = PullRequest ]; then
    gh api "repos/$repo/pulls/$n" --jq 'select(.merged) | .merge_commit_sha // empty'
  elif [ "$kind" = Issue ]; then
    # GraphQL variables must remain literal; gh binds them through -f/-F arguments.
    # shellcheck disable=SC2016
    result=$(gh api graphql -f query='query($owner:String!,$name:String!,$number:Int!){repository(owner:$owner,name:$name){issue(number:$number){closedByPullRequestsReferences(first:100){nodes{repository{nameWithOwner} mergeCommit{oid}} pageInfo{hasNextPage}}}}}' -f owner="${repo%/*}" -f name="${repo#*/}" -F number="$n") || return 1
    # Never silently truncate closing PRs or consider another repository's commit.
    jq -e '.data.repository.issue.closedByPullRequestsReferences.pageInfo.hasNextPage == false' <<< "$result" >/dev/null || return 1
    jq -r --arg repo "$repo" '.data.repository.issue.closedByPullRequestsReferences.nodes[] | select(.repository.nameWithOwner==$repo) | .mergeCommit.oid // empty' <<< "$result"
  fi
}

cursor=""
while :; do
  args=(-f id="$project_id")
  if [ -n "$cursor" ]; then args+=(-f cursor="$cursor"); fi
  # GraphQL variables must remain literal; gh binds them through -f/-F arguments.
  # shellcheck disable=SC2016
  page=$(gh api graphql -f query='query($id:ID!,$cursor:String){node(id:$id){... on ProjectV2{items(first:100,after:$cursor){nodes{id fieldValueByName(name:"Status"){... on ProjectV2ItemFieldSingleSelectValue{name}} content{__typename ... on Issue{number repository{nameWithOwner}} ... on PullRequest{number repository{nameWithOwner}}}} pageInfo{hasNextPage endCursor}}}}}' "${args[@]}")
  jq -e '.data.node.items | (.nodes|type)=="array" and (.pageInfo.hasNextPage|type)=="boolean"' <<< "$page" >/dev/null
  rows=$(jq -cr '.data.node.items.nodes[]' <<< "$page")
  while IFS= read -r row; do
    [ -n "$row" ] || continue
    item=$(jq -r '.id' <<< "$row")
    if ! jq -e --arg repo "$repo" '.fieldValueByName.name=="Done" and .content.repository.nameWithOwner==$repo and (.content.__typename=="Issue" or .content.__typename=="PullRequest")' <<< "$row" >/dev/null; then
      echo "Excluded: $item (status/repository/type)"
      continue
    fi
    kind=$(jq -r '.content.__typename' <<< "$row")
    n=$(jq -r '.content.number' <<< "$row")
    commits=$(merge_commits "$kind" "$n")
    included=false
    for commit in $commits; do
      if in_tag "$commit"; then included=true; break; fi
    done
    if [ "$included" = true ]; then
      # GraphQL variables must remain literal; gh binds them through -f/-F arguments.
      # shellcheck disable=SC2016
      gh api graphql -f query='mutation($project:ID!,$item:ID!,$field:ID!,$option:String!){updateProjectV2ItemFieldValue(input:{projectId:$project,itemId:$item,fieldId:$field,value:{singleSelectOptionId:$option}}){projectV2Item{id}}}' -f project="$project_id" -f item="$item" -f field="$field_id" -f option="$deployed" >/dev/null
      echo "Deployed: $item $kind #$n"
    else
      echo "Excluded: $item $kind #$n (no merge commit in tag)"
    fi
  done <<< "$rows"
  if [ "$(jq -r '.data.node.items.pageInfo.hasNextPage' <<< "$page")" = false ]; then break; fi
  next=$(jq -er '.data.node.items.pageInfo.endCursor' <<< "$page")
  [ "$next" != "$cursor" ] || exit 1
  cursor=$next
done
