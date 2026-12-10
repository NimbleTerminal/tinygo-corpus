# Corpus benchmarks

20261210T180325Z · Go 1.27.5 vs TinyGo 0.45.0 vs TinyGo 0.46.0-dev-fe75c930 · Linux x86_64

**Settings** (flags shared by every package):

- Go 1.27.5: build `-tags=noasm` · run `-test.benchtime=100x -test.count=5 -test.cpu=1`
- TinyGo 0.45.0: build `-tags=noasm -gc=boehm -opt=2` · run `-test.benchtime=100x -test.count=5`
- TinyGo 0.46.0-dev-fe75c930: build `-tags=noasm -gc=boehm -opt=2` · run `-test.benchtime=100x -test.count=5`

TinyGo is built with the -opt level shown above for speed; TinyGo's default is -opt=z, which optimizes for size, so these test binaries are larger and usually faster than a default build. Per-package flags such as -stack-size come from corpus.yaml; the full commands are under Run details.

> ⚠ Most results have fewer than 3 samples or more noise than difference. Treat small differences as unreliable (marked ~).

| | Speed | Test binary | Peak memory |
|---|---|---|---|
| TinyGo 0.45.0 vs Go 1.27.5 | ~2.0× faster (22 faster · 7 slower · 7 about the same) | 1.1× larger (2.1× smaller gzipped) | 3.6× more |
| TinyGo 0.46.0-dev-fe75c930 vs Go 1.27.5 | ~2.0× faster (18 faster · 14 slower · 4 about the same) | 1.2× larger (1.9× smaller gzipped) | 4.5× more |

## Packages

Largest speed difference first; median values per operation.

- **nt3d/aabbtree**
  - TinyGo 0.45.0: 45× faster · binary 1.4× smaller · peak memory 2.8× more · best LinearRayCast 64000× faster
  - TinyGo 0.46.0-dev-fe75c930: 49× faster · binary 1.2× smaller · peak memory 3.0× more · best LinearRayCast 62000× faster
- **TinyBubbles**
  - TinyGo 0.45.0: 1.4× faster · binary about the same · peak memory 4.1× more · best RendererFirstFrame_FeatherTFT_FillRect 1.6× faster
  - TinyGo 0.46.0-dev-fe75c930: ~1.4× faster · binary 1.1× larger · peak memory 5.0× more · best RendererFirstFrame_FeatherTFT_FillRect ~1.5× faster
- **ntpdf/native/internal/rasterx**
  - TinyGo 0.45.0: 1.1× faster · binary 1.1× larger · peak memory 3.2× more · best ScannerSmallPath/full-canvas 1.2× faster
  - TinyGo 0.46.0-dev-fe75c930: 1.2× faster · binary 1.2× larger · peak memory 4.0× more · best ScannerSmallPath/full-canvas 1.3× faster
- **TinyBubbles/tinycharts**
  - TinyGo 0.45.0: ~1.1× faster · binary about the same · peak memory 2.9× more · worst BarChartHorizontal 1.5× slower · best BrailleGridDrawLine 2.4× faster
  - TinyGo 0.46.0-dev-fe75c930: ~1.2× faster · binary 1.1× larger · peak memory 3.9× more · worst LogicChart ~1.2× slower · best BrailleGridDrawLine ~2.7× faster
- **nt3d/cam**
  - TinyGo 0.45.0: ~about the same · binary 1.3× larger · peak memory 4.2× more · worst Eval/Points_10 ~1.2× slower · best Eval/Points_100 ~1.1× faster
  - TinyGo 0.46.0-dev-fe75c930: ~1.1× slower · binary 1.4× larger · peak memory 5.0× more · worst Eval/Points_1000 ~1.2× slower
- **ntlayout**
  - TinyGo 0.45.0: about the same · binary 1.5× larger · peak memory 4.5× more · worst Dashboard200Resize 1.1× slower
  - TinyGo 0.46.0-dev-fe75c930: 1.1× slower · binary 1.5× larger · peak memory 5.9× more · worst LargeMixedTree10k 1.1× slower
