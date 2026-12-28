#!/usr/bin/env bash
set -euo pipefail

fail() { echo "$*" >&2; exit 1; }

usage='usage: changelog.sh finalize vX.Y.Z [YYYY-MM-DD] | extract vX.Y.Z[-pre]'
number='(0|[1-9][0-9]*)'
version="$number\\.$number\\.$number"
part="($number|[A-Za-z-][0-9A-Za-z-]*)"
case ${1-} in
  finalize) [[ ($# == 2 || $# == 3) && $2 =~ ^v$version$ ]] || fail "$usage" ;;
  extract) [[ $# == 2 && $2 =~ ^v$version(-$part(\.$part)*)?$ ]] || fail "$usage" ;;
  *) fail "$usage" ;;
esac

base=${2%%-*}
release=${base#v}
file=CHANGELOG.md
mapfile -t lines < "$file"
# Only release headings and the reference footer delimit release notes.
first=-1 pending=-1 match=-1 footer=${#lines[@]} previous=''
pattern="^## \\[($version)\\] - [0-9]{4}-[0-9]{2}-[0-9]{2}$"
for i in "${!lines[@]}"; do
  line=${lines[i]}
  if [[ $line =~ ^\[(Unreleased|[0-9.]+)\]: ]]; then footer=$i; break; fi
  [[ $line == '## '* ]] || continue
  if (( first < 0 )); then first=$i; fi
  if [[ $line == '## [Unreleased]' ]]; then
    (( first == i )) || fail 'Unreleased must come first and appear only once'
    pending=$i
    continue
  fi
  [[ $line =~ $pattern ]] || fail "Invalid changelog heading: $line"
  current=${BASH_REMATCH[1]}
  date -u -d "${line##* }" >/dev/null || fail "Invalid release date: $line"
  if [[ -z $previous ]]; then previous=$current; fi
  if [[ $current == "$release" ]]; then
    (( match < 0 )) || fail "Duplicate entry for $base"
    match=$i
  fi
done

entry=$match
if (( entry < 0 )) && [[ $1 == finalize || $2 != "$base" ]]; then entry=$pending; fi
(( entry >= 0 )) || fail "No changelog entry for $2"
start=$((entry + 1))
end=$start
while (( end < footer )) && [[ ${lines[end]} != '## '* ]]; do ((end+=1)); done
while (( start < end )) && [[ -z ${lines[start]} ]]; do ((start+=1)); done
while (( end > start )) && [[ -z ${lines[end-1]} ]]; do ((end-=1)); done
notes=$(printf '%s\n' "${lines[@]:start:end-start}")
grep -Eq '^- +[^[:space:]]' <<< "$notes" || fail "No changelog bullets for $2"
if [[ $1 == extract ]]; then
  printf '%s\n' "$notes"
  exit 0
fi

(( entry == first )) || fail "Cannot finalize historical release $base"
(( entry == pending )) || exit 0 # Preserve the date on retries.
[[ -n $previous ]] || fail 'Missing previous release'
day=${3-$(date -u +%F)}
if [[ ! $day =~ ^[0-9]{4}-[0-9]{2}-[0-9]{2}$ ]] || ! date -u -d "$day" >/dev/null; then
  fail 'Invalid release date'
fi
lines[entry]="## [$release] - $day"
link="[$release]: https://github.com/slobbe/appimage-manager/compare/v$previous...$base"
if (( footer == ${#lines[@]} )); then lines+=(''); footer=${#lines[@]}; fi
if [[ ${lines[footer]-} == '[Unreleased]:'* ]]; then unset 'lines[footer]'; fi
tmp=$(mktemp CHANGELOG.md.XXXXXX)
trap 'rm -f "$tmp"' EXIT
printf '%s\n' "${lines[@]:0:footer}" "$link" "${lines[@]:footer}" > "$tmp"
chmod --reference="$file" "$tmp"
mv "$tmp" "$file"
