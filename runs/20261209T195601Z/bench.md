# Corpus benchmarks

20261209T195601Z · Go 1.27.5 vs TinyGo 0.45.0 vs TinyGo 0.46.0-dev-1b42440f · Linux x86_64

| | Speed | Test binary | Peak memory |
|---|---|---|---|
| TinyGo 0.45.0 vs Go 1.27.5 | about the same (8 faster · 27 slower · 1 about the same) | 1.4× smaller (3.0× smaller gzipped) | 3.3× more |
| TinyGo 0.46.0-dev-1b42440f vs Go 1.27.5 | 1.2× faster (15 faster · 17 slower · 4 about the same) | 1.1× smaller (2.5× smaller gzipped) | 4.1× more |

## Packages

Largest speed difference first; median values per operation.

- **nt3d/aabbtree**
  - TinyGo 0.45.0: 6.8× faster · binary 2.1× smaller · peak memory 2.8× more · worst LinearRayCast 1.1× slower · best LinearOverlap 19000× faster
  - TinyGo 0.46.0-dev-1b42440f: 6.6× faster · binary 1.7× smaller · peak memory 3.5× more · worst LinearRayCast 1.1× slower · best LinearOverlap 19000× faster
- **nt3d/cam**
  - TinyGo 0.45.0: 1.8× slower · binary 1.1× smaller · peak memory 4.2× more · worst Eval/Points_100 2.5× slower
  - TinyGo 0.46.0-dev-1b42440f: ~1.1× faster · binary 1.1× larger · peak memory 5.2× more · best Eval/Points_10 ~1.2× faster
- **ntactor**
  - TinyGo 0.45.0: 1.8× slower · binary about the same · peak memory 3.0× more · worst WorldTick 1.8× slower
  - TinyGo 0.46.0-dev-1b42440f: 1.6× slower · binary 1.2× larger · peak memory 4.4× more · worst WorldTick 1.7× slower
- **TinyBubbles/tinycharts**
  - TinyGo 0.45.0: 1.4× slower · binary 1.5× smaller · peak memory 2.9× more · worst Sparkline 2.1× slower · best StreamlineArc ~1.2× faster
  - TinyGo 0.46.0-dev-1b42440f: 1.7× slower · binary 1.2× smaller · peak memory 3.7× more · worst BarChartHorizontal 2.8× slower · best StreamlineArc ~1.2× faster
- **ntlayout**
  - TinyGo 0.45.0: 1.5× slower · binary about the same · peak memory 3.7× more · worst Dashboard200Full 1.6× slower
  - TinyGo 0.46.0-dev-1b42440f: 1.6× slower · binary 1.2× larger · peak memory 5.0× more · worst Dashboard200Full 1.7× slower
- **TinyBubbles**
  - TinyGo 0.45.0: 1.2× slower · binary 1.5× smaller · peak memory 3.4× more · worst RendererSteadyState_Unchanged 1.6× slower · best RendererFirstFrame_FeatherTFT_FillRect 1.1× faster
  - TinyGo 0.46.0-dev-1b42440f: 1.1× slower · binary 1.2× smaller · peak memory 4.1× more · worst RendererSteadyState_Unchanged 1.7× slower · best RendererFirstFrame_FeatherTFT_FillRect 1.4× faster
- **ntpdf/native/internal/rasterx**
  - TinyGo 0.45.0: 1.2× slower · binary 1.3× smaller · peak memory 3.2× more · worst ScannerSmallPath/full-canvas 1.2× slower
  - TinyGo 0.46.0-dev-1b42440f: 1.1× slower · binary 1.1× smaller · peak memory 3.6× more · worst ScannerSmallPath/band ~1.1× slower
- **ntpicture/animation**
  - TinyGo 0.45.0: 1.2× slower · binary 1.7× smaller · peak memory 3.4× more · worst ReadOnlyPageDraw/ReadOnly 1.6× slower
  - TinyGo 0.46.0-dev-1b42440f: ~1.1× slower · binary 1.4× smaller · peak memory 3.9× more · worst ReadOnlyPageDraw/ReadOnly 1.5× slower

