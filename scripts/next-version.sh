#!/usr/bin/env bash
set -euo pipefail

current_version="${1:?usage: next-version.sh <current-version> < commit-subjects}"

subject_pattern='^(feat|fix|perf|refactor)(\(([^)]*)\))?(!)?: '
ignored_scope_pattern='^(site|ci|docs)$'

no_bump=0
patch_bump=1
minor_bump=2
major_bump=3

bump_of() {
  local subject="$1"
  if ! [[ "$subject" =~ $subject_pattern ]]; then
    echo "$no_bump"
    return
  fi
  local type="${BASH_REMATCH[1]}"
  local scope="${BASH_REMATCH[3]}"
  local breaking="${BASH_REMATCH[4]}"
  if [[ "$scope" =~ $ignored_scope_pattern ]]; then
    echo "$no_bump"
  elif [[ -n "$breaking" ]]; then
    echo "$major_bump"
  elif [[ "$type" == feat ]]; then
    echo "$minor_bump"
  else
    echo "$patch_bump"
  fi
}

highest_bump=$no_bump
while IFS= read -r subject; do
  bump=$(bump_of "$subject")
  if (( bump > highest_bump )); then
    highest_bump=$bump
  fi
done

IFS=. read -r major minor patch <<<"$current_version"

if (( highest_bump == major_bump && major == 0 )); then
  highest_bump=$minor_bump
fi

case "$highest_bump" in
  "$major_bump") echo "$((major + 1)).0.0" ;;
  "$minor_bump") echo "$major.$((minor + 1)).0" ;;
  "$patch_bump") echo "$major.$minor.$((patch + 1))" ;;
esac