- **ntactor**
  - TinyGo 0.45.0: about the same · binary 1.5× larger · peak memory 3.9× more · best FlockGridIndex 1.1× faster
  - TinyGo 0.46.0-dev-fe75c930: about the same · binary 1.6× larger · peak memory 5.5× more · worst FlockGridIndex 1.1× slower
- **ntpicture/animation**
  - TinyGo 0.45.0: about the same · binary 1.2× smaller · peak memory 3.6× more · worst ReadOnlyPageDraw/ReadOnly 1.3× slower · best CompositePage/Advance ~1.1× faster
  - TinyGo 0.46.0-dev-fe75c930: about the same · binary 1.1× smaller · peak memory 4.2× more · worst ReadOnlyPageDraw/ReadOnly 1.3× slower · best CompositePage/Advance ~1.1× faster

<details><summary>nt3d/aabbtree: 6 benchmarks</summary>

test binary 6.9 MB → 4.8 MB → 5.6 MB (1.4× smaller, 1.2× smaller) · gzipped 3.9 MB → 1.3 MB → 1.5 MB (3.1× smaller, 2.7× smaller) · peak RSS 113 MB → 323 MB → 338 MB (2.8× more, 3.0× more) · elapsed 451 ms → 353 ms → 329 ms (1.3× faster, 1.4× faster)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-fe75c930 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-fe75c930 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| Insert | 409 ns | 250 ns | 203 ns | ~1.6× faster | ~2.0× faster | 255 B → 253 B → 253 B (about the same, about the same) | 0 → 0 → 0 (same, same) |
| Update | 1.08 µs | 777 ns | 740 ns | 1.4× faster | 1.5× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| QueryOverlap | 2.03 µs | 1.12 µs | 1.03 µs | 1.8× faster | 2.0× faster | 0 B → 272 B → 272 B (up from 0, up from 0) | 0 → 1 → 1 (up from 0, up from 0) |
| LinearOverlap | 60.6 µs | 3.10 ns | 3.01 ns | 20000× faster | 20000× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| RayCast | 8.75 µs | 5.26 µs | 4.81 µs | 1.7× faster | 1.8× faster | 0 B → 672 B → 672 B (up from 0, up from 0) | 0 → 1 → 1 (up from 0, up from 0) |
| LinearRayCast | 200 µs | 3.11 ns | 3.21 ns | 64000× faster | 62000× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |

</details>

<details><summary>TinyBubbles: 5 benchmarks</summary>

test binary 4.9 MB → 4.7 MB → 5.5 MB (about the same, 1.1× larger) · gzipped 2.8 MB → 1.2 MB → 1.4 MB (2.3× smaller, 2.0× smaller) · peak RSS 105 MB → 427 MB → 531 MB (4.1× more, 5.0× more) · elapsed 74.4 ms → 46.1 ms → 56.5 ms (1.6× faster, 1.3× faster)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-fe75c930 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-fe75c930 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| RendererFirstFrame_OLED_PixelFallback | 33.8 µs | 22.2 µs | 25.5 µs | 1.5× faster | ~1.3× faster | 1.6 KB → 2.2 KB → 2.2 KB (1.4× more, 1.4× more) | 2 → 2 → 2 (about the same, about the same) |
| RendererFirstFrame_FeatherTFT_FillRect | 52.1 µs | 32.1 µs | 34.0 µs | 1.6× faster | ~1.5× faster | 5.6 KB → 5.3 KB → 5.3 KB (about the same, about the same) | 2 → 2 → 2 (about the same, about the same) |
| RendererSteadyState_Unchanged | 850 ns | 617 ns | 609 ns | ~1.4× faster | ~1.4× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| RendererSteadyState_CounterUpdate | 1.43 µs | 1.28 µs | 1.25 µs | ~1.1× faster | ~1.1× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| RendererUnicodeChartGlyphs | 38.3 µs | 27.2 µs | 25.3 µs | 1.4× faster | ~1.5× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |

</details>

