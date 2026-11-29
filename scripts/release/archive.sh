#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "$0")/../.." && pwd)"
out="$root/dist/release"
rm -rf "$out"
mkdir -p "$out"

for dir in "$root"/dist/npm/command-shortner-*/; do
  name="$(basename "$dir" | sed 's/^command-shortner-/boost-/')"
  if [ -f "$dir/bin/boost.exe" ]; then
    (cd "$dir/bin" && zip -q "$out/$name.zip" boost.exe)
  else
    tar -czf "$out/$name.tar.gz" -C "$dir/bin" boost
  fi
done

(cd "$out" && sha256sum * > checksums.txt)
echo "release files are in dist/release"
