# Corpus benchmarks

20261221T175844Z · Go 1.27.5 vs TinyGo 0.45.0 vs TinyGo 0.46.0-dev-2e6dd952 · Linux x86_64

**Settings** (flags shared by every package):

- Go 1.27.5: build `-tags=noasm` · run `-test.benchtime=100x -test.count=5 -test.cpu=1`
- TinyGo 0.45.0: build `-tags=noasm -gc=boehm -opt=2` · run `-test.benchtime=100x -test.count=5`
- TinyGo 0.46.0-dev-2e6dd952: build `-tags=noasm -gc=boehm -opt=2` · run `-test.benchtime=100x -test.count=5`

TinyGo is built with the -opt level shown above for speed; TinyGo's default is -opt=z, which optimizes for size, so these test binaries are larger and usually faster than a default build. Per-package flags such as -stack-size come from corpus.yaml; the full commands are under Run details.

| | Speed | Test binary | Peak memory |
|---|---|---|---|
| TinyGo 0.45.0 vs Go 1.27.5 | 1.9× faster (19 faster · 9 slower · 8 about the same) | 1.1× larger (2.1× smaller gzipped) | 3.3× more |
| TinyGo 0.46.0-dev-2e6dd952 vs Go 1.27.5 | 1.9× faster (18 faster · 11 slower · 7 about the same) | 1.2× larger (1.8× smaller gzipped) | 4.3× more |

## Packages

Largest speed difference first; median values per operation.

- **nt3d/aabbtree**
  - TinyGo 0.45.0: 46× faster · binary 1.4× smaller · peak memory 2.9× more · best LinearRayCast 59000× faster
  - TinyGo 0.46.0-dev-2e6dd952: 48× faster · binary 1.2× smaller · peak memory 3.3× more · best LinearRayCast 64000× faster
- **ntactor**
  - TinyGo 0.45.0: 1.3× slower · binary 1.5× larger · peak memory 3.0× more · worst WorldTick ~1.4× slower
  - TinyGo 0.46.0-dev-2e6dd952: 1.7× slower · binary 1.6× larger · peak memory 4.8× more · worst WorldTick ~2.0× slower
- **TinyBubbles**
  - TinyGo 0.45.0: 1.1× faster · binary about the same · peak memory 3.3× more · best RendererUnicodeChartGlyphs 1.3× faster
  - TinyGo 0.46.0-dev-2e6dd952: ~1.2× faster · binary 1.1× larger · peak memory 3.8× more · worst RendererSteadyState_Unchanged ~1.1× slower · best RendererFirstFrame_FeatherTFT_FillRect 1.5× faster
- **ntlayout**
  - TinyGo 0.45.0: about the same · binary 1.5× larger · peak memory 4.1× more · worst Dashboard200IncrementalLeaf 1.1× slower · best LargeMixedTree10k 1.1× faster
  - TinyGo 0.46.0-dev-2e6dd952: 1.2× slower · binary 1.5× larger · peak memory 5.6× more · worst Dashboard200IncrementalLeaf 1.3× slower
- **TinyBubbles/tinycharts**
  - TinyGo 0.45.0: ~about the same · binary about the same · peak memory 2.9× more · worst BarChartHorizontal ~1.7× slower · best StreamlineArc ~1.5× faster
  - TinyGo 0.46.0-dev-2e6dd952: ~1.2× faster · binary 1.1× larger · peak memory 3.9× more · worst BarChartHorizontal ~1.3× slower · best StreamlineArc 1.9× faster
- **nt3d/cam**
  - TinyGo 0.45.0: ~1.1× faster · binary 1.3× larger · peak memory 4.2× more · best NewPath/Points_1000 1.3× faster
  - TinyGo 0.46.0-dev-2e6dd952: ~1.1× faster · binary 1.4× larger · peak memory 5.5× more · best NewPath/Points_100 1.3× faster
