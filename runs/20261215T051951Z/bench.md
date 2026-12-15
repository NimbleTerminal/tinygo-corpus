# Corpus benchmarks

20261215T051951Z · Go 1.27.5 vs TinyGo 0.45.0 vs TinyGo 0.46.0-dev-7fab0638 · Linux x86_64

**Settings** (flags shared by every package):

- Go 1.27.5: build `-tags=noasm` · run `-test.benchtime=100x -test.count=5 -test.cpu=1`
- TinyGo 0.45.0: build `-tags=noasm -gc=boehm -opt=2` · run `-test.benchtime=100x -test.count=5`
- TinyGo 0.46.0-dev-7fab0638: build `-tags=noasm -gc=boehm -opt=2` · run `-test.benchtime=100x -test.count=5`

TinyGo is built with the -opt level shown above for speed; TinyGo's default is -opt=z, which optimizes for size, so these test binaries are larger and usually faster than a default build. Per-package flags such as -stack-size come from corpus.yaml; the full commands are under Run details.

> ⚠ Most results have fewer than 3 samples or more noise than difference. Treat small differences as unreliable (marked ~).

| | Speed | Test binary | Peak memory |
|---|---|---|---|
| TinyGo 0.45.0 vs Go 1.27.5 | ~1.9× faster (22 faster · 8 slower · 6 about the same) | 1.1× larger (2.1× smaller gzipped) | 3.4× more |
| TinyGo 0.46.0-dev-7fab0638 vs Go 1.27.5 | ~1.9× faster (20 faster · 8 slower · 8 about the same) | 1.2× larger (1.9× smaller gzipped) | 4.4× more |

## Packages

Largest speed difference first; median values per operation.

- **nt3d/aabbtree**
  - TinyGo 0.45.0: 36× faster · binary 1.4× smaller · peak memory 2.9× more · best LinearRayCast 46000× faster
  - TinyGo 0.46.0-dev-7fab0638: 36× faster · binary 1.2× smaller · peak memory 3.6× more · best LinearRayCast 41000× faster
- **TinyBubbles**
  - TinyGo 0.45.0: ~1.1× faster · binary about the same · peak memory 3.4× more · best RendererSteadyState_CounterUpdate ~1.2× faster
  - TinyGo 0.46.0-dev-7fab0638: 1.2× faster · binary 1.1× larger · peak memory 4.0× more · best RendererFirstFrame_FeatherTFT_FillRect 1.3× faster
- **ntactor**
  - TinyGo 0.45.0: 1.1× slower · binary 1.5× larger · peak memory 3.0× more · worst WorldTick ~1.1× slower
  - TinyGo 0.46.0-dev-7fab0638: 1.1× slower · binary 1.6× larger · peak memory 4.5× more · worst FlockGridIndex 1.2× slower
- **TinyBubbles/tinycharts**
  - TinyGo 0.45.0: ~about the same · binary about the same · peak memory 2.9× more · worst BarChartHorizontal ~1.4× slower · best BrailleGridDrawLine ~1.4× faster
  - TinyGo 0.46.0-dev-7fab0638: ~1.1× faster · binary 1.1× larger · peak memory 4.3× more · worst Sparkline ~1.1× slower · best StreamlineArc ~1.2× faster
- **ntlayout**
  - TinyGo 0.45.0: 1.1× faster · binary 1.5× larger · peak memory 4.1× more · best Dashboard200Full 1.1× faster
  - TinyGo 0.46.0-dev-7fab0638: ~about the same · binary 1.5× larger · peak memory 5.7× more · worst Dashboard200IncrementalLeaf ~1.1× slower
- **nt3d/cam**
  - TinyGo 0.45.0: ~1.1× faster · binary 1.3× larger · peak memory 4.3× more · worst Eval/Points_1000 ~1.3× slower · best NewPath/Points_1000 1.3× faster
  - TinyGo 0.46.0-dev-7fab0638: 1.1× faster · binary 1.4× larger · peak memory 5.0× more · worst Eval/Points_1000 1.3× slower · best NewPath/Points_100 1.3× faster