<details><summary>ntpdf/native/internal/rasterx: 2 benchmarks</summary>

test binary 5.1 MB → 5.3 MB → 6.1 MB (1.1× larger, 1.2× larger) · gzipped 2.9 MB → 1.4 MB → 1.5 MB (2.1× smaller, 1.9× smaller) · peak RSS 107 MB → 342 MB → 423 MB (3.2× more, 4.0× more) · elapsed 3.20 s → 2.60 s → 2.39 s (1.2× faster, 1.3× faster)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-fe75c930 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-fe75c930 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| ScannerSmallPath/band | 11.4 µs | 11.5 µs | 10.2 µs | ~about the same | ~1.1× faster | 493 B → 456 B → 456 B (1.1× less, 1.1× less) | 0 → 0 → 0 (same, same) |
| ScannerSmallPath/full-canvas | 6.30 ms | 5.17 ms | 4.74 ms | 1.2× faster | 1.3× faster | 42 KB → 42 KB → 42 KB (about the same, about the same) | 0 → 0 → 0 (same, same) |

</details>

<details><summary>TinyBubbles/tinycharts: 6 benchmarks</summary>

test binary 4.8 MB → 4.6 MB → 5.4 MB (about the same, 1.1× larger) · gzipped 2.8 MB → 1.2 MB → 1.4 MB (2.3× smaller, 2.0× smaller) · peak RSS 103 MB → 301 MB → 398 MB (2.9× more, 3.9× more) · elapsed 10.3 ms → 5.66 ms → 5.93 ms (1.8× faster, 1.7× faster)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-fe75c930 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-fe75c930 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| BrailleGridDrawLine | 820 ns | 348 ns | 303 ns | 2.4× faster | ~2.7× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| StreamlineBraille | 1.84 µs | 1.42 µs | 1.32 µs | ~1.3× faster | ~1.4× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| StreamlineArc | 328 ns | 263 ns | 263 ns | ~1.2× faster | ~1.2× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| Sparkline | 363 ns | 456 ns | 431 ns | ~1.3× slower | ~1.2× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| BarChartHorizontal | 138 ns | 204 ns | 164 ns | 1.5× slower | ~1.2× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| LogicChart | 574 ns | 541 ns | 688 ns | ~1.1× faster | ~1.2× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |

</details>

<details><summary>nt3d/cam: 6 benchmarks</summary>

test binary 6.1 MB → 7.8 MB → 8.5 MB (1.3× larger, 1.4× larger) · gzipped 3.5 MB → 2.1 MB → 2.2 MB (1.7× smaller, 1.6× smaller) · peak RSS 110 MB → 458 MB → 545 MB (4.2× more, 5.0× more) · elapsed 999 ms → 909 ms → 1.17 s (1.1× faster, 1.2× slower)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-fe75c930 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-fe75c930 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| Eval/Points_10 | 246 ns | 289 ns | 287 ns | ~1.2× slower | ~1.2× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| Eval/Points_100 | 311 ns | 276 ns | 302 ns | ~1.1× faster | ~about the same | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| Eval/Points_1000 | 261 ns | 282 ns | 311 ns | ~1.1× slower | ~1.2× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| NewPath/Points_10 | 16.5 µs | 16.5 µs | 17.7 µs | ~about the same | ~1.1× slower | 22 KB → 21 KB → 21 KB (about the same, about the same) | 24 → 26 → 26 (1.1× more, 1.1× more) |
| NewPath/Points_100 | 178 µs | 160 µs | 171 µs | 1.1× faster | about the same | 195 KB → 188 KB → 188 KB (about the same, about the same) | 24 → 26 → 26 (1.1× more, 1.1× more) |
| NewPath/Points_1000 | 1.75 ms | 1.62 ms | 1.94 ms | 1.1× faster | ~1.1× slower | 1.9 MB → 1.9 MB → 1.9 MB (about the same, about the same) | 24 → 26 → 26 (1.1× more, 1.1× more) |

</details>

<details><summary>ntlayout: 4 benchmarks</summary>