- **ntpicture/animation**
  - TinyGo 0.45.0: about the same · binary 1.2× smaller · peak memory 3.4× more · worst ReadOnlyPageDraw/Concrete 1.4× slower · best CompositePage/Relayout ~1.3× faster
  - TinyGo 0.46.0-dev-2e6dd952: 1.1× slower · binary 1.1× smaller · peak memory 3.8× more · worst ReadOnlyPageDraw/ReadOnly 1.4× slower · best CompositePage/Relayout ~1.2× faster
- **ntpdf/native/internal/rasterx**
  - TinyGo 0.45.0: about the same · binary 1.1× larger · peak memory 3.1× more · worst ScannerSmallPath/band 1.1× slower
  - TinyGo 0.46.0-dev-2e6dd952: about the same · binary 1.2× larger · peak memory 4.4× more

<details><summary>nt3d/aabbtree: 6 benchmarks</summary>

test binary 6.9 MB → 4.8 MB → 5.7 MB (1.4× smaller, 1.2× smaller) · gzipped 3.9 MB → 1.3 MB → 1.5 MB (3.1× smaller, 2.7× smaller) · peak RSS 113 MB → 324 MB → 368 MB (2.9× more, 3.3× more) · elapsed 705 ms → 479 ms → 480 ms (1.5× faster, 1.5× faster)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-2e6dd952 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-2e6dd952 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| Insert | 701 ns | 352 ns | 357 ns | ~2.0× faster | ~2.0× faster | 255 B → 253 B → 253 B (about the same, about the same) | 0 → 0 → 0 (same, same) |
| Update | 1.62 µs | 1.03 µs | 1.01 µs | 1.6× faster | 1.6× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| QueryOverlap | 2.65 µs | 1.52 µs | 1.52 µs | 1.8× faster | 1.7× faster | 0 B → 272 B → 0 B (up from 0, same) | 0 → 1 → 0 (up from 0, same) |
| LinearOverlap | 82.2 µs | 4.71 ns | 4.41 ns | 17000× faster | 19000× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| RayCast | 12.1 µs | 6.77 µs | 6.70 µs | 1.8× faster | 1.8× faster | 0 B → 672 B → 0 B (up from 0, same) | 0 → 1 → 0 (up from 0, same) |
| LinearRayCast | 300 µs | 5.10 ns | 4.71 ns | 59000× faster | 64000× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |

</details>

<details><summary>ntactor: 2 benchmarks</summary>

test binary 7.5 MB → 11 MB → 12 MB (1.5× larger, 1.6× larger) · gzipped 4.2 MB → 2.9 MB → 3.1 MB (1.4× smaller, 1.4× smaller) · peak RSS 154 MB → 463 MB → 733 MB (3.0× more, 4.8× more) · elapsed 251 ms → 300 ms → 346 ms (1.2× slower, 1.4× slower)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-2e6dd952 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-2e6dd952 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| WorldTick | 499 ns | 696 ns | 980 ns | ~1.4× slower | ~2.0× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| FlockGridIndex | 476 µs | 586 µs | 679 µs | 1.2× slower | 1.4× slower | 1.7 KB → 2.1 KB → 2.1 KB (1.3× more, 1.3× more) | 21 → 21 → 21 (about the same, about the same) |

</details>

<details><summary>TinyBubbles: 5 benchmarks</summary>