- **ntpdf/native/internal/rasterx**
  - TinyGo 0.45.0: ~about the same · binary 1.1× larger · peak memory 3.3× more · worst ScannerSmallPath/band ~1.1× slower
  - TinyGo 0.46.0-dev-7fab0638: ~1.1× slower · binary 1.2× larger · peak memory 4.5× more · worst ScannerSmallPath/band ~1.1× slower
- **ntpicture/animation**
  - TinyGo 0.45.0: ~about the same · binary 1.2× smaller · peak memory 3.4× more · worst ReadOnlyPageDraw/ReadOnly 1.3× slower · best CompositePage/Relayout 1.6× faster
  - TinyGo 0.46.0-dev-7fab0638: ~1.1× faster · binary 1.1× smaller · peak memory 3.6× more · worst ReadOnlyPageDraw/ReadOnly 1.4× slower · best CompositePage/Relayout 1.6× faster

<details><summary>nt3d/aabbtree: 6 benchmarks</summary>

test binary 6.9 MB → 4.8 MB → 5.6 MB (1.4× smaller, 1.2× smaller) · gzipped 3.9 MB → 1.3 MB → 1.5 MB (3.1× smaller, 2.7× smaller) · peak RSS 114 MB → 328 MB → 416 MB (2.9× more, 3.6× more) · elapsed 588 ms → 471 ms → 485 ms (1.2× faster, 1.2× faster)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-7fab0638 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-7fab0638 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| Insert | 759 ns | 422 ns | 422 ns | ~1.8× faster | ~1.8× faster | 255 B → 253 B → 253 B (about the same, about the same) | 0 → 0 → 0 (same, same) |
| Update | 1.11 µs | 1.02 µs | 1.05 µs | ~1.1× faster | ~1.1× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| QueryOverlap | 1.84 µs | 1.66 µs | 1.58 µs | ~1.1× faster | ~1.2× faster | 0 B → 272 B → 0 B (up from 0, same) | 0 → 1 → 0 (up from 0, same) |
| LinearOverlap | 80.3 µs | 5.07 ns | 4.26 ns | 16000× faster | 19000× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| RayCast | 9.30 µs | 6.95 µs | 7.08 µs | 1.3× faster | 1.3× faster | 0 B → 672 B → 0 B (up from 0, same) | 0 → 1 → 0 (up from 0, same) |
| LinearRayCast | 239 µs | 5.21 ns | 5.89 ns | 46000× faster | 41000× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |

</details>

<details><summary>TinyBubbles: 5 benchmarks</summary>

test binary 4.9 MB → 4.7 MB → 5.5 MB (about the same, 1.1× larger) · gzipped 2.8 MB → 1.2 MB → 1.4 MB (2.3× smaller, 2.0× smaller) · peak RSS 127 MB → 436 MB → 512 MB (3.4× more, 4.0× more) · elapsed 112 ms → 99.1 ms → 87.5 ms (1.1× faster, 1.3× faster)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-7fab0638 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-7fab0638 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| RendererFirstFrame_OLED_PixelFallback | 44.2 µs | 45.4 µs | 44.2 µs | ~about the same | ~about the same | 1.6 KB → 2.2 KB → 2.2 KB (1.4× more, 1.4× more) | 2 → 2 → 2 (about the same, about the same) |
| RendererFirstFrame_FeatherTFT_FillRect | 80.9 µs | 76.6 µs | 62.9 µs | ~1.1× faster | 1.3× faster | 5.6 KB → 5.3 KB → 5.3 KB (about the same, about the same) | 2 → 2 → 2 (about the same, about the same) |
| RendererSteadyState_Unchanged | 1.27 µs | 1.26 µs | 1.11 µs | ~about the same | ~1.1× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| RendererSteadyState_CounterUpdate | 2.59 µs | 2.16 µs | 2.14 µs | ~1.2× faster | 1.2× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| RendererUnicodeChartGlyphs | 60.3 µs | 54.0 µs | 49.9 µs | 1.1× faster | 1.2× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |

</details>

<details><summary>ntactor: 2 benchmarks</summary>

