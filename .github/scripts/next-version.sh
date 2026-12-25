#!/usr/bin/env bash
set -euo pipefail

# Empty output means this PR does not require a release.
pattern='^([a-z]+)(\([^)]+\))?(!)?:[[:space:]]+[^[:space:]]'
[[ $1 =~ $pattern ]] || exit 0
type=${BASH_REMATCH[1]}
breaking=${BASH_REMATCH[3]:-}
if [[ -z $breaking && $type != feat && $type != fix && $type != perf ]]; then
  exit 0
fi

number='(0|[1-9][0-9]*)'
latest=v0.0.0
while read -r tag; do
  [[ $tag =~ ^v$number\.$number\.$number$ ]] || continue
  # Skip retries and older commits already included in a newer release.
  if git merge-base --is-ancestor HEAD "$tag"; then
    exit 0
  fi
  latest=$tag
  break
done <<< "$(git tag --sort=-version:refname)"

IFS=. read -r major minor patch <<< "${latest#v}"
if [[ -n $breaking ]]; then
  echo "v$((major + 1)).0.0"
elif [[ $type == feat ]]; then
  echo "v$major.$((minor + 1)).0"
else
  echo "v$major.$minor.$((patch + 1))"
fi
