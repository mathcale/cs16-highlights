#!/usr/bin/env bash
# Copies the license of every library built into the binaries to a folder.
# usage: scripts/licenses.sh <folder>
set -euo pipefail

out="${1:?usage: scripts/licenses.sh <folder>}"
mkdir -p "$out"

collect() { # <name> <source folder>
  local file found=""
  while IFS= read -r file; do
    mkdir -p "$out/$1"
    cp "$file" "$out/$1/"
    found=1
  done < <(find "$2" -maxdepth 1 -type f \
    \( -iname 'licen[cs]e*' -o -iname 'copying*' -o -iname 'notice*' -o -iname 'third_party*' \))
  [ -n "$found" ] || echo "no license file: $1" >&2
}

module="$(go list -m)"
go list -deps -tags production -f '{{with .Module}}{{.Path}} {{.Dir}}{{end}}' ./cmd/... | sort -u |
  while read -r path dir; do
    [ "$path" = "$module" ] || collect "go/$path" "$dir"
  done
collect go/std "$(go env GOROOT)"

root="$PWD/frontend/node_modules/"
(cd frontend && npm ls --omit=dev --all --parseable) | grep -F "$root" | sort -u |
  while read -r dir; do
    collect "npm/${dir#"$root"}" "$dir"
  done
cp "$root/xash-cs-demo/engine/LICENSE" "$out/npm/xash-cs-demo/LICENSE.engine"
cp "$root/xash-cs-demo/assets/fonts/"*.txt "$out/npm/xash-cs-demo/"
