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
## v0.20.0 (2026-10-28)

### New

- Added something older.
EOF
printf '# Changelog\n\nIntroduction.\n\n' > intro.md
cat intro.md history.md > CHANGELOG.md
run prepare v0.21.0
{
  cat intro.md
  printf '## [Unreleased] v0.21.0\n\n'
  cat history.md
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
  printf '## Unreleased\n\n'
  cat expected.md
  printf '\n'
  cat history.md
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
  printf '## v0.21.0 (2028-02-29)\n\n'
  cat expected.md
  printf '\n'
  cat history.md
} > finalized.md
diff -u finalized.md CHANGELOG.md
unchanged finalize v0.21.0 2028-03-01
unchanged prepare v0.21.0
run prepare v0.22.0
unchanged finalize v0.21.0
unchanged prepare v0.21.0
notes v0.21.0
notes v0.21.0-preview.1

for heading in 'v0.21.0' 'v0.21.0 (unreleased)' 'v0.21.0 (2026-02-30)' 'v0.21.0 - 2026-10-28' 'v0.21.01 (2026-10-28)' 'v0.21.0-rc.1 (2026-10-28)'; do
  printf '## %s\n\n- Other change.\n' "$heading" > CHANGELOG.md
  reject extract v0.21.0
  reject extract v0.21.0-rc.1
  reject finalize v0.21.0
done
printf '## v0.21.0 (2026-10-28)\n\n### New\n\n-   \n' > CHANGELOG.md
cat history.md >> CHANGELOG.md
reject extract v0.21.0
reject finalize v0.21.0

printf '## [Unreleased] v0.21.0\n\n' > CHANGELOG.md
cat expected.md >> CHANGELOG.md
notes v0.21.0-dev
run finalize v0.21.0
grep -Fxq "## v0.21.0 ($(date -u +%F))" CHANGELOG.md
notes v0.21.0
cat finalized.md >> CHANGELOG.md
reject extract v0.21.0
reject finalize v0.21.0
printf '## [Unreleased] v1.0.0\n\n- No final newline.' > CHANGELOG.md
run finalize v1.0.0 2026-10-28
printf '## v1.0.0 (2026-10-28)\n\n- No final newline.' > finalized.md
diff -u finalized.md CHANGELOG.md
printf 'Changelog tests passed.\n'