test binary 7.5 MB → 11 MB → 11 MB (1.5× larger, 1.5× larger) · gzipped 4.3 MB → 2.7 MB → 2.9 MB (1.6× smaller, 1.5× smaller) · peak RSS 118 MB → 528 MB → 696 MB (4.5× more, 5.9× more) · elapsed 86.3 s → 81.1 s → 94.7 s (1.1× faster, 1.1× slower)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-fe75c930 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-fe75c930 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| Dashboard200Full | 2.24 ms | 2.31 ms | 2.42 ms | ~about the same | 1.1× slower | 3.9 MB → 4.3 MB → 4.3 MB (1.1× more, 1.1× more) | 8,780 → 9,707 → 9,707 (1.1× more, 1.1× more) |
| Dashboard200Resize | 767 µs | 808 µs | 808 µs | 1.1× slower | 1.1× slower | 1.4 MB → 1.6 MB → 1.6 MB (1.1× more, 1.1× more) | 3,222 → 3,867 → 3,867 (1.2× more, 1.2× more) |
| Dashboard200IncrementalLeaf | 226 µs | 234 µs | 239 µs | about the same | 1.1× slower | 434 KB → 463 KB → 463 KB (1.1× more, 1.1× more) | 947 → 1,004 → 1,004 (1.1× more, 1.1× more) |
| LargeMixedTree10k | 167 ms | 160 ms | 185 ms | ~about the same | 1.1× slower | 353 MB → 363 MB → 363 MB (about the same, about the same) | 413,246 → 695,873 → 695,873 (1.7× more, 1.7× more) |

</details>

<details><summary>ntactor: 2 benchmarks</summary>

test binary 7.5 MB → 11 MB → 12 MB (1.5× larger, 1.6× larger) · gzipped 4.2 MB → 2.9 MB → 3.1 MB (1.4× smaller, 1.4× smaller) · peak RSS 117 MB → 463 MB → 647 MB (3.9× more, 5.5× more) · elapsed 183 ms → 168 ms → 200 ms (1.1× faster, 1.1× slower)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-fe75c930 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-fe75c930 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| WorldTick | 334 ns | 340 ns | 318 ns | ~about the same | ~about the same | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| FlockGridIndex | 350 µs | 331 µs | 392 µs | 1.1× faster | 1.1× slower | 1.7 KB → 2.1 KB → 2.1 KB (1.3× more, 1.3× more) | 21 → 21 → 21 (about the same, about the same) |

</details>

<details><summary>ntpicture/animation: 5 benchmarks</summary>

test binary 7.6 MB → 6.4 MB → 7.1 MB (1.2× smaller, 1.1× smaller) · gzipped 4.3 MB → 1.7 MB → 1.9 MB (2.6× smaller, 2.3× smaller) · peak RSS 128 MB → 457 MB → 542 MB (3.6× more, 4.2× more) · elapsed 10.2 s → 12.4 s → 12.6 s (1.2× slower, 1.2× slower)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-fe75c930 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-fe75c930 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| ReadOnlyPageDraw/Concrete | 291 µs | 292 µs | 303 µs | ~about the same | ~about the same | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| ReadOnlyPageDraw/ReadOnly | 16.1 ms | 20.9 ms | 20.5 ms | 1.3× slower | 1.3× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| CompositePage/Advance | 1.17 ms | 1.02 ms | 1.02 ms | ~1.1× faster | ~1.1× faster | 14 MB → 14 MB → 14 MB (about the same, about the same) | 10 → 12 → 12 (1.2× more, 1.2× more) |
| CompositePage/Relayout | 1.75 ms | 1.53 ms | 1.53 ms | 1.1× faster | 1.1× faster | 27 MB → 27 MB → 27 MB (about the same, about the same) | 11 → 11 → 11 (about the same, about the same) |
| CompositeImmutableRelayout | 845 µs | 931 µs | 943 µs | 1.1× slower | 1.1× slower | 13 MB → 13 MB → 13 MB (about the same, about the same) | 9 → 9 → 9 (about the same, about the same) |

