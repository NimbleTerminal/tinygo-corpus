# Corpus benchmarks

20261210T183143Z · Go 1.27.5 vs TinyGo 0.45.0 vs TinyGo 0.46.0-dev-428d1a12 · Linux x86_64

**Settings** (flags shared by every package):

- Go 1.27.5: build `-tags=noasm` · run `-test.benchtime=100x -test.count=5 -test.cpu=1`
- TinyGo 0.45.0: build `-tags=noasm -gc=boehm -opt=2` · run `-test.benchtime=100x -test.count=5`
- TinyGo 0.46.0-dev-428d1a12: build `-tags=noasm -gc=boehm -opt=2` · run `-test.benchtime=100x -test.count=5`

TinyGo is built with the -opt level shown above for speed; TinyGo's default is -opt=z, which optimizes for size, so these test binaries are larger and usually faster than a default build. Per-package flags such as -stack-size come from corpus.yaml; the full commands are under Run details.

| | Speed | Test binary | Peak memory |
|---|---|---|---|
| TinyGo 0.45.0 vs Go 1.27.5 | 2.0× faster (24 faster · 9 slower · 3 about the same) | 1.1× larger (2.1× smaller gzipped) | 3.6× more |
| TinyGo 0.46.0-dev-428d1a12 vs Go 1.27.5 | 2.0× faster (22 faster · 7 slower · 7 about the same) | 1.2× larger (1.9× smaller gzipped) | 4.5× more |

## Packages

Largest speed difference first; median values per operation.

- **nt3d/aabbtree**
  - TinyGo 0.45.0: 47× faster · binary 1.4× smaller · peak memory 2.8× more · best LinearRayCast 66000× faster
  - TinyGo 0.46.0-dev-428d1a12: 45× faster · binary 1.2× smaller · peak memory 3.9× more · best LinearRayCast 51000× faster
- **ntactor**
  - TinyGo 0.45.0: 1.4× slower · binary 1.5× larger · peak memory 4.0× more · worst WorldTick ~1.5× slower
  - TinyGo 0.46.0-dev-428d1a12: 1.3× slower · binary 1.6× larger · peak memory 5.9× more · worst FlockGridIndex 1.4× slower
- **nt3d/cam**
  - TinyGo 0.45.0: ~1.3× faster · binary 1.3× larger · peak memory 4.1× more · best Eval/Points_100 ~1.4× faster
  - TinyGo 0.46.0-dev-428d1a12: ~1.2× faster · binary 1.4× larger · peak memory 4.8× more · best Eval/Points_100 ~1.4× faster
- **TinyBubbles/tinycharts**
  - TinyGo 0.45.0: ~1.1× faster · binary about the same · peak memory 2.9× more · worst LogicChart ~1.3× slower · best StreamlineArc 1.9× faster
  - TinyGo 0.46.0-dev-428d1a12: ~1.2× faster · binary 1.1× larger · peak memory 4.3× more · worst BarChartHorizontal ~1.1× slower · best StreamlineArc 2.0× faster
- **ntlayout**
  - TinyGo 0.45.0: 1.2× faster · binary 1.5× larger · peak memory 4.4× more · best Dashboard200Full 1.2× faster
  - TinyGo 0.46.0-dev-428d1a12: ~about the same · binary 1.5× larger · peak memory 5.8× more
- **TinyBubbles**
  - TinyGo 0.45.0: 1.1× faster · binary about the same · peak memory 4.1× more · worst RendererSteadyState_CounterUpdate ~1.3× slower · best RendererUnicodeChartGlyphs 1.3× faster
  - TinyGo 0.46.0-dev-428d1a12: 1.2× faster · binary 1.1× larger · peak memory 4.9× more · worst RendererSteadyState_Unchanged ~1.1× slower · best RendererFirstFrame_OLED_PixelFallback 1.3× faster
