#!/usr/bin/env bash
set -euo pipefail

fail() {
  printf '%s\n' "$1" >&2
  exit 1
}

usage() {
  fail 'usage: changelog.sh prepare vX.Y.Z | finalize vX.Y.Z [YYYY-MM-DD] | extract vX.Y.Z[-pre]'
}

valid_date() {
  [[ $1 =~ ^[0-9]{4}-[0-9]{2}-[0-9]{2}$ && $1 != 0000-* ]] &&
    date -u -d "$1" +%F >/dev/null 2>&1
}

command=${1-}
case $command in
  prepare|extract) [[ $# == 2 ]] || usage ;;
  finalize) [[ $# == 2 || $# == 3 ]] || usage ;;
  *) usage ;;
esac

tag=$2
version=${tag%%-*}
number='(0|[1-9][0-9]*)'
identifier="($number|[A-Za-z-][0-9A-Za-z-]*)"
[[ $version =~ ^v$number\.$number\.$number$ ]] || usage
if [[ $tag != "$version" ]]; then
  [[ $command == extract && ${tag#*-} =~ ^$identifier(\.$identifier)*$ ]] || usage
fi
if [[ $# == 3 ]]; then
  valid_date "$3" || fail "Invalid date: $3"
fi

[[ -f CHANGELOG.md ]] || fail 'Missing CHANGELOG.md'
mapfile lines < CHANGELOG.md
count=${#lines[@]}
# Preserve a missing final newline when editing an existing section.
final_newline=true
if (( count > 0 )) && [[ ${lines[-1]} != *$'\n' ]]; then final_newline=false; fi
first=$count
entry=-1
pending=-1
heading='## [Unreleased]'
release_pattern="^## \\[($number\\.$number\\.$number)\\] - "
repo=https://github.com/slobbe/appimage-manager
latest=''
links=$count
pending_link=-1
dated=false
for i in "${!lines[@]}"; do
  line=${lines[i]%$'\n'}
  lines[i]=$line
  if [[ $line == '[Unreleased]:'* || $line =~ ^\[[0-9]+\.[0-9]+\.[0-9]+\]: ]]; then
    if (( links == count )); then links=$i; fi
    if [[ $line == '[Unreleased]:'* ]]; then
      (( pending_link < 0 )) || fail 'Duplicate Unreleased link'
      pending_link=$i
    fi
    continue
  fi
  [[ $line =~ ^##[[:blank:]] ]] || continue
  (( i < links )) || fail 'Comparison links must follow all releases'
  if (( first == count )); then first=$i; fi
  case $line in
    "$heading")
      (( i == first )) || fail 'Unreleased must be the first section'
      pending=$i
      ;;
    *)
      [[ $line =~ $release_pattern ]] || fail "Invalid release heading: $line"
      current=${BASH_REMATCH[1]}
      valid_date "${line#*] - }" || fail "Invalid release heading: $line"
      if [[ -z $latest ]]; then latest=$current; fi
      if [[ v$current == "$version" ]]; then
        (( entry < 0 )) || fail "Multiple changelog entries for $version"
        entry=$i
        dated=true
      fi
      ;;
  esac
done

# The comparison target binds an unversioned heading to its development branch.
base="$repo/compare/v$latest..."
expected="[Unreleased]: ${base}dev/${version#v}"
if (( pending >= 0 )); then
  (( pending_link == links )) || fail 'Expected Unreleased as the first comparison link'
  if (( entry < 0 )); then
    [[ ${lines[links]} == "$expected" ]] || fail "Expected comparison link: $expected"
    entry=$pending
  elif [[ ${lines[links]} == "$expected" ]]; then
    fail "Multiple changelog entries for $version"
  fi
elif (( pending_link >= 0 )); then
  fail 'Unexpected Unreleased link'
fi

write_changelog() {
  local tmp
  tmp=$(mktemp CHANGELOG.md.XXXXXX)
  trap 'rm -f "$tmp"' EXIT
  {
    if (( ${#lines[@]} > 1 )); then
      printf '%s\n' "${lines[@]:0:${#lines[@]}-1}"
    fi
    printf '%s' "${lines[-1]}"
    if [[ $final_newline == true ]]; then printf '\n'; fi
  } > "$tmp"
  chmod --reference=CHANGELOG.md "$tmp"
  mv -f "$tmp" CHANGELOG.md
  trap - EXIT
}

if [[ $command == prepare ]]; then
  (( entry < 0 )) || exit 0
  [[ -n $latest ]] || fail 'Expected a previous release'
  if (( links == count )); then lines+=(''); links=${#lines[@]}; fi
  lines=("${lines[@]:0:first}" "$heading" '' "${lines[@]:first:links-first}" "$expected" "${lines[@]:links}")
  write_changelog
  exit 0
fi

(( entry >= 0 )) || fail "CHANGELOG.md has no entry for $version"
if [[ $command == extract && $tag == "$version" && $dated == false ]]; then
  fail "Stable release $version requires a dated heading"
fi

start=$((entry + 1))
end=$links
for ((i = start; i < links; i++)); do
  if [[ ${lines[i]} == '## '* ]]; then end=$i; break; fi
done
has_bullet=false
for ((i = start; i < end; i++)); do
  if [[ ${lines[i]} =~ ^-[[:blank:]]+[^[:space:]] ]]; then
    has_bullet=true
    break
  fi
done
[[ $has_bullet == true ]] || fail "CHANGELOG.md entry for $version has no changelog bullets"

if [[ $command == finalize ]]; then
  [[ $dated == false ]] || exit 0
  (( entry == first )) || fail 'Only the first section can be finalized'
  lines[entry]="## [${version#v}] - ${3:-$(date -u +%F)}"
  lines[links]="[${version#v}]: $base$version"
  write_changelog
else
  while [[ ${lines[start]} =~ ^[[:space:]]*$ ]]; do ((start += 1)); done
  while [[ ${lines[end-1]} =~ ^[[:space:]]*$ ]]; do ((end -= 1)); done
  printf '%s\n' "${lines[@]:start:end-start}"
fi
