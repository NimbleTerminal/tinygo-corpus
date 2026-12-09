#!/usr/bin/env bash
# Run every corpus package under TinyGo the way dgryski/tinygo-test-corpus
# does: `tinygo test` inside the package directory, -gc=precise,
# -tags=runtime_asserts, with the manifest's skip / skipwasi / stacksize.
#
# usage: scripts/test.sh [native|wasip1|wasip2 ...]   (default: all three)
# env:   ONLY=regexp   only package dirs matching it
#        GC=precise    garbage collector to pass to tinygo
#        TINYGO=tinygo compiler to run
set -uo pipefail

cd "$(dirname "$0")/.."
targets=("${@:-native wasip1 wasip2}")
read -r -a targets <<<"${targets[*]}"
TINYGO=${TINYGO:-tinygo}
GC=${GC:-precise}
ONLY=${ONLY:-}

list=$(go run ./tools/ntsync list) || exit 1
pass=0
fail=0
skipped=0
failures=()

for target in "${targets[@]}"; do
  while IFS=$'\t' read -r dir skip skipwasi stack stackwasi tags; do
    [[ -n "$ONLY" && ! "$dir" =~ $ONLY ]] && continue
    skips=()
    [[ "$skip" != "-" ]] && skips+=("$skip")
    if [[ "$target" != native ]]; then
      [[ "$stackwasi" == "-" ]] || stack="$stackwasi"
      if [[ "$skipwasi" == true ]]; then
        skipped=$((skipped + 1))
        continue
      fi
      [[ "$skipwasi" != "-" ]] && skips+=("$skipwasi")
    fi
    [[ "$tags" == - ]] && tags=""
    args=(test "-target=${target/native/}" "-gc=$GC" "-tags=runtime_asserts${tags:+ $tags}")
    [[ "$stack" != "-" ]] && args+=("-stack-size=$stack")
    if ((${#skips[@]})); then
      args+=("-skip=$(IFS='|'; echo "${skips[*]}")")
    fi
    printf '%-8s %-48s ' "$target" "$dir"
    log=$(mktemp)
    start=$SECONDS
    if (cd "$dir" && "$TINYGO" "${args[@]}") >"$log" 2>&1; then
      echo "ok    $((SECONDS - start))s"
      pass=$((pass + 1))
    else
      echo "FAIL  $((SECONDS - start))s"
      fail=$((fail + 1))
      failures+=("$target $dir")
      sed 's/^/    | /' "$log" | tail -25
    fi
    rm -f "$log"
  done <<<"$list"
done

echo
echo "passed $pass, failed $fail, skipped $skipped"
for f in ${failures[@]+"${failures[@]}"}; do echo "  FAIL $f"; done
((fail == 0))