test binary 7.5 MB → 11 MB → 12 MB (1.5× larger, 1.6× larger) · gzipped 4.2 MB → 2.9 MB → 3.1 MB (1.4× smaller, 1.4× smaller) · peak RSS 155 MB → 461 MB → 690 MB (3.0× more, 4.5× more) · elapsed 260 ms → 271 ms → 310 ms (about the same, 1.2× slower)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-7fab0638 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-7fab0638 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| WorldTick | 439 ns | 472 ns | 471 ns | ~1.1× slower | ~1.1× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| FlockGridIndex | 496 µs | 529 µs | 609 µs | 1.1× slower | 1.2× slower | 1.7 KB → 2.1 KB → 2.1 KB (1.3× more, 1.3× more) | 21 → 21 → 21 (about the same, about the same) |

</details>

<details><summary>TinyBubbles/tinycharts: 6 benchmarks</summary>

test binary 4.8 MB → 4.6 MB → 5.4 MB (about the same, 1.1× larger) · gzipped 2.8 MB → 1.2 MB → 1.4 MB (2.3× smaller, 2.0× smaller) · peak RSS 103 MB → 294 MB → 445 MB (2.9× more, 4.3× more) · elapsed 15.5 ms → 9.76 ms → 9.33 ms (1.6× faster, 1.7× faster)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-7fab0638 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-7fab0638 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| BrailleGridDrawLine | 972 ns | 718 ns | 904 ns | ~1.4× faster | ~1.1× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| StreamlineBraille | 2.54 µs | 2.31 µs | 2.20 µs | ~1.1× faster | ~1.2× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| StreamlineArc | 604 ns | 523 ns | 483 ns | ~1.2× faster | ~1.2× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| Sparkline | 629 ns | 701 ns | 663 ns | ~1.1× slower | ~1.1× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| BarChartHorizontal | 270 ns | 386 ns | 272 ns | ~1.4× slower | ~about the same | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| LogicChart | 1.12 µs | 1.00 µs | 926 ns | ~1.1× faster | ~1.2× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |

</details>

<details><summary>ntlayout: 4 benchmarks</summary>

test binary 7.5 MB → 11 MB → 11 MB (1.5× larger, 1.5× larger) · gzipped 4.3 MB → 2.7 MB → 2.9 MB (1.6× smaller, 1.5× smaller) · peak RSS 129 MB → 527 MB → 736 MB (4.1× more, 5.7× more) · elapsed 132 s → 132 s → 130 s (about the same, about the same)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-7fab0638 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-7fab0638 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| Dashboard200Full | 3.52 ms | 3.07 ms | 3.50 ms | 1.1× faster | ~about the same | 3.9 MB → 4.3 MB → 4.3 MB (1.1× more, 1.1× more) | 8,780 → 9,707 → 9,707 (1.1× more, 1.1× more) |
| Dashboard200Resize | 1.21 ms | 1.10 ms | 1.26 ms | 1.1× faster | ~about the same | 1.4 MB → 1.6 MB → 1.6 MB (1.1× more, 1.1× more) | 3,222 → 3,867 → 3,867 (1.2× more, 1.2× more) |
| Dashboard200IncrementalLeaf | 360 µs | 323 µs | 384 µs | 1.1× faster | ~1.1× slower | 434 KB → 463 KB → 463 KB (1.1× more, 1.1× more) | 947 → 1,004 → 1,004 (1.1× more, 1.1× more) |
| LargeMixedTree10k | 253 ms | 258 ms | 253 ms | ~about the same | ~about the same | 353 MB → 363 MB → 363 MB (about the same, about the same) | 413,246 → 695,873 → 695,873 (1.7× more, 1.7× more) |

</details>

<details><summary>nt3d/cam: 6 benchmarks</summary>