- **ntpdf/native/internal/rasterx**
  - TinyGo 0.45.0: about the same · binary 1.1× larger · peak memory 3.2× more · worst ScannerSmallPath/band 1.1× slower
  - TinyGo 0.46.0-dev-428d1a12: about the same · binary 1.2× larger · peak memory 3.7× more · worst ScannerSmallPath/band 1.1× slower
- **ntpicture/animation**
  - TinyGo 0.45.0: about the same · binary 1.2× smaller · peak memory 3.5× more · worst ReadOnlyPageDraw/ReadOnly 1.4× slower · best CompositePage/Advance ~1.2× faster
  - TinyGo 0.46.0-dev-428d1a12: about the same · binary 1.1× smaller · peak memory 3.5× more · worst ReadOnlyPageDraw/ReadOnly 1.4× slower · best CompositePage/Relayout 1.2× faster

<details><summary>nt3d/aabbtree: 6 benchmarks</summary>

test binary 6.9 MB → 4.8 MB → 5.6 MB (1.4× smaller, 1.2× smaller) · gzipped 3.9 MB → 1.3 MB → 1.5 MB (3.1× smaller, 2.7× smaller) · peak RSS 114 MB → 317 MB → 444 MB (2.8× more, 3.9× more) · elapsed 721 ms → 483 ms → 487 ms (1.5× faster, 1.5× faster)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-428d1a12 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-428d1a12 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| Insert | 654 ns | 346 ns | 316 ns | ~1.9× faster | ~2.1× faster | 255 B → 253 B → 253 B (about the same, about the same) | 0 → 0 → 0 (same, same) |
| Update | 1.65 µs | 1.05 µs | 1.03 µs | 1.6× faster | 1.6× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| QueryOverlap | 2.65 µs | 1.55 µs | 1.56 µs | 1.7× faster | 1.7× faster | 0 B → 272 B → 272 B (up from 0, up from 0) | 0 → 1 → 1 (up from 0, up from 0) |
| LinearOverlap | 81.8 µs | 4.61 ns | 5.01 ns | 18000× faster | 16000× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| RayCast | 12.6 µs | 6.88 µs | 6.92 µs | 1.8× faster | 1.8× faster | 0 B → 672 B → 672 B (up from 0, up from 0) | 0 → 1 → 1 (up from 0, up from 0) |
| LinearRayCast | 302 µs | 4.61 ns | 5.91 ns | 66000× faster | 51000× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |

</details>

<details><summary>ntactor: 2 benchmarks</summary>

test binary 7.5 MB → 11 MB → 12 MB (1.5× larger, 1.6× larger) · gzipped 4.2 MB → 2.9 MB → 3.1 MB (1.4× smaller, 1.4× smaller) · peak RSS 116 MB → 462 MB → 682 MB (4.0× more, 5.9× more) · elapsed 254 ms → 297 ms → 342 ms (1.2× slower, 1.3× slower)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-428d1a12 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-428d1a12 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| WorldTick | 482 ns | 736 ns | 610 ns | ~1.5× slower | ~1.3× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| FlockGridIndex | 483 µs | 580 µs | 670 µs | 1.2× slower | 1.4× slower | 1.7 KB → 2.1 KB → 2.1 KB (1.3× more, 1.3× more) | 21 → 21 → 21 (about the same, about the same) |

</details>

<details><summary>nt3d/cam: 6 benchmarks</summary>

