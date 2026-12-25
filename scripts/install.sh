#!/bin/sh
set -eu

fail() { echo "ssherpa: $*" >&2; exit 1; }
fetch() { curl --proto '=https' -fsSL "$@"; }

case $(uname -s) in
  Linux) os=linux ;;
  Darwin) os=darwin ;;
  *) fail "Expected Linux or macOS" ;;
esac
case $(uname -m) in
  x86_64|amd64) arch=amd64 ;;
  arm64|aarch64) arch=arm64 ;;
  *) fail "Expected AMD64 or ARM64" ;;
esac

releases=https://github.com/vbobovoz/ssherpa/releases
version=${1:-}
if [ -z "$version" ]; then
  url=$(fetch -o /dev/null -w '%{url_effective}' "$releases/latest")
  version=${url##*/}
fi
case "$version" in ''|*[!v0-9.]*) fail "No valid release found" ;; esac
printf '%s\n' "$version" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+$' || fail "Expected vX.Y.Z"

archive="ssherpa-$version-$os-$arch.tar.gz"
base="$releases/download/$version"
bin="$HOME/.local/bin"
mkdir -p "$bin"
tmp=$(mktemp -d "$bin/.ssherpa.XXXXXXXX")
trap 'rm -rf "$tmp"' EXIT
cd "$tmp"
fetch "$base/$archive" -o "$archive"
fetch "$base/SHA256SUMS" -o SHA256SUMS
expected=$(awk -v file="$archive" '$2 == file { print $1 }' SHA256SUMS)
if command -v sha256sum >/dev/null; then
  sum=$(sha256sum "$archive")
else
  sum=$(shasum -a 256 "$archive")
fi
[ "$expected" = "${sum%% *}" ] || fail "SHA-256 mismatch"
tar -xzf "$archive" ssherpa
chmod 755 ssherpa
[ ! -d "$bin/ssherpa" ] || fail "Destination is a directory"
mv -f ssherpa "$bin/ssherpa"
echo "Installed ssherpa $version at $bin/ssherpa"
case ":$PATH:" in
  *":$bin:"*) ;;
  *) echo 'Add export PATH="$HOME/.local/bin:$PATH" to your shell profile.' ;;
esac