test binary 6.1 MB → 7.8 MB → 8.5 MB (1.3× larger, 1.4× larger) · gzipped 3.5 MB → 2.1 MB → 2.2 MB (1.7× smaller, 1.6× smaller) · peak RSS 110 MB → 472 MB → 551 MB (4.3× more, 5.0× more) · elapsed 1.42 s → 1.10 s → 1.17 s (1.3× faster, 1.2× faster)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-7fab0638 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-7fab0638 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| Eval/Points_10 | 428 ns | 429 ns | 410 ns | ~about the same | ~about the same | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| Eval/Points_100 | 513 ns | 457 ns | 466 ns | ~1.1× faster | ~1.1× faster | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| Eval/Points_1000 | 372 ns | 479 ns | 467 ns | ~1.3× slower | 1.3× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| NewPath/Points_10 | 23.6 µs | 20.9 µs | 21.3 µs | ~1.1× faster | ~1.1× faster | 22 KB → 21 KB → 21 KB (about the same, about the same) | 24 → 26 → 26 (1.1× more, 1.1× more) |
| NewPath/Points_100 | 244 µs | 192 µs | 187 µs | 1.3× faster | 1.3× faster | 195 KB → 188 KB → 188 KB (about the same, about the same) | 24 → 26 → 26 (1.1× more, 1.1× more) |
| NewPath/Points_1000 | 2.49 ms | 1.95 ms | 2.09 ms | 1.3× faster | 1.2× faster | 1.9 MB → 1.9 MB → 1.9 MB (about the same, about the same) | 24 → 26 → 26 (1.1× more, 1.1× more) |

</details>

<details><summary>ntpdf/native/internal/rasterx: 2 benchmarks</summary>

test binary 5.1 MB → 5.3 MB → 6.1 MB (1.1× larger, 1.2× larger) · gzipped 2.9 MB → 1.4 MB → 1.5 MB (2.1× smaller, 1.9× smaller) · peak RSS 105 MB → 344 MB → 472 MB (3.3× more, 4.5× more) · elapsed 3.76 s → 3.73 s → 3.77 s (about the same, about the same)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-7fab0638 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-7fab0638 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| ScannerSmallPath/band | 14.4 µs | 15.5 µs | 15.9 µs | ~1.1× slower | ~1.1× slower | 493 B → 456 B → 456 B (1.1× less, 1.1× less) | 0 → 0 → 0 (same, same) |
| ScannerSmallPath/full-canvas | 7.36 ms | 7.38 ms | 7.46 ms | ~about the same | ~about the same | 42 KB → 42 KB → 42 KB (about the same, about the same) | 0 → 0 → 0 (same, same) |

</details>

<details><summary>ntpicture/animation: 5 benchmarks</summary>

test binary 7.6 MB → 6.4 MB → 7.1 MB (1.2× smaller, 1.1× smaller) · gzipped 4.3 MB → 1.7 MB → 1.8 MB (2.6× smaller, 2.3× smaller) · peak RSS 129 MB → 441 MB → 464 MB (3.4× more, 3.6× more) · elapsed 17.8 s → 20.3 s → 21.3 s (1.1× slower, 1.2× slower)

| Benchmark | Go 1.27.5 | TinyGo 0.45.0 | TinyGo 0.46.0-dev-7fab0638 | vs TinyGo 0.45.0 | vs TinyGo 0.46.0-dev-7fab0638 | Memory/op | Allocs/op |
|---|---:|---:|---:|---|---|---|---|
| ReadOnlyPageDraw/Concrete | 986 µs | 985 µs | 981 µs | ~about the same | ~about the same | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| ReadOnlyPageDraw/ReadOnly | 24.2 ms | 31.1 ms | 33.0 ms | 1.3× slower | 1.4× slower | 0 B → 0 B → 0 B (same, same) | 0 → 0 → 0 (same, same) |
| CompositePage/Advance | 2.76 ms | 2.27 ms | 2.08 ms | ~1.2× faster | ~1.3× faster | 14 MB → 14 MB → 14 MB (about the same, about the same) | 10 → 12 → 12 (1.2× more, 1.2× more) |
| CompositePage/Relayout | 5.58 ms | 3.50 ms | 3.55 ms | 1.6× faster | 1.6× faster | 27 MB → 27 MB → 27 MB (about the same, about the same) | 11 → 11 → 11 (about the same, about the same) |
| CompositeImmutableRelayout | 1.88 ms | 2.26 ms | 2.22 ms | ~1.2× slower | ~1.2× slower | 13 MB → 13 MB → 13 MB (about the same, about the same) | 9 → 9 → 9 (about the same, about the same) |

</details>

<details><summary>Run details</summary>