<details><summary>nt3d/aabbtree: 6 benchmarks</summary>

test binary 6.9 MB → 3.3 MB → 4.1 MB (2.1× smaller, 1.7× smaller) · gzipped 3.9 MB → 852 KB → 1.0 MB (4.6× smaller, 3.7× smaller) · peak RSS 113 MB → 321 MB → 399 MB (2.8× more, 3.5× more) · elapsed 715 ms → 681 ms → 683 ms (about the same, about the same)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-1b42440f | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-1b42440f | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| Insert | 806 ns | 338 ns | 406 ns | ~2.4× faster | ~2.0× faster | 255 B → 245 B → 245 B (about the same, about the same) | 0 → 0 → 0 (same, same) |
| Update | 1.57 µs | 1.04 µs | 1.03 µs | ~1.5× faster | ~1.5× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| QueryOverlap | 2.77 µs | 2.14 µs | 2.07 µs | 1.3× faster | 1.3× faster | 0 B → 256 B → 256 B (up from 0, up from 0) | 0 → 1 → 1 (up from 0, up from 0) |
| LinearOverlap | 82.0 µs | 4.31 ns | 4.41 ns | 19000× faster | 19000× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| RayCast | 12.4 µs | 10.7 µs | 10.6 µs | ~1.2× faster | ~1.2× faster | 0 B → 512 B → 512 B (up from 0, up from 0) | 0 → 1 → 1 (up from 0, up from 0) |
| LinearRayCast | 303 µs | 323 µs | 321 µs | 1.1× slower | 1.1× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |

</details>

<details><summary>nt3d/cam: 6 benchmarks</summary>

test binary 6.1 MB → 5.3 MB → 6.4 MB (1.1× smaller, 1.1× larger) · gzipped 3.5 MB → 1.4 MB → 1.7 MB (2.4× smaller, 2.0× smaller) · peak RSS 110 MB → 464 MB → 577 MB (4.2× more, 5.2× more) · elapsed 1.85 s → 2.76 s → 1.74 s (1.5× slower, 1.1× faster)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-1b42440f | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-1b42440f | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| Eval/Points_10 | 581 ns | 1.10 µs | 490 ns | 1.9× slower | ~1.2× faster | 0 B → 271 B → 0 B (up from 0, same) | 0 → 19 → 0 (up from 0, same) |
| Eval/Points_100 | 431 ns | 1.08 µs | 387 ns | 2.5× slower | ~1.1× faster | 0 B → 271 B → 0 B (up from 0, same) | 0 → 19 → 0 (up from 0, same) |
| Eval/Points_1000 | 454 ns | 1.12 µs | 410 ns | 2.5× slower | ~1.1× faster | 0 B → 271 B → 0 B (up from 0, same) | 0 → 19 → 0 (up from 0, same) |
| NewPath/Points_10 | 30.4 µs | 44.7 µs | 28.0 µs | 1.5× slower | ~1.1× faster | 22 KB → 20 KB → 20 KB (1.1× less, 1.1× less) | 24 → 26 → 26 (1.1× more, 1.1× more) |
| NewPath/Points_100 | 326 µs | 486 µs | 303 µs | 1.5× slower | 1.1× faster | 195 KB → 187 KB → 187 KB (about the same, about the same) | 24 → 26 → 26 (1.1× more, 1.1× more) |
| NewPath/Points_1000 | 3.26 ms | 4.90 ms | 3.10 ms | 1.5× slower | 1.1× faster | 1.9 MB → 1.9 MB → 1.9 MB (about the same, about the same) | 24 → 26 → 26 (1.1× more, 1.1× more) |

</details>

<details><summary>ntactor: 2 benchmarks</summary>

test binary 7.5 MB → 7.6 MB → 8.9 MB (about the same, 1.2× larger) · gzipped 4.2 MB → 2.0 MB → 2.3 MB (2.1× smaller, 1.8× smaller) · peak RSS 155 MB → 460 MB → 684 MB (3.0× more, 4.4× more) · elapsed 250 ms → 424 ms → 362 ms (1.7× slower, 1.4× slower)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-1b42440f | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-1b42440f | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| WorldTick | 634 ns | 1.14 µs | 1.07 µs | 1.8× slower | 1.7× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| FlockGridIndex | 473 µs | 825 µs | 708 µs | 1.7× slower | 1.5× slower | 1.7 KB → 1.7 KB → 1.7 KB (about the same, about the same) | 21 → 21 → 21 (about the same, about the same) |