test binary 6.1 MB → 7.8 MB → 8.5 MB (1.3× larger, 1.4× larger) · gzipped 3.5 MB → 2.1 MB → 2.2 MB (1.7× smaller, 1.6× smaller) · peak RSS 110 MB → 453 MB → 525 MB (4.1× more, 4.8× more) · elapsed 1.88 s → 1.40 s → 1.53 s (1.3× faster, 1.2× faster)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-428d1a12 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-428d1a12 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| Eval/Points_10 | 525 ns | 414 ns | 415 ns | ~1.3× faster | ~1.3× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| Eval/Points_100 | 583 ns | 410 ns | 413 ns | ~1.4× faster | ~1.4× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| Eval/Points_1000 | 453 ns | 439 ns | 437 ns | ~about the same | ~about the same | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| NewPath/Points_10 | 30.4 µs | 26.1 µs | 25.6 µs | ~1.2× faster | ~1.2× faster | 22 KB → 21 KB → 21 KB (about the same, about the same) | 24 → 26 → 26 (1.1× more, 1.1× more) |
| NewPath/Points_100 | 326 µs | 243 µs | 239 µs | 1.3× faster | 1.4× faster | 195 KB → 188 KB → 188 KB (about the same, about the same) | 24 → 26 → 26 (1.1× more, 1.1× more) |
| NewPath/Points_1000 | 3.32 ms | 2.50 ms | 2.66 ms | 1.3× faster | ~1.2× faster | 1.9 MB → 1.9 MB → 1.9 MB (about the same, about the same) | 24 → 26 → 26 (1.1× more, 1.1× more) |

</details>

<details><summary>TinyBubbles/tinycharts: 6 benchmarks</summary>

test binary 4.8 MB → 4.6 MB → 5.4 MB (about the same, 1.1× larger) · gzipped 2.8 MB → 1.2 MB → 1.4 MB (2.3× smaller, 2.0× smaller) · peak RSS 105 MB → 300 MB → 448 MB (2.9× more, 4.3× more) · elapsed 18.6 ms → 10.1 ms → 9.73 ms (1.8× faster, 1.9× faster)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-428d1a12 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-428d1a12 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| BrailleGridDrawLine | 828 ns | 665 ns | 664 ns | ~1.2× faster | ~1.2× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| StreamlineBraille | 2.44 µs | 2.21 µs | 2.31 µs | ~1.1× faster | ~1.1× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| StreamlineArc | 836 ns | 433 ns | 408 ns | 1.9× faster | 2.0× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| Sparkline | 708 ns | 658 ns | 667 ns | ~1.1× faster | ~1.1× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| BarChartHorizontal | 290 ns | 320 ns | 321 ns | ~1.1× slower | ~1.1× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| LogicChart | 1.23 µs | 1.57 µs | 965 ns | ~1.3× slower | ~1.3× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |

</details>

<details><summary>ntlayout: 4 benchmarks</summary>

test binary 7.5 MB → 11 MB → 11 MB (1.5× larger, 1.5× larger) · gzipped 4.3 MB → 2.7 MB → 2.9 MB (1.6× smaller, 1.5× smaller) · peak RSS 119 MB → 526 MB → 694 MB (4.4× more, 5.8× more) · elapsed 158 s → 133 s → 157 s (1.2× faster, about the same)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-428d1a12 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-428d1a12 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| Dashboard200Full | 4.26 ms | 3.49 ms | 4.11 ms | 1.2× faster | about the same | 3.9 MB → 4.3 MB → 4.3 MB (1.1× more, 1.1× more) | 8,780 → 9,707 → 9,707 (1.1× more, 1.1× more) |
| Dashboard200Resize | 1.46 ms | 1.23 ms | 1.44 ms | 1.2× faster | ~about the same | 1.4 MB → 1.6 MB → 1.6 MB (1.1× more, 1.1× more) | 3,222 → 3,867 → 3,867 (1.2× more, 1.2× more) |
| Dashboard200IncrementalLeaf | 426 µs | 362 µs | 420 µs | 1.2× faster | ~about the same | 434 KB → 463 KB → 463 KB (1.1× more, 1.1× more) | 947 → 1,004 → 1,004 (1.1× more, 1.1× more) |
| LargeMixedTree10k | 304 ms | 261 ms | 307 ms | 1.2× faster | ~about the same | 353 MB → 363 MB → 363 MB (about the same, about the same) | 413,246 → 695,873 → 695,873 (1.7× more, 1.7× more) |

</details>

<details><summary>TinyBubbles: 5 benchmarks</summary>

