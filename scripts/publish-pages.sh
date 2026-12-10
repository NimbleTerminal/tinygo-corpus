#!/usr/bin/env bash
# Archive one benchmark run on the gh-pages branch and rebuild the site:
# runs/<stamp>/bench.{txt,json,html,md}, runs.html, index.html.
#
# usage: scripts/publish-pages.sh reports/bench-STAMP-PID.json
# env:   PAGES_REMOTE=origin  remote to publish to
#        PAGES_BRANCH=gh-pages branch holding the site
#        PAGES_HOME=<url>     project link on every page (default: the GitHub repo in Actions)
set -euo pipefail

[[ $# -eq 1 ]] || { echo "usage: $0 reports/bench-STAMP-PID.json" >&2; exit 2; }
root=$(cd "$(dirname "$0")/.." && pwd)
json="$(cd "$(dirname "$1")" && pwd)/$(basename "$1")"
base=${json%.json}
name=$(basename "$base")
stamp=${name#bench-}
stamp=${stamp%-*}
if [[ ! $stamp =~ ^[0-9]{8}T[0-9]{6}Z$ ]]; then
  echo "cannot read a run stamp from $1" >&2
  exit 1
fi
for ext in txt json html md; do
  [[ -f $base.$ext ]] || { echo "missing $base.$ext" >&2; exit 1; }
done

remote=${PAGES_REMOTE:-origin}
branch=${PAGES_BRANCH:-gh-pages}
tmp=$(mktemp -d)
site="$tmp/site"
orphan=""
cleanup() {
  git -C "$root" worktree remove --force "$site" 2>/dev/null || true
  [[ -z $orphan ]] || git -C "$root" branch -D -q "$orphan" 2>/dev/null || true
  rm -rf "$tmp"
}
trap cleanup EXIT

cd "$root"
if git ls-remote --exit-code --heads "$remote" "$branch" >/dev/null; then
  git fetch -q "$remote" "$branch"
  git worktree add -q --detach "$site" FETCH_HEAD
else
  echo "Creating $branch on $remote"
  orphan="publish-pages-$$"
  git worktree add -q --orphan -b "$orphan" "$site"
fi

mkdir -p "$site/runs/$stamp"
for ext in txt json html md; do
  cp "$base.$ext" "$site/runs/$stamp/bench.$ext"
done
# Link every page to the repository; in Actions this is the repo running it.
home=${PAGES_HOME:-}
if [[ -z "$home" && -n "${GITHUB_REPOSITORY:-}" ]]; then
  home="${GITHUB_SERVER_URL:-https://github.com}/$GITHUB_REPOSITORY"
fi
go run ./tools/benchreport site "$site" ${home:+"$home"}

git -C "$site" add -A
git -C "$site" -c user.name="github-actions[bot]" \
  -c user.email="41898282+github-actions[bot]@users.noreply.github.com" \
  commit -q -m "Benchmarks $stamp"
git -C "$site" push -q "$remote" "HEAD:refs/heads/$branch"
echo "Published runs/$stamp to $remote/$branch"
