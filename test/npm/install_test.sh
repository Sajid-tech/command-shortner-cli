#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "$0")/../.." && pwd)"
version="${1:-0.0.0-local}"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
npm_cache="$(npm config get cache)"
export GOPATH="$(go env GOPATH)" GOMODCACHE="$(go env GOMODCACHE)" GOCACHE="$(go env GOCACHE)"
export HOME="$work/user" npm_config_cache="$npm_cache" SHELL=/bin/bash
mkdir -p "$HOME"

case "$(uname -s)-$(uname -m)" in
  Linux-x86_64) platform=linux-x64 ;;
  Linux-aarch64|Linux-arm64) platform=linux-arm64 ;;
  Darwin-x86_64) platform=darwin-x64 ;;
  Darwin-arm64) platform=darwin-arm64 ;;
  *) echo "unsupported system for this test"; exit 1 ;;
esac

cd "$root"
node scripts/npm/build.mjs "$version" --current
for d in dist/npm/*/; do (cd "$d" && npm pack --pack-destination "$work" >/dev/null); done

check() {
  local prefix="$1" label="$2"
  export BOOST_HOME="$work/home-$label" BOOST_NO_UPDATE_CHECK=1
  "$prefix/bin/boost" --version | grep -q "boost $version"
  "$prefix/bin/command-shortner" add hi "echo hello from npm" >/dev/null
  "$prefix/bin/boost" hi | grep -q "hello from npm"
  set +e
  "$prefix/bin/boost" missing-alias >/dev/null 2>&1
  code=$?
  set -e
  [ "$code" = "1" ] || { echo "$label: exit code was $code, expected 1"; exit 1; }
  echo "ok: $label"
}

npm install -g --prefix "$work/native" "$work/command-shortner-$platform-$version.tgz" "$work/command-shortner-$version.tgz" >/dev/null 2>&1
file -L "$work/native/bin/boost" | grep -qv "script" || { echo "postinstall did not swap in the native binary"; exit 1; }
check "$work/native" "native binary"

npm install -g --ignore-scripts --prefix "$work/launcher" "$work/command-shortner-$platform-$version.tgz" "$work/command-shortner-$version.tgz" >/dev/null 2>&1
check "$work/launcher" "node launcher (install scripts off)"

tar -tzf "$work/command-shortner-$version.tgz" | grep -Eq '\.go$' && { echo "Go source leaked into the npm package"; exit 1; }
if [ -z "${CI:-}" ]; then
  grep -q "boost shell setup (command-shortner)" "$HOME/.bashrc" || { echo "install did not set up the shell"; exit 1; }
  echo "ok: shell setup added to the (temporary) .bashrc"
fi
echo "all npm install checks passed"
