#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
if (( $# == 0 )); then
  set -- go "${TINYGO:-tinygo}"
fi

packages=()
stacks=()
repo_tags=()
list=$(go run ./tools/ntsync list)
while IFS=$'\t' read -r dir skip skipwasi stack stackwasi tags; do
  [[ -n "${ONLY:-}" && ! "$dir" =~ $ONLY ]] && continue
  if grep -Eq '^func[[:space:]]+Benchmark[^[:space:](]*[[:space:]]*\(' "$dir"/*_test.go 2>/dev/null; then
    packages+=("$dir")
    stacks+=("$stack")
    repo_tags+=("$tags")
  fi
done <<< "$list"
if (( ${#packages[@]} == 0 )); then
  echo "No benchmark packages matched." >&2
  exit 1
fi

stamp=$(date -u +%Y%m%dT%H%M%SZ)
mkdir -p reports
report="reports/bench-$stamp-$$.txt"
echo "Writing $report"
bench_tmp=$(mktemp -d)
trap 'rm -rf "$bench_tmp"' EXIT
measure="$PWD/scripts/measure.py"
binary="$bench_tmp/bench.test"
failed=0
{
  echo "timestamp: $stamp"
  echo "host: $(uname -sm)"
  cpu=$(sysctl -n machdep.cpu.brand_string 2>/dev/null || awk -F ': ' '/^model name/{print $2;exit}' /proc/cpuinfo 2>/dev/null || true)
  echo "cpu: $cpu"
  echo "target: native"
  echo "commit: $(git rev-parse HEAD)"
  if [[ -n "$(git status --porcelain)" ]]; then echo "dirty: true"; else echo "dirty: false"; fi
  for tool in "$@"; do
    echo "requested toolchain: $tool"
    if ! exe=$(command -v "$tool") || ! version=$("$exe" version); then
      echo "Unavailable toolchain: $tool" >&2
      failed=1
      continue
    fi
    [[ "$exe" = /* ]] || exe="$PWD/$exe"
    echo
    echo "toolchain: $version"
    echo "executable: $exe"
    if [[ "$version" == "go version "* ]]; then
      echo "benchmark procs: ${GOMAXPROCS:-1}"
    fi
    for i in "${!packages[@]}"; do
      dir=${packages[i]}
      args=(test -c -o "$binary")
      [[ "${repo_tags[i]}" == - ]] || args+=("-tags=${repo_tags[i]}")
      flags=('-test.run=^$' "-test.bench=${BENCH:-.}" "-test.benchtime=${BENCHTIME:-1s}" "-test.count=${COUNT:-3}" -test.benchmem)
      if [[ "$version" == "tinygo version "* ]]; then
        args+=("-gc=${GC:-boehm}" "-opt=${OPT:-2}")
        [[ "${stacks[i]}" == - ]] || args+=("-stack-size=${stacks[i]}")
      else
        flags+=("-test.cpu=${GOMAXPROCS:-1}")
      fi
      echo
      echo "package: $dir"
      printf 'command: %q ' "$exe"
      printf '%q ' "${args[@]}"
      printf '&& %q ' "$binary"
      printf '%q ' "${flags[@]}"
      echo
      if ! (cd "$dir" && "$exe" "${args[@]}" && python3 "$measure" "$binary" "${flags[@]}"); then
        echo "FAILED: $dir ($tool)"
        failed=1
      fi
    done
  done
  exit "$failed"
} 2>&1 | tee "$report" || failed=$?
go run ./tools/benchreport "$report"
echo "Reports: $report ${report%.txt}.json ${report%.txt}.html ${report%.txt}.md"
exit "$failed"
