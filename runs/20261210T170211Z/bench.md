# Corpus benchmarks

20261210T170211Z · Go 1.27.5 vs TinyGo 0.45.0 vs TinyGo 0.46.0-dev-fe75c930 · Linux x86_64

| | Speed | Test binary | Peak memory |
|---|---|---|---|
| TinyGo 0.45.0 vs Go 1.27.5 | about the same (7 faster · 23 slower · 6 about the same) | 1.3× smaller (2.7× smaller gzipped) | 3.5× more |
| TinyGo 0.46.0-dev-fe75c930 vs Go 1.27.5 | 1.2× faster (11 faster · 20 slower · 5 about the same) | 1.1× smaller (2.3× smaller gzipped) | 4.3× more |

## Packages

Largest speed difference first; median values per operation.

- **nt3d/aabbtree**
  - TinyGo 0.45.0: 6.1× faster · binary 1.9× smaller · peak memory 2.8× more · worst LinearRayCast 1.3× slower · best LinearOverlap 21000× faster
  - TinyGo 0.46.0-dev-fe75c930: 5.9× faster · binary 1.6× smaller · peak memory 3.3× more · worst LinearRayCast 1.3× slower · best LinearOverlap 18000× faster
- **ntlayout**
  - TinyGo 0.45.0: 1.8× slower · binary about the same · peak memory 3.8× more · worst Dashboard200Full 1.9× slower
  - TinyGo 0.46.0-dev-fe75c930: 1.9× slower · binary 1.2× larger · peak memory 5.9× more · worst Dashboard200Full 2.0× slower
- **nt3d/cam**
  - TinyGo 0.45.0: 1.9× slower · binary 1.1× smaller · peak memory 4.3× more · worst Eval/Points_1000 2.3× slower
  - TinyGo 0.46.0-dev-fe75c930: ~about the same · binary 1.1× larger · peak memory 5.3× more · worst Eval/Points_100 ~1.2× slower · best Eval/Points_10 ~1.2× faster
- **ntactor**
  - TinyGo 0.45.0: 1.5× slower · binary 1.1× larger · peak memory 3.9× more · worst FlockGridIndex 1.6× slower
  - TinyGo 0.46.0-dev-fe75c930: 1.3× slower · binary 1.2× larger · peak memory 5.3× more · worst FlockGridIndex 1.5× slower
- **ntpdf/native/internal/rasterx**
  - TinyGo 0.45.0: 1.2× slower · binary 1.2× smaller · peak memory 3.1× more · worst ScannerSmallPath/full-canvas 1.2× slower
  - TinyGo 0.46.0-dev-fe75c930: 1.1× slower · binary about the same · peak memory 3.5× more · worst ScannerSmallPath/band 1.1× slower
- **TinyBubbles/tinycharts**
  - TinyGo 0.45.0: ~1.2× slower · binary 1.4× smaller · peak memory 2.9× more · worst BarChartHorizontal ~1.8× slower · best BrailleGridDrawLine ~1.1× faster
  - TinyGo 0.46.0-dev-fe75c930: ~1.2× slower · binary 1.1× smaller · peak memory 3.7× more · worst BarChartHorizontal ~1.5× slower · best StreamlineArc ~1.1× faster
- **TinyBubbles**
  - TinyGo 0.45.0: ~1.1× slower · binary 1.4× smaller · peak memory 4.2× more · worst RendererSteadyState_Unchanged ~1.5× slower · best RendererUnicodeChartGlyphs 1.1× faster
  - TinyGo 0.46.0-dev-fe75c930: about the same · binary 1.1× smaller · peak memory 4.8× more · worst RendererSteadyState_CounterUpdate 1.4× slower · best RendererFirstFrame_FeatherTFT_FillRect 1.3× faster
- **ntpicture/animation**
  - TinyGo 0.45.0: 1.1× slower · binary 1.6× smaller · peak memory 3.5× more · worst ReadOnlyPageDraw/ReadOnly 1.5× slower · best CompositePage/Relayout 1.1× faster
  - TinyGo 0.46.0-dev-fe75c930: ~1.1× slower · binary 1.4× smaller · peak memory 3.7× more · worst ReadOnlyPageDraw/ReadOnly 1.5× slower · best CompositePage/Relayout 1.2× faster

