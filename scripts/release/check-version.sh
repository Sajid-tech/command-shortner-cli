#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "$0")/../.." && pwd)"
version="$(tr -d '[:space:]' < "$root/VERSION")"

if ! echo "$version" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$'; then
  echo "::error::VERSION contains '$version', which is not a valid version like 3.0.1"
  exit 1
fi

notes=false
if grep -Eq "^## \[$(printf '%s' "$version" | sed 's/[.]/\\./g')\]" "$root/CHANGELOG.md"; then
  notes=true
fi

published="$(npm view "command-shortner@$version" version 2>/dev/null || true)"
echo "version=$version"
echo "notes=$notes"
if [ "$published" = "$version" ]; then
  echo "publish=false"
else
  echo "publish=true"
fi