</details>

<details><summary>TinyBubbles/tinycharts: 6 benchmarks</summary>

test binary 4.8 MB → 3.1 MB → 3.9 MB (1.5× smaller, 1.2× smaller) · gzipped 2.8 MB → 817 KB → 1.0 MB (3.4× smaller, 2.7× smaller) · peak RSS 103 MB → 294 MB → 382 MB (2.9× more, 3.7× more) · elapsed 18.5 ms → 16.2 ms → 15.7 ms (1.1× faster, 1.2× faster)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-1b42440f | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-1b42440f | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| BrailleGridDrawLine | 987 ns | 1.72 µs | 1.61 µs | 1.7× slower | ~1.6× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| StreamlineBraille | 2.40 µs | 4.05 µs | 4.30 µs | 1.7× slower | 1.8× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| StreamlineArc | 813 ns | 653 ns | 681 ns | ~1.2× faster | ~1.2× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| Sparkline | 576 ns | 1.20 µs | 1.10 µs | 2.1× slower | 1.9× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| BarChartHorizontal | 251 ns | 429 ns | 691 ns | ~1.7× slower | 2.8× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| LogicChart | 1.13 µs | 1.06 µs | 1.81 µs | ~1.1× faster | 1.6× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |

</details>

<details><summary>ntlayout: 4 benchmarks</summary>

test binary 7.5 MB → 7.4 MB → 8.6 MB (about the same, 1.2× larger) · gzipped 4.3 MB → 1.9 MB → 2.2 MB (2.2× smaller, 1.9× smaller) · peak RSS 130 MB → 475 MB → 648 MB (3.7× more, 5.0× more) · elapsed 152 s → 210 s → 233 s (1.4× slower, 1.5× slower)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-1b42440f | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-1b42440f | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| Dashboard200Full | 4.09 ms | 6.73 ms | 6.76 ms | 1.6× slower | 1.7× slower | 3.9 MB → 3.9 MB → 3.9 MB (about the same, about the same) | 8,780 → 11,915 → 11,915 (1.4× more, 1.4× more) |
| Dashboard200Resize | 1.41 ms | 2.22 ms | 2.22 ms | 1.6× slower | 1.6× slower | 1.4 MB → 1.4 MB → 1.4 MB (about the same, about the same) | 3,222 → 4,616 → 4,616 (1.4× more, 1.4× more) |
| Dashboard200IncrementalLeaf | 433 µs | 644 µs | 649 µs | 1.5× slower | 1.5× slower | 434 KB → 423 KB → 423 KB (about the same, about the same) | 947 → 1,188 → 1,188 (1.3× more, 1.3× more) |
| LargeMixedTree10k | 295 ms | 410 ms | 455 ms | 1.4× slower | 1.5× slower | 353 MB → 345 MB → 345 MB (about the same, about the same) | 413,246 → 719,679 → 719,679 (1.7× more, 1.7× more) |

</details>

<details><summary>TinyBubbles: 5 benchmarks</summary>

test binary 4.9 MB → 3.2 MB → 4.0 MB (1.5× smaller, 1.2× smaller) · gzipped 2.8 MB → 849 KB → 1.0 MB (3.3× smaller, 2.7× smaller) · peak RSS 129 MB → 435 MB → 526 MB (3.4× more, 4.1× more) · elapsed 127 ms → 126 ms → 104 ms (about the same, 1.2× faster)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-1b42440f | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-1b42440f | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| RendererFirstFrame_OLED_PixelFallback | 53.0 µs | 64.5 µs | 49.0 µs | ~1.2× slower | ~1.1× faster | 1.6 KB → 1.5 KB → 1.5 KB (about the same, about the same) | 2 → 2 → 2 (about the same, about the same) |
| RendererFirstFrame_FeatherTFT_FillRect | 93.3 µs | 83.8 µs | 68.4 µs | 1.1× faster | 1.4× faster | 5.6 KB → 5.3 KB → 5.3 KB (about the same, about the same) | 2 → 2 → 2 (about the same, about the same) |
| RendererSteadyState_Unchanged | 1.30 µs | 2.13 µs | 2.20 µs | 1.6× slower | 1.7× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| RendererSteadyState_CounterUpdate | 2.64 µs | 3.82 µs | 3.99 µs | 1.4× slower | 1.5× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| RendererUnicodeChartGlyphs | 67.8 µs | 76.0 µs | 60.2 µs | 1.1× slower | 1.1× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |

</details>

<details><summary>ntpdf/native/internal/rasterx: 2 benchmarks</summary>

test binary 5.1 MB → 3.8 MB → 4.6 MB (1.3× smaller, 1.1× smaller) · gzipped 2.9 MB → 956 KB → 1.2 MB (3.1× smaller, 2.5× smaller) · peak RSS 106 MB → 342 MB → 380 MB (3.2× more, 3.6× more) · elapsed 4.89 s → 5.94 s → 4.91 s (1.2× slower, about the same)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-1b42440f | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-1b42440f | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| ScannerSmallPath/band | 18.0 µs | 21.7 µs | 19.7 µs | 1.2× slower | ~1.1× slower | 493 B → 455 B → 455 B (1.1× less, 1.1× less) | 0 → 0 → 0 (same, same) |
| ScannerSmallPath/full-canvas | 9.58 ms | 11.8 ms | 9.73 ms | 1.2× slower | about the same | 42 KB → 42 KB → 42 KB (about the same, about the same) | 0 → 0 → 0 (same, same) |

</details>

<details><summary>ntpicture/animation: 5 benchmarks</summary>

test binary 7.6 MB → 4.4 MB → 5.3 MB (1.7× smaller, 1.4× smaller) · gzipped 4.3 MB → 1.2 MB → 1.4 MB (3.7× smaller, 3.1× smaller) · peak RSS 129 MB → 440 MB → 500 MB (3.4× more, 3.9× more) · elapsed 18.7 s → 28.1 s → 26.8 s (1.5× slower, 1.4× slower)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-1b42440f | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-1b42440f | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| ReadOnlyPageDraw/Concrete | 609 µs | 602 µs | 651 µs | ~about the same | ~1.1× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| ReadOnlyPageDraw/ReadOnly | 28.6 ms | 46.2 ms | 44.2 ms | 1.6× slower | 1.5× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| CompositePage/Advance | 2.38 ms | 2.56 ms | 2.28 ms | ~1.1× slower | ~about the same | 14 MB → 14 MB → 14 MB (about the same, about the same) | 10 → 12 → 12 (1.2× more, 1.2× more) |
| CompositePage/Relayout | 3.84 ms | 4.08 ms | 4.00 ms | 1.1× slower | about the same | 27 MB → 27 MB → 27 MB (about the same, about the same) | 11 → 11 → 11 (about the same, about the same) |
| CompositeImmutableRelayout | 1.85 ms | 2.11 ms | 1.89 ms | 1.1× slower | ~about the same | 13 MB → 13 MB → 13 MB (about the same, about the same) | 9 → 9 → 9 (about the same, about the same) |

</details>

<details><summary>Run details</summary>

- 20261209T195601Z · Linux x86_64 · CPU AMD EPYC 7763 64-Core Processor · target native
- commit `615873df64c406ae7ba2f32bc057e6573a3f4fda`

| Toolchain | Version | Executable | GOMAXPROCS |
|---|---|---|---|
| Go 1.27.5 | go version go1.27.5 linux/amd64 | /opt/hostedtoolcache/go/1.27.5/x64/bin/go | 1 |
| TinyGo 0.45.0 | tinygo version 0.45.0 linux/amd64 (using go version go1.27.5 and LLVM version 22.1.4) | /opt/tinygo-release/bin/tinygo | — |
| TinyGo 0.46.0-dev-1b42440f | tinygo version 0.46.0-dev-1b42440f linux/amd64 (using go version go1.27.5 and LLVM version 22.1.4) | /opt/tinygo-dev/bin/tinygo | — |