</details>

<details><summary>Run details</summary>

- 20261210T180325Z · Linux x86_64 · CPU AMD EPYC 9V45 96-Core Processor · target native
- commit `afc1cac084a2b4cdd99fd419dccb30f46bd02fbe`

| Toolchain | Version | Executable | GOMAXPROCS |
|---|---|---|---|
| Go 1.27.5 | go version go1.27.5 linux/amd64 | /opt/hostedtoolcache/go/1.27.5/x64/bin/go | 1 |
| TinyGo 0.45.0 | tinygo version 0.45.0 linux/amd64 (using go version go1.27.5 and LLVM version 22.1.4) | /opt/tinygo-release/bin/tinygo | — |
| TinyGo 0.46.0-dev-fe75c930 | tinygo version 0.46.0-dev-fe75c930 linux/amd64 (using go version go1.27.5 and LLVM version 22.1.4) | /opt/tinygo-dev/bin/tinygo | — |

```
Go 1.27.5 · mods/TinyBubbles: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.EVsq0Fi8mf/bench.test -tags=noasm && /tmp/tmp.EVsq0Fi8mf/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/TinyBubbles/tinycharts: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.EVsq0Fi8mf/bench.test -tags=noasm && /tmp/tmp.EVsq0Fi8mf/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/ntpdf/native/internal/rasterx: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.EVsq0Fi8mf/bench.test -tags=noasm && /tmp/tmp.EVsq0Fi8mf/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/nt3d/aabbtree: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.EVsq0Fi8mf/bench.test -tags=noasm && /tmp/tmp.EVsq0Fi8mf/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/nt3d/cam: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.EVsq0Fi8mf/bench.test -tags=noasm && /tmp/tmp.EVsq0Fi8mf/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/ntlayout: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.EVsq0Fi8mf/bench.test -tags=noasm && /tmp/tmp.EVsq0Fi8mf/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/ntpicture/animation: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.EVsq0Fi8mf/bench.test -tags=noasm && /tmp/tmp.EVsq0Fi8mf/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/ntactor: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.EVsq0Fi8mf/bench.test -tags=noasm && /tmp/tmp.EVsq0Fi8mf/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
TinyGo 0.45.0 · mods/TinyBubbles: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.EVsq0Fi8mf/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.EVsq0Fi8mf/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/TinyBubbles/tinycharts: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.EVsq0Fi8mf/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.EVsq0Fi8mf/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/ntpdf/native/internal/rasterx: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.EVsq0Fi8mf/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.EVsq0Fi8mf/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/nt3d/aabbtree: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.EVsq0Fi8mf/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.EVsq0Fi8mf/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/nt3d/cam: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.EVsq0Fi8mf/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.EVsq0Fi8mf/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/ntlayout: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.EVsq0Fi8mf/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.EVsq0Fi8mf/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/ntpicture/animation: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.EVsq0Fi8mf/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.EVsq0Fi8mf/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/ntactor: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.EVsq0Fi8mf/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.EVsq0Fi8mf/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-fe75c930 · mods/TinyBubbles: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.EVsq0Fi8mf/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.EVsq0Fi8mf/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-fe75c930 · mods/TinyBubbles/tinycharts: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.EVsq0Fi8mf/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.EVsq0Fi8mf/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-fe75c930 · mods/ntpdf/native/internal/rasterx: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.EVsq0Fi8mf/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.EVsq0Fi8mf/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-fe75c930 · mods/nt3d/aabbtree: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.EVsq0Fi8mf/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.EVsq0Fi8mf/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-fe75c930 · mods/nt3d/cam: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.EVsq0Fi8mf/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.EVsq0Fi8mf/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-fe75c930 · mods/ntlayout: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.EVsq0Fi8mf/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.EVsq0Fi8mf/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-fe75c930 · mods/ntpicture/animation: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.EVsq0Fi8mf/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.EVsq0Fi8mf/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-fe75c930 · mods/ntactor: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.EVsq0Fi8mf/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.EVsq0Fi8mf/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
```

</details>
