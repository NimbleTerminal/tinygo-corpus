# Corpus benchmarks

20261209T120000Z · Go 1.27.4 vs TinyGo 0.44.0 · Darwin arm64

**Settings** (flags shared by every package):

- Go 1.27.4: build defaults · run `-test.benchtime=100x -test.count=3 -test.cpu=1`
- TinyGo 0.44.0: build `-gc=precise` · run `-test.benchtime=100x -test.count=3`

Per-package flags such as -stack-size come from corpus.yaml; the full commands are under Run details.

| | Speed | Test binary | Peak memory |
|---|---|---|---|
| TinyGo 0.44.0 vs Go 1.27.4 | 1.4× slower (1 faster · 2 slower · 0 about the same) | 4.0× smaller (6.7× smaller gzipped) | 2.0× less |

## Packages

Largest speed difference first; median values per operation.

- **beta**: ~4.0× slower · binary — · peak memory — · worst Walk ~4.0× slower
- **alpha**: 1.2× faster · binary 4.0× smaller · peak memory 2.0× less · worst Parse 1.5× slower · best Render 2.0× faster

<details><summary>beta: 1 benchmark</summary>

test binary 4.0 MB → — · gzipped 2.0 MB → — · peak RSS 8.0 MB → — · elapsed 50.0 ms → —

| Benchmark | Go 1.27.4 | TinyGo 0.44.0 | vs TinyGo 0.44.0 | Memory/op | Allocs/op |
|---|---:|---:|---|---|---|
| Walk | 500 ns | 2.00 µs | ~4.0× slower | 0 B → 0 B (same) | 0 → 0 (same) |

</details>

<details><summary>alpha: 2 benchmarks</summary>

test binary 4.0 MB → 1.0 MB (4.0× smaller) · gzipped 2.0 MB → 300 KB (6.7× smaller) · peak RSS 8.0 MB → 4.0 MB (2.0× less) · elapsed 50.0 ms → 20.0 ms (2.5× faster)

| Benchmark | Go 1.27.4 | TinyGo 0.44.0 | vs TinyGo 0.44.0 | Memory/op | Allocs/op |
|---|---:|---:|---|---|---|
| Parse | 1.00 µs | 1.50 µs | 1.5× slower | 512 B → 640 B (1.3× more) | 4 → 5 (1.3× more) |
| Render | 2.00 µs | 1.00 µs | 2.0× faster | 0 B → 0 B (same) | 0 → 0 (same) |
| ↳ rects/op | 161 | 170 | 1.1× more | | |

</details>

## Failures

- FAILED: mods/beta (tinygo)

<details><summary>Run details</summary>

- 20261209T120000Z · Darwin arm64 · CPU Apple M5 Max · target native
- commit `0123456789abcdef0123456789abcdef01234567`

| Toolchain | Version | Executable | GOMAXPROCS |
|---|---|---|---|
| Go 1.27.4 | go version go1.27.4 darwin/arm64 | /usr/local/go/bin/go | 1 |
| TinyGo 0.44.0 | tinygo version 0.44.0 darwin/arm64 (using go version go1.27.4 and LLVM version 22.1.4) | /opt/homebrew/bin/tinygo | — |

```
Go 1.27.4 · mods/alpha: /usr/local/go/bin/go test -c -o /tmp/bench.test && /tmp/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=3 -test.benchmem -test.cpu=1
Go 1.27.4 · mods/beta: /usr/local/go/bin/go test -c -o /tmp/bench.test && /tmp/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=3 -test.benchmem -test.cpu=1
TinyGo 0.44.0 · mods/alpha: /opt/homebrew/bin/tinygo test -c -o /tmp/bench.test -gc=precise && /tmp/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=3 -test.benchmem
TinyGo 0.44.0 · mods/beta: /opt/homebrew/bin/tinygo test -c -o /tmp/bench.test -gc=precise && /tmp/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=3 -test.benchmem
```

</details>
