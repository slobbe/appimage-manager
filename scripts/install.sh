#!/bin/sh
set -eu

fail() {
  printf 'error: %s\n' "$1" >&2
  exit 1
}

is_version() {
  printf '%s\n' "$1" | grep -Eq '^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-((0|[1-9][0-9]*|[A-Za-z-][0-9A-Za-z-]*)(\.(0|[1-9][0-9]*|[A-Za-z-][0-9A-Za-z-]*))*))?$'
}

sha256_file() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{ print $1 }'
  elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$1" | awk '{ print $1 }'
  else
    fail 'sha256sum or shasum is required to verify downloads'
  fi
}

repo='slobbe/appimage-manager'
requested="${AIM_VERSION:-}"
case "$requested" in
  *[!0-9a-zA-Z.-]*) fail 'Invalid AIM_VERSION' ;;
esac

version="${requested#v}"
if [ -n "$requested" ] && ! is_version "$version"; then
  fail 'AIM_VERSION must be a version such as 0.19.0 or v0.19.0'
fi

install_dir="${AIM_INSTALL_DIR:-${HOME}/.local/bin}"
data_home="${XDG_DATA_HOME:-${HOME}/.local/share}"
machine="$(uname -m)"
case "$machine" in
  x86_64 | amd64) goarch='amd64' ;;
  aarch64 | arm64) goarch='arm64' ;;
  *) fail "unsupported architecture: $machine" ;;
esac

mkdir -p "$install_dir"
stagedir="$(mktemp -d "${install_dir}/.aim-install.XXXXXX")"
tmpdir=''
cleanup() {
  [ -z "$tmpdir" ] || rm -rf "$tmpdir"
  rm -rf "$stagedir"
}
trap cleanup 0
trap 'exit 1' HUP INT TERM
tmpdir="$(mktemp -d)"

if [ -n "$version" ]; then
  tag="v${version}"
  base="https://github.com/${repo}/releases/download/${tag}"
else
  base="https://github.com/${repo}/releases/latest/download"
fi
curl -fsSL "${base}/checksums.txt" -o "${tmpdir}/checksums.txt"
selection="$(awk -v arch="$goarch" -v requested="$version" '
  {
    name = $2
    sub(/^\*/, "", name)
    sub(/^.*\//, "", name)
    if (name !~ ("^aim-v?[0-9][0-9A-Za-z.+-]*-linux-" arch "[.]tar[.]gz$")) next
    release = name
    sub("-linux-" arch "[.]tar[.]gz$", "", release)
    sub(/^aim-/, "", release)
    sub(/^v/, "", release)
    if (requested != "" && release != requested) next
    count++
    hash = tolower($1)
    archive = name
    selected_version = release
  }
  END {
    if (count == 1) print hash, archive, selected_version
    else exit 1
  }
' "${tmpdir}/checksums.txt")" || fail "checksums.txt has no unique archive for ${version:-latest} on $goarch"
expected=${selection%% *}
selection=${selection#* }
archive_name=${selection%% *}
release_version=${selection#* }
is_version "$release_version" || fail 'checksums.txt contains an invalid release version'

case "$expected" in
  '' | *[!0123456789abcdefABCDEF]*) fail "checksums.txt contains an invalid SHA-256 for $archive_name" ;;
esac
[ "${#expected}" -eq 64 ] || fail "checksums.txt contains an invalid SHA-256 for $archive_name"

curl -fsSL "${base}/${archive_name}" -o "${tmpdir}/${archive_name}"
actual="$(sha256_file "${tmpdir}/${archive_name}")"

[ "$actual" = "$expected" ] || fail 'downloaded archive SHA-256 does not match checksums.txt'

mkdir "${tmpdir}/unpack"
tar -xzf "${tmpdir}/${archive_name}" -C "${tmpdir}/unpack"
binary="$(find "${tmpdir}/unpack" -type f \( -name aim -o -name "aim-*-linux-${goarch}" \) -print | sed -n '1p')"
[ -n "$binary" ] || fail "archive does not contain aim or a versioned $goarch binary"
cp "$binary" "${stagedir}/aim"
chmod 0755 "${stagedir}/aim"
mv -fT "${stagedir}/aim" "${install_dir}/aim"

# Before 0.21, gen required --dir and named the Bash completion aim.bash.
generate() {
  "${install_dir}/aim" gen "$@" >/dev/null 2>&1 && return 0
  case "${2:-man}" in
    man) dir=man/man1 ;;
    bash) dir=bash-completion/completions ;;
    zsh) dir=zsh/site-functions ;;
    fish) dir=fish/vendor_completions.d ;;
  esac
  dest="${data_home}/${dir}"
  if [ "${2:-}" = bash ]; then
    "${install_dir}/aim" gen completion bash --dir "$tmpdir" >/dev/null 2>&1 &&
      mkdir -p "$dest" && cp "$tmpdir/aim.bash" "$dest/aim"
  else
    "${install_dir}/aim" gen "$@" --dir "$dest" >/dev/null 2>&1
  fi
}

generate man || printf 'warning: could not install man pages\n' >&2
for shell in bash zsh fish; do
  generate completion "$shell" || printf 'warning: could not install %s completion\n' "$shell" >&2
done

printf 'aim %s installed to %s\n' "$release_version" "${install_dir}/aim"
case ":${PATH:-}:" in
  *:"$install_dir":*) ;;
  *) printf 'Add %s to your PATH to run aim.\n' "$install_dir" ;;
esac
