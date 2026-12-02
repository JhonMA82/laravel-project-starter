#!/usr/bin/env bash
set -euo pipefail

root="${1:-.}"
found=()
while IFS= read -r -d '' path; do
    found+=("$path")
done < <(
    find "$root" \
        -path "$root/.git" -prune -o \
        -path '*/node_modules' -prune -o \
        -path '*/target' -prune -o \
        \( -name '*.php' -o -name '*.phtml' -o -name 'composer.json' -o -name 'composer.lock' -o -name 'artisan' -o -name 'vendor' \) -print0
)

if ((${#found[@]} > 0)); then
    printf '::error::Found Laravel PHP artifacts in a Laravel Rust repository:\n' >&2
    printf '  %s\n' "${found[@]}" >&2
    exit 1
fi

printf 'OK: no PHP, Composer or Artisan artifacts\n'