test binary 4.9 MB → 4.7 MB → 5.6 MB (about the same, 1.1× larger) · gzipped 2.8 MB → 1.2 MB → 1.4 MB (2.3× smaller, 1.9× smaller) · peak RSS 130 MB → 433 MB → 497 MB (3.3× more, 3.8× more) · elapsed 127 ms → 97.1 ms → 89.6 ms (1.3× faster, 1.4× faster)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-2e6dd952 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-2e6dd952 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| RendererFirstFrame_OLED_PixelFallback | 53.0 µs | 45.7 µs | 40.3 µs | 1.2× faster | ~1.3× faster | 1.6 KB → 2.2 KB → 2.2 KB (1.4× more, 1.4× more) | 2 → 2 → 2 (about the same, about the same) |
| RendererFirstFrame_FeatherTFT_FillRect | 92.6 µs | 77.6 µs | 63.5 µs | 1.2× faster | 1.5× faster | 5.6 KB → 5.3 KB → 5.3 KB (about the same, about the same) | 2 → 2 → 2 (about the same, about the same) |
| RendererSteadyState_Unchanged | 1.31 µs | 1.36 µs | 1.41 µs | ~about the same | ~1.1× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| RendererSteadyState_CounterUpdate | 2.66 µs | 2.62 µs | 2.62 µs | ~about the same | ~about the same | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| RendererUnicodeChartGlyphs | 67.9 µs | 50.6 µs | 49.8 µs | 1.3× faster | 1.4× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |

</details>

<details><summary>ntlayout: 4 benchmarks</summary>

test binary 7.5 MB → 11 MB → 11 MB (1.5× larger, 1.5× larger) · gzipped 4.3 MB → 2.7 MB → 2.9 MB (1.6× smaller, 1.5× smaller) · peak RSS 130 MB → 527 MB → 723 MB (4.1× more, 5.6× more) · elapsed 147 s → 135 s → 147 s (1.1× faster, about the same)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-2e6dd952 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-2e6dd952 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| Dashboard200Full | 4.07 ms | 4.26 ms | 5.01 ms | ~about the same | 1.2× slower | 3.9 MB → 4.3 MB → 4.3 MB (1.1× more, 1.1× more) | 8,780 → 9,707 → 9,707 (1.1× more, 1.1× more) |
| Dashboard200Resize | 1.41 ms | 1.48 ms | 1.72 ms | 1.1× slower | 1.2× slower | 1.4 MB → 1.6 MB → 1.6 MB (1.1× more, 1.1× more) | 3,222 → 3,867 → 3,867 (1.2× more, 1.2× more) |
| Dashboard200IncrementalLeaf | 412 µs | 463 µs | 524 µs | 1.1× slower | 1.3× slower | 434 KB → 463 KB → 463 KB (1.1× more, 1.1× more) | 947 → 1,004 → 1,004 (1.1× more, 1.1× more) |
| LargeMixedTree10k | 285 ms | 258 ms | 285 ms | 1.1× faster | ~about the same | 353 MB → 363 MB → 363 MB (about the same, about the same) | 413,246 → 695,873 → 695,873 (1.7× more, 1.7× more) |

</details>

<details><summary>TinyBubbles/tinycharts: 6 benchmarks</summary>

test binary 4.8 MB → 4.6 MB → 5.5 MB (about the same, 1.1× larger) · gzipped 2.8 MB → 1.2 MB → 1.4 MB (2.3× smaller, 2.0× smaller) · peak RSS 103 MB → 298 MB → 403 MB (2.9× more, 3.9× more) · elapsed 17.9 ms → 10.1 ms → 10.5 ms (1.8× faster, 1.7× faster)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-2e6dd952 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-2e6dd952 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| BrailleGridDrawLine | 1.05 µs | 978 ns | 612 ns | ~1.1× faster | ~1.7× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| StreamlineBraille | 2.85 µs | 2.17 µs | 3.14 µs | ~1.3× faster | ~1.1× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| StreamlineArc | 828 ns | 544 ns | 445 ns | ~1.5× faster | 1.9× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| Sparkline | 605 ns | 910 ns | 652 ns | ~1.5× slower | ~1.1× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| BarChartHorizontal | 253 ns | 427 ns | 320 ns | ~1.7× slower | ~1.3× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| LogicChart | 1.13 µs | 993 ns | 957 ns | ~1.1× faster | ~1.2× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |

</details>

<details><summary>nt3d/cam: 6 benchmarks</summary>