test binary 4.9 MB → 4.7 MB → 5.5 MB (about the same, 1.1× larger) · gzipped 2.8 MB → 1.2 MB → 1.4 MB (2.3× smaller, 2.0× smaller) · peak RSS 103 MB → 425 MB → 508 MB (4.1× more, 4.9× more) · elapsed 131 ms → 97.4 ms → 96.9 ms (1.3× faster, 1.4× faster)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-428d1a12 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-428d1a12 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| RendererFirstFrame_OLED_PixelFallback | 58.0 µs | 45.6 µs | 43.0 µs | 1.3× faster | 1.3× faster | 1.6 KB → 2.2 KB → 2.2 KB (1.4× more, 1.4× more) | 2 → 2 → 2 (about the same, about the same) |
| RendererFirstFrame_FeatherTFT_FillRect | 93.5 µs | 74.8 µs | 78.1 µs | 1.3× faster | 1.2× faster | 5.6 KB → 5.3 KB → 5.3 KB (about the same, about the same) | 2 → 2 → 2 (about the same, about the same) |
| RendererSteadyState_Unchanged | 1.30 µs | 1.37 µs | 1.41 µs | ~1.1× slower | ~1.1× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| RendererSteadyState_CounterUpdate | 2.75 µs | 3.68 µs | 2.65 µs | ~1.3× slower | ~about the same | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| RendererUnicodeChartGlyphs | 67.0 µs | 51.0 µs | 50.8 µs | 1.3× faster | 1.3× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |

</details>

<details><summary>ntpdf/native/internal/rasterx: 2 benchmarks</summary>

test binary 5.1 MB → 5.3 MB → 6.1 MB (1.1× larger, 1.2× larger) · gzipped 2.9 MB → 1.4 MB → 1.5 MB (2.1× smaller, 1.9× smaller) · peak RSS 107 MB → 346 MB → 398 MB (3.2× more, 3.7× more) · elapsed 4.92 s → 4.93 s → 4.92 s (about the same, about the same)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-428d1a12 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-428d1a12 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| ScannerSmallPath/band | 17.9 µs | 19.0 µs | 18.9 µs | 1.1× slower | 1.1× slower | 493 B → 456 B → 456 B (1.1× less, 1.1× less) | 0 → 0 → 0 (same, same) |
| ScannerSmallPath/full-canvas | 9.67 ms | 9.80 ms | 9.77 ms | about the same | about the same | 42 KB → 42 KB → 42 KB (about the same, about the same) | 0 → 0 → 0 (same, same) |

</details>

<details><summary>ntpicture/animation: 5 benchmarks</summary>

test binary 7.6 MB → 6.4 MB → 7.1 MB (1.2× smaller, 1.1× smaller) · gzipped 4.3 MB → 1.7 MB → 1.9 MB (2.6× smaller, 2.3× smaller) · peak RSS 129 MB → 454 MB → 457 MB (3.5× more, 3.5× more) · elapsed 19.0 s → 23.8 s → 24.0 s (1.2× slower, 1.3× slower)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-428d1a12 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-428d1a12 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| ReadOnlyPageDraw/Concrete | 651 µs | 807 µs | 753 µs | 1.2× slower | 1.2× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| ReadOnlyPageDraw/ReadOnly | 28.6 ms | 38.8 ms | 39.2 ms | 1.4× slower | 1.4× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| CompositePage/Advance | 2.45 ms | 2.07 ms | 2.25 ms | ~1.2× faster | ~1.1× faster | 14 MB → 14 MB → 14 MB (about the same, about the same) | 10 → 12 → 12 (1.2× more, 1.2× more) |
| CompositePage/Relayout | 4.10 ms | 3.51 ms | 3.52 ms | 1.2× faster | 1.2× faster | 27 MB → 27 MB → 27 MB (about the same, about the same) | 11 → 11 → 11 (about the same, about the same) |
| CompositeImmutableRelayout | 2.11 ms | 2.06 ms | 1.96 ms | ~about the same | ~1.1× faster | 13 MB → 13 MB → 13 MB (about the same, about the same) | 9 → 9 → 9 (about the same, about the same) |