<details><summary>nt3d/aabbtree: 6 benchmarks</summary>

test binary 6.9 MB → 3.6 MB → 4.4 MB (1.9× smaller, 1.6× smaller) · gzipped 3.9 MB → 974 KB → 1.2 MB (4.0× smaller, 3.3× smaller) · peak RSS 114 MB → 319 MB → 373 MB (2.8× more, 3.3× more) · elapsed 578 ms → 630 ms → 627 ms (1.1× slower, 1.1× slower)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-fe75c930 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-fe75c930 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| Insert | 547 ns | 298 ns | 307 ns | ~1.8× faster | ~1.8× faster | 255 B → 253 B → 253 B (about the same, about the same) | 0 → 0 → 0 (same, same) |
| Update | 1.33 µs | 1.08 µs | 1.09 µs | 1.2× faster | 1.2× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| QueryOverlap | 2.52 µs | 1.83 µs | 1.90 µs | 1.4× faster | 1.3× faster | 0 B → 272 B → 272 B (up from 0, up from 0) | 0 → 1 → 1 (up from 0, up from 0) |
| LinearOverlap | 70.8 µs | 3.31 ns | 4.01 ns | 21000× faster | 18000× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| RayCast | 11.1 µs | 11.0 µs | 10.7 µs | ~about the same | ~about the same | 0 B → 672 B → 672 B (up from 0, up from 0) | 0 → 1 → 1 (up from 0, up from 0) |
| LinearRayCast | 249 µs | 319 µs | 322 µs | 1.3× slower | 1.3× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |

</details>

<details><summary>ntlayout: 4 benchmarks</summary>

test binary 7.5 MB → 7.7 MB → 9.0 MB (about the same, 1.2× larger) · gzipped 4.3 MB → 2.0 MB → 2.3 MB (2.1× smaller, 1.8× smaller) · peak RSS 119 MB → 456 MB → 698 MB (3.8× more, 5.9× more) · elapsed 125 s → 206 s → 227 s (1.6× slower, 1.8× slower)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-fe75c930 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-fe75c930 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| Dashboard200Full | 3.01 ms | 5.76 ms | 6.06 ms | 1.9× slower | 2.0× slower | 3.9 MB → 4.3 MB → 4.3 MB (1.1× more, 1.1× more) | 8,780 → 11,915 → 11,915 (1.4× more, 1.4× more) |
| Dashboard200Resize | 1.03 ms | 1.91 ms | 2.02 ms | 1.9× slower | 2.0× slower | 1.4 MB → 1.6 MB → 1.6 MB (1.1× more, 1.1× more) | 3,222 → 4,616 → 4,616 (1.4× more, 1.4× more) |
| Dashboard200IncrementalLeaf | 310 µs | 555 µs | 593 µs | 1.8× slower | 1.9× slower | 434 KB → 467 KB → 467 KB (1.1× more, 1.1× more) | 947 → 1,188 → 1,188 (1.3× more, 1.3× more) |
| LargeMixedTree10k | 240 ms | 405 ms | 444 ms | 1.7× slower | 1.9× slower | 353 MB → 363 MB → 363 MB (about the same, about the same) | 413,246 → 719,679 → 719,679 (1.7× more, 1.7× more) |

</details>

<details><summary>nt3d/cam: 6 benchmarks</summary>