test binary 6.1 MB → 7.8 MB → 8.6 MB (1.3× larger, 1.4× larger) · gzipped 3.5 MB → 2.1 MB → 2.2 MB (1.7× smaller, 1.5× smaller) · peak RSS 109 MB → 454 MB → 602 MB (4.2× more, 5.5× more) · elapsed 1.83 s → 1.41 s → 1.40 s (1.3× faster, 1.3× faster)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-2e6dd952 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-2e6dd952 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| Eval/Points_10 | 449 ns | 459 ns | 453 ns | ~about the same | ~about the same | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| Eval/Points_100 | 430 ns | 421 ns | 404 ns | ~about the same | ~1.1× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| Eval/Points_1000 | 447 ns | 431 ns | 441 ns | ~about the same | ~about the same | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| NewPath/Points_10 | 29.7 µs | 25.7 µs | 25.5 µs | ~1.2× faster | ~1.2× faster | 22 KB → 21 KB → 21 KB (about the same, about the same) | 24 → 26 → 26 (1.1× more, 1.1× more) |
| NewPath/Points_100 | 318 µs | 249 µs | 239 µs | 1.3× faster | 1.3× faster | 195 KB → 188 KB → 188 KB (about the same, about the same) | 24 → 26 → 26 (1.1× more, 1.1× more) |
| NewPath/Points_1000 | 3.23 ms | 2.52 ms | 2.51 ms | 1.3× faster | 1.3× faster | 1.9 MB → 1.9 MB → 1.9 MB (about the same, about the same) | 24 → 26 → 26 (1.1× more, 1.1× more) |

</details>

<details><summary>ntpicture/animation: 5 benchmarks</summary>

test binary 7.6 MB → 6.4 MB → 7.2 MB (1.2× smaller, 1.1× smaller) · gzipped 4.3 MB → 1.7 MB → 1.9 MB (2.6× smaller, 2.3× smaller) · peak RSS 129 MB → 433 MB → 494 MB (3.4× more, 3.8× more) · elapsed 18.9 s → 24.1 s → 23.6 s (1.3× slower, 1.2× slower)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-2e6dd952 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-2e6dd952 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| ReadOnlyPageDraw/Concrete | 519 µs | 711 µs | 681 µs | 1.4× slower | 1.3× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| ReadOnlyPageDraw/ReadOnly | 28.7 ms | 38.8 ms | 38.9 ms | 1.4× slower | 1.4× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| CompositePage/Advance | 2.37 ms | 1.94 ms | 2.12 ms | 1.2× faster | 1.1× faster | 14 MB → 14 MB → 14 MB (about the same, about the same) | 10 → 12 → 12 (1.2× more, 1.2× more) |
| CompositePage/Relayout | 3.96 ms | 3.17 ms | 3.30 ms | ~1.3× faster | ~1.2× faster | 27 MB → 27 MB → 27 MB (about the same, about the same) | 11 → 11 → 11 (about the same, about the same) |
| CompositeImmutableRelayout | 1.85 ms | 1.81 ms | 1.89 ms | ~about the same | ~about the same | 13 MB → 13 MB → 13 MB (about the same, about the same) | 9 → 9 → 9 (about the same, about the same) |

</details>

<details><summary>ntpdf/native/internal/rasterx: 2 benchmarks</summary>

test binary 5.1 MB → 5.3 MB → 6.2 MB (1.1× larger, 1.2× larger) · gzipped 2.9 MB → 1.4 MB → 1.6 MB (2.1× smaller, 1.9× smaller) · peak RSS 109 MB → 342 MB → 474 MB (3.1× more, 4.4× more) · elapsed 4.83 s → 4.89 s → 4.92 s (about the same, about the same)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-2e6dd952 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-2e6dd952 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| ScannerSmallPath/band | 18.4 µs | 19.5 µs | 19.1 µs | 1.1× slower | ~about the same | 493 B → 456 B → 456 B (1.1× less, 1.1× less) | 0 → 0 → 0 (same, same) |
| ScannerSmallPath/full-canvas | 9.50 ms | 9.71 ms | 9.77 ms | about the same | about the same | 42 KB → 42 KB → 42 KB (about the same, about the same) | 0 → 0 → 0 (same, same) |

