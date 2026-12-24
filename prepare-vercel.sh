#!/usr/bin/env bash
set -euo pipefail

source_checkout=$1
revision=$2
output=$3
repo_root=$(cd "$(dirname "$0")" && pwd)
overlay_dir="$repo_root/overlay"

mkdir "$output"
# The upstream release workflows use upstream-specific infrastructure.
git -C "$source_checkout" archive "$revision" | tar --exclude='.github/workflows' -x -C "$output"
cd "$output"

for file in main.go vercel.json; do
  if [[ -e "$file" || -L "$file" ]]; then
    printf 'Upstream now owns %s. Review the Vercel overlay before deploying.\n' "$file" >&2
    exit 1
  fi
  cp "$overlay_dir/$file" "$file"
done

git apply --check "$overlay_dir/web.patch"
git apply "$overlay_dir/web.patch"
git apply --check "$overlay_dir/frontend/templates.patch"
git apply "$overlay_dir/frontend/templates.patch"
{
  printf '\n'
  cat "$overlay_dir/frontend/interface.css"
} >> internal/web/templates/static/css/style.css

readme=$(mktemp README.XXXXXX)
{
  head -n 1 README.md
  printf '\n'
  cat "$repo_root/docs/vercel-readme.md"
  tail -n +2 README.md
} > "$readme"
chmod 644 "$readme"
mv "$readme" README.md