</details>

<details><summary>Run details</summary>

- 20261210T183143Z · Linux x86_64 · CPU AMD EPYC 7763 64-Core Processor · target native
- commit `c98097b8c9c6a141a900bc70af95344ca5d40d26`

| Toolchain | Version | Executable | GOMAXPROCS |
|---|---|---|---|
| Go 1.27.5 | go version go1.27.5 linux/amd64 | /opt/hostedtoolcache/go/1.27.5/x64/bin/go | 1 |
| TinyGo 0.45.0 | tinygo version 0.45.0 linux/amd64 (using go version go1.27.5 and LLVM version 22.1.4) | /opt/tinygo-release/bin/tinygo | — |
| TinyGo 0.46.0-dev-428d1a12 | tinygo version 0.46.0-dev-428d1a12 linux/amd64 (using go version go1.27.5 and LLVM version 22.1.4) | /opt/tinygo-dev/bin/tinygo | — |

```
Go 1.27.5 · mods/TinyBubbles: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.TsoIbj5PgH/bench.test -tags=noasm && /tmp/tmp.TsoIbj5PgH/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/TinyBubbles/tinycharts: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.TsoIbj5PgH/bench.test -tags=noasm && /tmp/tmp.TsoIbj5PgH/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/ntpdf/native/internal/rasterx: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.TsoIbj5PgH/bench.test -tags=noasm && /tmp/tmp.TsoIbj5PgH/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/nt3d/aabbtree: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.TsoIbj5PgH/bench.test -tags=noasm && /tmp/tmp.TsoIbj5PgH/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/nt3d/cam: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.TsoIbj5PgH/bench.test -tags=noasm && /tmp/tmp.TsoIbj5PgH/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/ntlayout: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.TsoIbj5PgH/bench.test -tags=noasm && /tmp/tmp.TsoIbj5PgH/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/ntpicture/animation: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.TsoIbj5PgH/bench.test -tags=noasm && /tmp/tmp.TsoIbj5PgH/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/ntactor: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.TsoIbj5PgH/bench.test -tags=noasm && /tmp/tmp.TsoIbj5PgH/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
TinyGo 0.45.0 · mods/TinyBubbles: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.TsoIbj5PgH/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.TsoIbj5PgH/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/TinyBubbles/tinycharts: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.TsoIbj5PgH/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.TsoIbj5PgH/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/ntpdf/native/internal/rasterx: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.TsoIbj5PgH/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.TsoIbj5PgH/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/nt3d/aabbtree: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.TsoIbj5PgH/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.TsoIbj5PgH/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/nt3d/cam: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.TsoIbj5PgH/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.TsoIbj5PgH/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/ntlayout: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.TsoIbj5PgH/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.TsoIbj5PgH/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/ntpicture/animation: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.TsoIbj5PgH/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.TsoIbj5PgH/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/ntactor: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.TsoIbj5PgH/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.TsoIbj5PgH/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-428d1a12 · mods/TinyBubbles: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.TsoIbj5PgH/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.TsoIbj5PgH/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-428d1a12 · mods/TinyBubbles/tinycharts: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.TsoIbj5PgH/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.TsoIbj5PgH/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-428d1a12 · mods/ntpdf/native/internal/rasterx: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.TsoIbj5PgH/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.TsoIbj5PgH/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-428d1a12 · mods/nt3d/aabbtree: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.TsoIbj5PgH/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.TsoIbj5PgH/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-428d1a12 · mods/nt3d/cam: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.TsoIbj5PgH/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.TsoIbj5PgH/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-428d1a12 · mods/ntlayout: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.TsoIbj5PgH/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.TsoIbj5PgH/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-428d1a12 · mods/ntpicture/animation: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.TsoIbj5PgH/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.TsoIbj5PgH/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-428d1a12 · mods/ntactor: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.TsoIbj5PgH/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.TsoIbj5PgH/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
```

</details>
