#!/usr/bin/env bash
# Run this checkout through the real dgryski/tinygo-test-corpus runner,
# exactly as the TinyGo maintainers' CI will, before opening the PR.
#
# The runner tests repos under its working directory and, with -no-update,
# does not clone or pull. We point NimbleTerminal/tinygo-corpus at this
# checkout with a symlink, so local edits are what get tested.
#
# usage: scripts/harness.sh [native|wasip1|wasip2 ...]   (default: all three)
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
work="$root/.harness"
targets=("${@:-native wasip1 wasip2}")
read -r -a targets <<<"${targets[*]}"

mkdir -p "$work/run/_corpus/NimbleTerminal"
if [[ -d "$work/runner/.git" ]]; then
  git -C "$work/runner" pull -q
else
  git clone -q https://github.com/dgryski/tinygo-test-corpus "$work/runner"
fi
(cd "$work/runner" && go build -o "$work/corpus-runner" .)

(cd "$root" && go run ./tools/ntsync snippet) >"$work/repos.yaml"
ln -sfn "$root" "$work/run/_corpus/NimbleTerminal/tinygo-corpus"

status=0
cd "$work/run"
for target in "${targets[@]}"; do
  flag=()
  [[ "$target" != native ]] && flag=("-$target")
  echo "== $target"
  "$work/corpus-runner" -config "$work/repos.yaml" -no-update -k -run 'NimbleTerminal/' ${flag[@]+"${flag[@]}"} || status=1
done
exit $status
