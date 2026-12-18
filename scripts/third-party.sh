#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

# Writes each source third_party/pins.toml pins into third_party/, checking each crate against its sha256.
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
field() { sed -nE "s/.* $1 = \"([^\"]*)\".*/\1/p" <<<"$2"; }

grep -E '^[a-z0-9-]+ = \{' third_party/pins.toml | while read -r pin; do
  name=${pin%% *}
  crate=$(field crate "$pin")-$(field version "$pin")
  curl -fsSL "https://static.crates.io/crates/$(field crate "$pin")/$crate.crate" -o "$work/$crate.crate"
  echo "$(field sha256 "$pin")  $work/$crate.crate" | sha256sum --check --quiet
  tar -xzf "$work/$crate.crate" -C "$work"
  rm -rf "third_party/$name"
  for path in $(field paths "$pin"); do
    mkdir -p "third_party/$name/$(dirname "$path")"
    cp -R "$work/$crate/$path" "third_party/$name/$path"
  done
  [ -z "$(field license "$pin")" ] || curl -fsSL "$(field license "$pin")" -o "third_party/$name/LICENSE"
done
