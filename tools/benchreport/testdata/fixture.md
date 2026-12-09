# Corpus benchmarks

20261209T120000Z · Go 1.27.4 vs TinyGo 0.44.0 · Darwin arm64

| | Speed | Test binary | Peak memory |
|---|---|---|---|
| TinyGo 0.44.0 vs Go 1.27.4 | 1.4× slower (1 faster · 2 slower · 0 about the same) | 4.0× smaller (6.7× smaller gzipped) | 2.0× less |

## Packages

Largest speed difference first; median values per operation.

- **beta**: ~4.0× slower · binary — · peak memory — · worst Walk 4.0× slower
- **alpha**: 1.2× faster · binary 4.0× smaller · peak memory 2.0× less · worst Parse 1.5× slower · best Render 2.0× faster

<details><summary>beta: 1 benchmark</summary>

| Benchmark | Go 1.27.4 | TinyGo 0.44.0 | vs TinyGo 0.44.0 | Memory/op | Allocs/op |
|---|---:|---:|---|---|---|
| Walk | 500 ns | 2.00 µs | ~4.0× slower | 0 B → 0 B (same) | 0 → 0 (same) |

</details>

<details><summary>alpha: 2 benchmarks</summary>

| Benchmark | Go 1.27.4 | TinyGo 0.44.0 | vs TinyGo 0.44.0 | Memory/op | Allocs/op |
|---|---:|---:|---|---|---|
| Parse | 1.00 µs | 1.50 µs | 1.5× slower | 512 B → 640 B (1.3× more) | 4 → 5 (1.3× more) |
| Render | 2.00 µs | 1.00 µs | 2.0× faster | 0 B → 0 B (same) | 0 → 0 (same) |
| ↳ rects/op | 161 | 170 | 1.1× more | | |

</details>

## Failures

- FAILED: mods/beta (tinygo)