test binary 6.1 MB → 5.7 MB → 6.7 MB (1.1× smaller, 1.1× larger) · gzipped 3.5 MB → 1.6 MB → 1.8 MB (2.2× smaller, 1.9× smaller) · peak RSS 111 MB → 472 MB → 592 MB (4.3× more, 5.3× more) · elapsed 1.38 s → 2.35 s → 1.47 s (1.7× slower, 1.1× slower)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-fe75c930 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-fe75c930 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| Eval/Points_10 | 392 ns | 761 ns | 337 ns | 1.9× slower | ~1.2× faster | 0 B → 478 B → 0 B (up from 0, same) | 0 → 19 → 0 (up from 0, same) |
| Eval/Points_100 | 343 ns | 740 ns | 398 ns | 2.2× slower | ~1.2× slower | 0 B → 478 B → 0 B (up from 0, same) | 0 → 19 → 0 (up from 0, same) |
| Eval/Points_1000 | 368 ns | 859 ns | 388 ns | 2.3× slower | ~1.1× slower | 0 B → 478 B → 0 B (up from 0, same) | 0 → 19 → 0 (up from 0, same) |
| NewPath/Points_10 | 23.6 µs | 37.7 µs | 24.5 µs | 1.6× slower | ~about the same | 22 KB → 21 KB → 21 KB (about the same, about the same) | 24 → 26 → 26 (1.1× more, 1.1× more) |
| NewPath/Points_100 | 240 µs | 399 µs | 247 µs | 1.7× slower | ~about the same | 195 KB → 188 KB → 188 KB (about the same, about the same) | 24 → 26 → 26 (1.1× more, 1.1× more) |
| NewPath/Points_1000 | 2.42 ms | 4.09 ms | 2.64 ms | 1.7× slower | 1.1× slower | 1.9 MB → 1.9 MB → 1.9 MB (about the same, about the same) | 24 → 26 → 26 (1.1× more, 1.1× more) |

</details>

<details><summary>ntactor: 2 benchmarks</summary>

test binary 7.5 MB → 7.9 MB → 9.3 MB (1.1× larger, 1.2× larger) · gzipped 4.2 MB → 2.1 MB → 2.4 MB (2.0× smaller, 1.7× smaller) · peak RSS 119 MB → 460 MB → 629 MB (3.9× more, 5.3× more) · elapsed 209 ms → 330 ms → 299 ms (1.6× slower, 1.4× slower)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-fe75c930 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-fe75c930 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| WorldTick | 439 ns | 563 ns | 508 ns | ~1.3× slower | ~1.2× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| FlockGridIndex | 396 µs | 648 µs | 586 µs | 1.6× slower | 1.5× slower | 1.7 KB → 2.1 KB → 2.1 KB (1.3× more, 1.3× more) | 21 → 21 → 21 (about the same, about the same) |

</details>

<details><summary>ntpdf/native/internal/rasterx: 2 benchmarks</summary>

test binary 5.1 MB → 4.1 MB → 5.0 MB (1.2× smaller, about the same) · gzipped 2.9 MB → 1.1 MB → 1.3 MB (2.7× smaller, 2.3× smaller) · peak RSS 108 MB → 338 MB → 378 MB (3.1× more, 3.5× more) · elapsed 4.19 s → 5.13 s → 4.28 s (1.2× slower, about the same)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-fe75c930 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-fe75c930 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| ScannerSmallPath/band | 15.0 µs | 18.4 µs | 16.6 µs | 1.2× slower | 1.1× slower | 493 B → 456 B → 456 B (1.1× less, 1.1× less) | 0 → 0 → 0 (same, same) |
| ScannerSmallPath/full-canvas | 8.26 ms | 10.2 ms | 8.50 ms | 1.2× slower | about the same | 42 KB → 42 KB → 42 KB (about the same, about the same) | 0 → 0 → 0 (same, same) |

</details>

<details><summary>TinyBubbles/tinycharts: 6 benchmarks</summary>

test binary 4.8 MB → 3.4 MB → 4.2 MB (1.4× smaller, 1.1× smaller) · gzipped 2.8 MB → 938 KB → 1.1 MB (2.9× smaller, 2.4× smaller) · peak RSS 103 MB → 301 MB → 379 MB (2.9× more, 3.7× more) · elapsed 14.1 ms → 7.74 ms → 8.17 ms (1.8× faster, 1.7× faster)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-fe75c930 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-fe75c930 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| BrailleGridDrawLine | 753 ns | 705 ns | 945 ns | ~1.1× faster | ~1.3× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| StreamlineBraille | 2.01 µs | 2.01 µs | 2.32 µs | ~about the same | ~1.2× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| StreamlineArc | 447 ns | 428 ns | 401 ns | ~about the same | ~1.1× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| Sparkline | 470 ns | 661 ns | 583 ns | ~1.4× slower | ~1.2× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| BarChartHorizontal | 199 ns | 360 ns | 298 ns | ~1.8× slower | ~1.5× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| LogicChart | 751 ns | 820 ns | 1.02 µs | ~1.1× slower | ~1.4× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |

</details>

<details><summary>TinyBubbles: 5 benchmarks</summary>

test binary 4.9 MB → 3.6 MB → 4.4 MB (1.4× smaller, 1.1× smaller) · gzipped 2.8 MB → 970 KB → 1.2 MB (2.9× smaller, 2.4× smaller) · peak RSS 106 MB → 441 MB → 511 MB (4.2× more, 4.8× more) · elapsed 100 ms → 89.2 ms → 78.4 ms (1.1× faster, 1.3× faster)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-fe75c930 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-fe75c930 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| RendererFirstFrame_OLED_PixelFallback | 41.7 µs | 40.4 µs | 38.0 µs | ~about the same | 1.1× faster | 1.6 KB → 2.2 KB → 2.2 KB (1.4× more, 1.4× more) | 2 → 2 → 2 (about the same, about the same) |
| RendererFirstFrame_FeatherTFT_FillRect | 73.4 µs | 72.9 µs | 54.9 µs | ~about the same | 1.3× faster | 5.6 KB → 5.3 KB → 5.3 KB (about the same, about the same) | 2 → 2 → 2 (about the same, about the same) |
| RendererSteadyState_Unchanged | 1.06 µs | 1.59 µs | 1.50 µs | ~1.5× slower | 1.4× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| RendererSteadyState_CounterUpdate | 2.15 µs | 3.16 µs | 3.04 µs | 1.5× slower | 1.4× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| RendererUnicodeChartGlyphs | 53.7 µs | 47.8 µs | 46.4 µs | 1.1× faster | 1.2× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |

</details>

<details><summary>ntpicture/animation: 5 benchmarks</summary>

test binary 7.6 MB → 4.7 MB → 5.6 MB (1.6× smaller, 1.4× smaller) · gzipped 4.3 MB → 1.3 MB → 1.5 MB (3.4× smaller, 2.9× smaller) · peak RSS 128 MB → 456 MB → 475 MB (3.5× more, 3.7× more) · elapsed 14.5 s → 20.6 s → 19.6 s (1.4× slower, 1.4× slower)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-fe75c930 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-fe75c930 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| ReadOnlyPageDraw/Concrete | 413 µs | 432 µs | 446 µs | ~about the same | ~1.1× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| ReadOnlyPageDraw/ReadOnly | 23.2 ms | 35.4 ms | 33.8 ms | 1.5× slower | 1.5× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| CompositePage/Advance | 1.51 ms | 1.62 ms | 1.42 ms | ~1.1× slower | ~1.1× faster | 14 MB → 14 MB → 14 MB (about the same, about the same) | 10 → 12 → 12 (1.2× more, 1.2× more) |
| CompositePage/Relayout | 2.42 ms | 2.11 ms | 2.06 ms | 1.1× faster | 1.2× faster | 27 MB → 27 MB → 27 MB (about the same, about the same) | 11 → 11 → 11 (about the same, about the same) |
| CompositeImmutableRelayout | 1.19 ms | 1.33 ms | 1.23 ms | 1.1× slower | ~about the same | 13 MB → 13 MB → 13 MB (about the same, about the same) | 9 → 9 → 9 (about the same, about the same) |

</details>

<details><summary>Run details</summary>

- 20261210T170211Z · Linux x86_64 · CPU AMD EPYC 9V74 80-Core Processor · target native
- commit `c04d512aa165fcb059bab0985cf43b03cbfe35c3`