- 20261215T051951Z · Linux x86_64 · CPU INTEL(R) XEON(R) PLATINUM 8573C · target native
- commit `c98097b8c9c6a141a900bc70af95344ca5d40d26`

| Toolchain | Version | Executable | GOMAXPROCS |
|---|---|---|---|
| Go 1.27.5 | go version go1.27.5 linux/amd64 | /opt/hostedtoolcache/go/1.27.5/x64/bin/go | 1 |
| TinyGo 0.45.0 | tinygo version 0.45.0 linux/amd64 (using go version go1.27.5 and LLVM version 22.1.4) | /opt/tinygo-release/bin/tinygo | — |
| TinyGo 0.46.0-dev-7fab0638 | tinygo version 0.46.0-dev-7fab0638 linux/amd64 (using go version go1.27.5 and LLVM version 22.1.4) | /opt/tinygo-dev/bin/tinygo | — |

```
Go 1.27.5 · mods/TinyBubbles: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.x7bDZOLRN5/bench.test -tags=noasm && /tmp/tmp.x7bDZOLRN5/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/TinyBubbles/tinycharts: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.x7bDZOLRN5/bench.test -tags=noasm && /tmp/tmp.x7bDZOLRN5/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/ntpdf/native/internal/rasterx: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.x7bDZOLRN5/bench.test -tags=noasm && /tmp/tmp.x7bDZOLRN5/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/nt3d/aabbtree: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.x7bDZOLRN5/bench.test -tags=noasm && /tmp/tmp.x7bDZOLRN5/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/nt3d/cam: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.x7bDZOLRN5/bench.test -tags=noasm && /tmp/tmp.x7bDZOLRN5/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/ntlayout: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.x7bDZOLRN5/bench.test -tags=noasm && /tmp/tmp.x7bDZOLRN5/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/ntpicture/animation: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.x7bDZOLRN5/bench.test -tags=noasm && /tmp/tmp.x7bDZOLRN5/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
Go 1.27.5 · mods/ntactor: /opt/hostedtoolcache/go/1.27.5/x64/bin/go test -c -o /tmp/tmp.x7bDZOLRN5/bench.test -tags=noasm && /tmp/tmp.x7bDZOLRN5/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1
TinyGo 0.45.0 · mods/TinyBubbles: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.x7bDZOLRN5/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.x7bDZOLRN5/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/TinyBubbles/tinycharts: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.x7bDZOLRN5/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.x7bDZOLRN5/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/ntpdf/native/internal/rasterx: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.x7bDZOLRN5/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.x7bDZOLRN5/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/nt3d/aabbtree: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.x7bDZOLRN5/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.x7bDZOLRN5/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/nt3d/cam: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.x7bDZOLRN5/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.x7bDZOLRN5/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/ntlayout: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.x7bDZOLRN5/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.x7bDZOLRN5/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/ntpicture/animation: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.x7bDZOLRN5/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.x7bDZOLRN5/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.45.0 · mods/ntactor: /opt/tinygo-release/bin/tinygo test -c -o /tmp/tmp.x7bDZOLRN5/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.x7bDZOLRN5/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-7fab0638 · mods/TinyBubbles: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.x7bDZOLRN5/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.x7bDZOLRN5/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-7fab0638 · mods/TinyBubbles/tinycharts: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.x7bDZOLRN5/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.x7bDZOLRN5/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-7fab0638 · mods/ntpdf/native/internal/rasterx: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.x7bDZOLRN5/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.x7bDZOLRN5/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-7fab0638 · mods/nt3d/aabbtree: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.x7bDZOLRN5/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.x7bDZOLRN5/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-7fab0638 · mods/nt3d/cam: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.x7bDZOLRN5/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.x7bDZOLRN5/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-7fab0638 · mods/ntlayout: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.x7bDZOLRN5/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.x7bDZOLRN5/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-7fab0638 · mods/ntpicture/animation: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.x7bDZOLRN5/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.x7bDZOLRN5/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
TinyGo 0.46.0-dev-7fab0638 · mods/ntactor: /opt/tinygo-dev/bin/tinygo test -c -o /tmp/tmp.x7bDZOLRN5/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/tmp.x7bDZOLRN5/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem
```

</details>