</details>

<details><summary>Run details</summary>

- 20261221T175844Z · Linux x86_64 · CPU AMD EPYC 7763 64-Core Processor · target native
- commit `c98097b8c9c6a141a900bc70af95344ca5d40d26`

| Toolchain | Version | Executable | GOMAXPROCS |
|---|---|---|---|
| Go 1.27.5 | go version go1.27.5 linux/amd64 | /opt/hostedtoolcache/go/1.27.5/x64/bin/go | 1 |
| TinyGo 0.45.0 | tinygo version 0.45.0 linux/amd64 (using go version go1.27.5 and LLVM version 22.1.4) | /opt/tinygo-release/bin/tinygo | — |
| TinyGo 0.46.0-dev-2e6dd952 | tinygo version 0.46.0-dev-2e6dd952 linux/amd64 (using go version go1.27.5 and LLVM version 22.1.4) | /opt/tinygo-dev/bin/tinygo | — |

```
Go 1.27.5 · mods/TinyBubbles: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.bkDWY9YubC/bench.test -tags=noasm && /tmp/tmp.bkDWY9YubC/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/TinyBubbles/tinycharts: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.bkDWY9YubC/bench.test -tags=noasm && /tmp/tmp.bkDWY9YubC/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/ntpdf/native/internal/rasterx: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.bkDWY9YubC/bench.test -tags=noasm && /tmp/tmp.bkDWY9YubC/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/nt3d/aabbtree: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.bkDWY9YubC/bench.test -tags=noasm && /tmp/tmp.bkDWY9YubC/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/nt3d/cam: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.bkDWY9YubC/bench.test -tags=noasm && /tmp/tmp.bkDWY9YubC/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/ntlayout: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.bkDWY9YubC/bench.test -tags=noasm && /tmp/tmp.bkDWY9YubC/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/ntpicture/animation: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.bkDWY9YubC/bench.test -tags=noasm && /tmp/tmp.bkDWY9YubC/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/ntactor: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.bkDWY9YubC/bench.test -tags=noasm && /tmp/tmp.bkDWY9YubC/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
TinyGo 0.45.0 · mods/TinyBubbles: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.bkDWY9YubC/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.bkDWY9YubC/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/TinyBubbles/tinycharts: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.bkDWY9YubC/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.bkDWY9YubC/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/ntpdf/native/internal/rasterx: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.bkDWY9YubC/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.bkDWY9YubC/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/nt3d/aabbtree: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.bkDWY9YubC/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.bkDWY9YubC/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/nt3d/cam: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.bkDWY9YubC/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.bkDWY9YubC/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/ntlayout: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.bkDWY9YubC/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.bkDWY9YubC/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/ntpicture/animation: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.bkDWY9YubC/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.bkDWY9YubC/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/ntactor: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.bkDWY9YubC/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.bkDWY9YubC/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-2e6dd952 · mods/TinyBubbles: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.bkDWY9YubC/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.bkDWY9YubC/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-2e6dd952 · mods/TinyBubbles/tinycharts: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.bkDWY9YubC/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.bkDWY9YubC/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-2e6dd952 · mods/ntpdf/native/internal/rasterx: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.bkDWY9YubC/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.bkDWY9YubC/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-2e6dd952 · mods/nt3d/aabbtree: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.bkDWY9YubC/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.bkDWY9YubC/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-2e6dd952 · mods/nt3d/cam: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.bkDWY9YubC/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.bkDWY9YubC/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-2e6dd952 · mods/ntlayout: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.bkDWY9YubC/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.bkDWY9YubC/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-2e6dd952 · mods/ntpicture/animation: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.bkDWY9YubC/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.bkDWY9YubC/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-2e6dd952 · mods/ntactor: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.bkDWY9YubC/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.bkDWY9YubC/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
```

</details>