```
Go 1.27.5 · mods/TinyBubbles: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.LfnUB7iS0R/bench.test -tags=noasm && /tmp/tmp.LfnUB7iS0R/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/TinyBubbles/tinycharts: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.LfnUB7iS0R/bench.test -tags=noasm && /tmp/tmp.LfnUB7iS0R/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/ntpdf/native/internal/rasterx: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.LfnUB7iS0R/bench.test -tags=noasm && /tmp/tmp.LfnUB7iS0R/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/nt3d/aabbtree: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.LfnUB7iS0R/bench.test -tags=noasm && /tmp/tmp.LfnUB7iS0R/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/nt3d/cam: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.LfnUB7iS0R/bench.test -tags=noasm && /tmp/tmp.LfnUB7iS0R/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/ntlayout: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.LfnUB7iS0R/bench.test -tags=noasm && /tmp/tmp.LfnUB7iS0R/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/ntpicture/animation: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.LfnUB7iS0R/bench.test -tags=noasm && /tmp/tmp.LfnUB7iS0R/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/ntactor: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.LfnUB7iS0R/bench.test -tags=noasm && /tmp/tmp.LfnUB7iS0R/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
TinyGo 0.45.0 · mods/TinyBubbles: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.LfnUB7iS0R/bench.test -tags=noasm -gc=precise && /tmp/tmp.LfnUB7iS0R/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/TinyBubbles/tinycharts: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.LfnUB7iS0R/bench.test -tags=noasm -gc=precise && /tmp/tmp.LfnUB7iS0R/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/ntpdf/native/internal/rasterx: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.LfnUB7iS0R/bench.test -tags=noasm -gc=precise && /tmp/tmp.LfnUB7iS0R/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/nt3d/aabbtree: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.LfnUB7iS0R/bench.test -tags=noasm -gc=precise && /tmp/tmp.LfnUB7iS0R/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/nt3d/cam: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.LfnUB7iS0R/bench.test -tags=noasm -gc=precise && /tmp/tmp.LfnUB7iS0R/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/ntlayout: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.LfnUB7iS0R/bench.test -tags=noasm -gc=precise && /tmp/tmp.LfnUB7iS0R/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/ntpicture/animation: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.LfnUB7iS0R/bench.test -tags=noasm -gc=precise && /tmp/tmp.LfnUB7iS0R/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/ntactor: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.LfnUB7iS0R/bench.test -tags=noasm -gc=precise && /tmp/tmp.LfnUB7iS0R/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-1b42440f · mods/TinyBubbles: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.LfnUB7iS0R/bench.test -tags=noasm -gc=precise && /tmp/tmp.LfnUB7iS0R/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-1b42440f · mods/TinyBubbles/tinycharts: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.LfnUB7iS0R/bench.test -tags=noasm -gc=precise && /tmp/tmp.LfnUB7iS0R/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-1b42440f · mods/ntpdf/native/internal/rasterx: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.LfnUB7iS0R/bench.test -tags=noasm -gc=precise && /tmp/tmp.LfnUB7iS0R/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-1b42440f · mods/nt3d/aabbtree: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.LfnUB7iS0R/bench.test -tags=noasm -gc=precise && /tmp/tmp.LfnUB7iS0R/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-1b42440f · mods/nt3d/cam: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.LfnUB7iS0R/bench.test -tags=noasm -gc=precise && /tmp/tmp.LfnUB7iS0R/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-1b42440f · mods/ntlayout: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.LfnUB7iS0R/bench.test -tags=noasm -gc=precise && /tmp/tmp.LfnUB7iS0R/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-1b42440f · mods/ntpicture/animation: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.LfnUB7iS0R/bench.test -tags=noasm -gc=precise && /tmp/tmp.LfnUB7iS0R/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-1b42440f · mods/ntactor: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.LfnUB7iS0R/bench.test -tags=noasm -gc=precise && /tmp/tmp.LfnUB7iS0R/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
```

</details>