| Toolchain | Version | Executable | GOMAXPROCS |
|---|---|---|---|
| Go 1.27.5 | go version go1.27.5 linux/amd64 | /opt/hostedtoolcache/go/1.27.5/x64/bin/go | 1 |
| TinyGo 0.45.0 | tinygo version 0.45.0 linux/amd64 (using go version go1.27.5 and LLVM version 22.1.4) | /opt/tinygo-release/bin/tinygo | — |
| TinyGo 0.46.0-dev-fe75c930 | tinygo version 0.46.0-dev-fe75c930 linux/amd64 (using go version go1.27.5 and LLVM version 22.1.4) | /opt/tinygo-dev/bin/tinygo | — |

```
Go 1.27.5 · mods/TinyBubbles: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.poD6melcd6/bench.test -tags=noasm && /tmp/tmp.poD6melcd6/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/TinyBubbles/tinycharts: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.poD6melcd6/bench.test -tags=noasm && /tmp/tmp.poD6melcd6/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/ntpdf/native/internal/rasterx: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.poD6melcd6/bench.test -tags=noasm && /tmp/tmp.poD6melcd6/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/nt3d/aabbtree: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.poD6melcd6/bench.test -tags=noasm && /tmp/tmp.poD6melcd6/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/nt3d/cam: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.poD6melcd6/bench.test -tags=noasm && /tmp/tmp.poD6melcd6/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/ntlayout: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.poD6melcd6/bench.test -tags=noasm && /tmp/tmp.poD6melcd6/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/ntpicture/animation: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.poD6melcd6/bench.test -tags=noasm && /tmp/tmp.poD6melcd6/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/ntactor: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.poD6melcd6/bench.test -tags=noasm && /tmp/tmp.poD6melcd6/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
TinyGo 0.45.0 · mods/TinyBubbles: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.poD6melcd6/bench.test -tags=noasm -gc=boehm && /tmp/tmp.poD6melcd6/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/TinyBubbles/tinycharts: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.poD6melcd6/bench.test -tags=noasm -gc=boehm && /tmp/tmp.poD6melcd6/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/ntpdf/native/internal/rasterx: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.poD6melcd6/bench.test -tags=noasm -gc=boehm && /tmp/tmp.poD6melcd6/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/nt3d/aabbtree: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.poD6melcd6/bench.test -tags=noasm -gc=boehm && /tmp/tmp.poD6melcd6/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/nt3d/cam: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.poD6melcd6/bench.test -tags=noasm -gc=boehm && /tmp/tmp.poD6melcd6/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/ntlayout: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.poD6melcd6/bench.test -tags=noasm -gc=boehm && /tmp/tmp.poD6melcd6/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/ntpicture/animation: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.poD6melcd6/bench.test -tags=noasm -gc=boehm && /tmp/tmp.poD6melcd6/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/ntactor: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.poD6melcd6/bench.test -tags=noasm -gc=boehm && /tmp/tmp.poD6melcd6/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-fe75c930 · mods/TinyBubbles: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.poD6melcd6/bench.test -tags=noasm -gc=boehm && /tmp/tmp.poD6melcd6/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-fe75c930 · mods/TinyBubbles/tinycharts: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.poD6melcd6/bench.test -tags=noasm -gc=boehm && /tmp/tmp.poD6melcd6/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-fe75c930 · mods/ntpdf/native/internal/rasterx: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.poD6melcd6/bench.test -tags=noasm -gc=boehm && /tmp/tmp.poD6melcd6/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-fe75c930 · mods/nt3d/aabbtree: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.poD6melcd6/bench.test -tags=noasm -gc=boehm && /tmp/tmp.poD6melcd6/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-fe75c930 · mods/nt3d/cam: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.poD6melcd6/bench.test -tags=noasm -gc=boehm && /tmp/tmp.poD6melcd6/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-fe75c930 · mods/ntlayout: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.poD6melcd6/bench.test -tags=noasm -gc=boehm && /tmp/tmp.poD6melcd6/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-fe75c930 · mods/ntpicture/animation: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.poD6melcd6/bench.test -tags=noasm -gc=boehm && /tmp/tmp.poD6melcd6/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-fe75c930 · mods/ntactor: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.poD6melcd6/bench.test -tags=noasm -gc=boehm && /tmp/tmp.poD6melcd6/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
```

</details>
