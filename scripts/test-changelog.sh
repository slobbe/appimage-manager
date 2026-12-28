#!/usr/bin/env bash
set -euo pipefail

script=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)/changelog.sh
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$tmp"

fail() {
  printf 'FAIL: %s\n' "$1" >&2
  exit 1
}

run() {
  bash "$script" "$@"
}

reject() {
  cp CHANGELOG.md before.md
  if run "$@" > actual.md 2> error.txt; then
    fail "unexpected success: $*"
  fi
  [[ ! -s actual.md && -s error.txt ]] || fail "incorrect failure output: $*"
  diff -u before.md CHANGELOG.md || fail "modified changelog: $*"
}

unchanged() {
  cp CHANGELOG.md before.md
  run "$@"
  diff -u before.md CHANGELOG.md || fail "modified changelog: $*"
}

notes() {
  run extract "$1" > actual.md
  diff -u expected.md actual.md || fail "incorrect notes for $1"
}

for command in prepare finalize extract; do
  if run "$command" v1.0.0 2> error.txt; then fail 'missing file accepted'; fi
done

cat > history.md <<'EOF'
## [0.20.0] - 2026-10-28

### Added

- Added something older.
EOF
compare=https://github.com/slobbe/appimage-manager/compare
printf '\n[0.20.0]: %s/v0.19.0...v0.20.0\n' "$compare" > links.md
printf '# Changelog\n\nIntroduction.\n\n' > intro.md
cat intro.md history.md links.md > CHANGELOG.md
run prepare v0.21.0
{
  cat intro.md
  printf '## [Unreleased]\n\n'
  cat history.md
  printf '\n[Unreleased]: %s/v0.20.0...dev/0.21.0\n' "$compare"
  sed '1d' links.md
} > prepared.md
diff -u prepared.md CHANGELOG.md
unchanged prepare v0.21.0
reject prepare v0.22.0
reject finalize v0.21.0
reject extract v0.21.0-rc.1

cat > expected.md <<'EOF'
### Changed

- Changed a thing.

### Fixed

- Fixed another thing.
EOF
{
  cat intro.md
  printf '## [Unreleased]\n\n'
  cat expected.md
  printf '\n'
  cat history.md
  printf '\n[Unreleased]: %s/v0.20.0...dev/0.21.0\n' "$compare"
  sed '1d' links.md
} > CHANGELOG.md
run prepare v0.21.0
notes v0.21.0-rc.1
reject extract v0.21.0
reject extract v0.22.0-dev
reject finalize v0.22.0
reject prepare v0.22.0
reject
reject unknown v0.21.0
for command in prepare finalize extract; do
  reject "$command"
  reject "$command" v0.21.0 2026-01-01 extra
  for tag in '' 0.21.0 v0.21 v00.21.0 v0.21.00 v0.21.0- v0.21.0-rc..1 v0.21.0-rc.01 v0.21.0+build; do
    reject "$command" "$tag"
  done
done
for command in prepare finalize; do reject "$command" v0.21.0-rc.1; done
reject prepare v0.21.0 extra
reject extract v0.21.0 extra
for date in '' today 2026-1-01 2026-02-29 2026-13-01; do reject finalize v0.21.0 "$date"; done

run finalize v0.21.0 2028-02-29
{
  cat intro.md
  printf '## [0.21.0] - 2028-02-29\n\n'
  cat expected.md
  printf '\n'
  cat history.md
  printf '\n[0.21.0]: %s/v0.20.0...v0.21.0\n' "$compare"
  sed '1d' links.md
} > finalized.md
diff -u finalized.md CHANGELOG.md
unchanged finalize v0.21.0 2028-03-01
unchanged prepare v0.21.0
run prepare v0.22.0
unchanged finalize v0.21.0
unchanged prepare v0.21.0
notes v0.21.0
notes v0.21.0-preview.1

printf '### Added\n\n- Added something older.\n' > expected.md
notes v0.20.0

for heading in 'v0.21.0' '[Unreleased] v0.21.0' '[0.21.0] - 2026-02-30' 'v0.21.0 - 2026-10-28' '[0.21.01] - 2026-10-28' '[0.21.0-rc.1] - 2026-10-28'; do
  printf '## %s\n\n- Other change.\n' "$heading" > CHANGELOG.md
  reject extract v0.21.0
  reject extract v0.21.0-rc.1
  reject finalize v0.21.0
done
printf '## [0.21.0] - 2026-10-28\n\n### Added\n\n-   \n' > CHANGELOG.md
cat history.md >> CHANGELOG.md
reject extract v0.21.0
reject finalize v0.21.0

sed '/^## \[Unreleased\]/r expected.md' prepared.md > CHANGELOG.md
notes v0.21.0-dev
run finalize v0.21.0
grep -Fxq "## [0.21.0] - $(date -u +%F)" CHANGELOG.md
notes v0.21.0
sed -i '/^## \[0.21.0\]/p' CHANGELOG.md
reject extract v0.21.0
reject finalize v0.21.0
sed '/^\[Unreleased\]:/d' prepared.md > CHANGELOG.md
reject finalize v0.21.0
sed '/^## \[Unreleased\]/r expected.md' prepared.md > CHANGELOG.md
truncate -s -1 CHANGELOG.md
run finalize v0.21.0 2026-10-28
[[ -n $(tail -c 1 CHANGELOG.md) ]] || fail 'added a final newline'
printf 'Changelog tests passed.\n'
