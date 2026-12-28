#!/usr/bin/env bash
set -euo pipefail

scripts=$(cd -- "$(dirname -- "$0")" && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
export GIT_AUTHOR_NAME=Test GIT_AUTHOR_EMAIL=test@example.invalid
export GIT_COMMITTER_NAME=Test GIT_COMMITTER_EMAIL=test@example.invalid

git init -q --bare -b main "$tmp/remote"
git init -q -b main "$tmp/repo"
cd "$tmp/repo"
git remote add origin "$tmp/remote"
branch=dev/1.2.3
tag=v1.2.3

run() { bash "$scripts/promote-release.sh" "$@"; }
reject() {
  if run "$@" >log 2>&1; then
    echo "Expected failure: $*" >&2
    exit 1
  fi
}
remote() { git --git-dir="$tmp/remote" rev-parse --verify "$1^{commit}"; }

git commit -q --allow-empty -m initial
git push -q origin main
base=$(remote main)
cat > CHANGELOG.md <<'EOF'
# Changelog

## [Unreleased]

### Added

- Added a feature.

## [1.2.2] - 2026-01-01

### Fixed

- Fixed a bug.

[Unreleased]: https://github.com/slobbe/appimage-manager/compare/v1.2.2...dev/1.2.3
[1.2.2]: https://github.com/slobbe/appimage-manager/compare/v1.2.1...v1.2.2
EOF
git add CHANGELOG.md
git commit -qm feature
git push -q origin "HEAD:refs/heads/$branch"
original=$(remote "$branch")
git checkout -q --detach "$base"
reject prepare 'dev/01.2.3'
reject prepare 'dev/1.2.3-rc.1'
reject prepare 'main'
git push -q origin "$original:refs/heads/dev/1.2.4"
reject prepare dev/1.2.4

run prepare "$branch" > output
candidate=$(remote "$branch")
[[ $candidate != "$original" && $(remote main) == "$base" ]]
[[ $(git rev-parse "$candidate^") == "$original" ]]
[[ $(git diff --name-only "$original" "$candidate") == CHANGELOG.md ]]
printf 'tag=%s\nsha=%s\n' "$tag" "$candidate" | diff -u - output
run prepare "$branch" > retry
diff -u output retry
reject promote "$branch" "$original"

# Simulate a competing push not yet visible in the runner's tracking refs.
git --git-dir="$tmp/remote" update-ref "refs/heads/$branch" "$original"
reject promote "$branch" "$candidate"
[[ $(remote main) == "$base" ]]
git --git-dir="$tmp/remote" update-ref "refs/heads/$branch" "$candidate"

git tag -a "$tag" "$original" -m conflict
reject prepare "$branch"
reject promote "$branch" "$candidate"
git tag -d "$tag" >/dev/null
run promote "$branch" "$candidate"
[[ $(remote main) == "$candidate" && $(remote "$tag") == "$candidate" ]]
[[ $(git --git-dir="$tmp/remote" cat-file -t "$tag") == tag ]]
run promote "$branch" "$candidate"
run prepare "$branch" > retry
diff -u output retry

reject cleanup "$branch" "$original"
git --git-dir="$tmp/remote" update-ref "refs/heads/$branch" "$original"
run cleanup "$branch" "$candidate"
[[ $(remote "$branch") == "$original" ]]
git --git-dir="$tmp/remote" update-ref "refs/heads/$branch" "$candidate"
run cleanup "$branch" "$candidate"
run cleanup "$branch" "$candidate"
[[ -z $(git ls-remote origin "refs/heads/$branch") ]]
[[ $(remote "$tag") == "$candidate" ]]
reject prepare dev/1.2.4
printf 'Promotion tests passed.\n'
