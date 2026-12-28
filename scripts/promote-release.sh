#!/usr/bin/env bash
set -euo pipefail

fail() {
  echo "$*" >&2
  exit 1
}

branch=${2-}
number='(0|[1-9][0-9]*)'
[[ $branch =~ ^dev/$number\.$number\.$number$ ]] || fail 'Expected dev/X.Y.Z'
tag=v${branch#dev/}
ref=refs/heads/$branch
main=refs/remotes/origin/main

# Delete only the tip that was actually published, never a later developer push.
if [[ ${1-} == cleanup ]]; then
  [[ $# == 3 && $3 =~ ^[0-9a-f]{40}$ ]] || fail 'Expected the published SHA'
  [[ $(git rev-parse "refs/tags/$tag^{commit}") == "$3" ]] || fail 'Tag does not match published commit'
  remote=$(git ls-remote --refs origin "$ref")
  if [[ ${remote%%[[:space:]]*} == "$3" ]]; then
    git push --force-with-lease="$ref:$3" origin ":$ref"
  else
    echo "Skipping cleanup: $branch is absent or has changed."
  fi
  exit 0
fi

sha=$(git rev-parse --verify "refs/remotes/origin/$branch^{commit}")
git merge-base --is-ancestor "$main" "$sha" || fail "Cannot fast-forward main to $branch"
if git show-ref --verify --quiet "refs/tags/$tag"; then
  [[ $(git rev-parse "$main") == "$sha" && $(git rev-parse "refs/tags/$tag^{commit}") == "$sha" && $(git cat-file -t "refs/tags/$tag") == tag ]] || fail "Conflicting tag: $tag"
fi

case ${1-} in
  prepare)
    # Keep the workflow scripts on main; edit only the candidate's changelog.
    script_dir=$(cd -- "$(dirname -- "$0")" && pwd)
    tree=$(mktemp -d)
    git worktree add --quiet --detach "$tree" "$sha"
    trap 'git worktree remove --force "$tree"' EXIT
    (
      cd "$tree"
      [[ -f CHANGELOG.md && ! -L CHANGELOG.md ]] || fail 'Expected a regular CHANGELOG.md'
      heading=$(awk '/^## / {print; exit}' CHANGELOG.md)
      [[ $heading == "## [Unreleased] $tag" || $heading == "## $tag ("* ]] || fail "Expected $tag at the top of CHANGELOG.md"
      bash "$script_dir/changelog.sh" finalize "$tag"
      if ! git diff --quiet -- CHANGELOG.md; then
        ! git show-ref --verify --quiet "refs/tags/$tag" || fail "Cannot change an existing release: $tag"
        git commit -m "chore(release): release $tag" -- CHANGELOG.md
      fi
    ) >&2
    candidate=$(git -C "$tree" rev-parse HEAD)
    if [[ $candidate != "$sha" ]]; then
      git push --force-with-lease="$ref:$sha" origin "$candidate:$ref"
    fi
    echo "tag=$tag"
    echo "sha=$candidate"
    ;;
  promote)
    [[ $sha == "${3-}" ]] || fail "$branch changed during CI"
    remote=$(git ls-remote --refs origin "$ref")
    [[ ${remote%%[[:space:]]*} == "$sha" ]] || fail "$branch changed during CI"
    if ! git show-ref --verify --quiet "refs/tags/$tag"; then
      git tag -a "$tag" "$sha" -m "Release $tag"
    fi
    git push --atomic origin "$sha:refs/heads/main" "refs/tags/$tag"
    ;;
  *) fail 'Expected prepare, promote, or cleanup' ;;
esac
