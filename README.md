# tinygo-corpus

[![Corpus tests](https://github.com/NimbleTerminal/tinygo-corpus/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/NimbleTerminal/tinygo-corpus/actions/workflows/ci.yml?query=branch%3Amain)
[![Weekly benchmarks](https://github.com/NimbleTerminal/tinygo-corpus/actions/workflows/bench-pages.yml/badge.svg?branch=main)](https://github.com/NimbleTerminal/tinygo-corpus/actions/workflows/bench-pages.yml?query=branch%3Amain)

NimbleTerminal's contribution to the TinyGo test corpus
([dgryski/tinygo-test-corpus](https://github.com/dgryski/tinygo-test-corpus)).
That corpus runs `tinygo test` across real-world Go packages on every TinyGo
change. This repository collects the NimbleTerminal packages that build
under TinyGo into one entry for it.

## How it works

`mods/` holds **trimmed snapshots of NimbleTerminal modules, each pinned to
a tag or commit** in [`corpus.yaml`](corpus.yaml). A snapshot keeps:

- the module's own `go.mod` and `go.sum` (and those of any nested module a
  listed package lives in),
- each listed package, plus every package it imports from the same module,
  followed through test imports too,
- `testdata/` directories and `//go:embed` targets,
- license and notice files.

Import paths are unchanged, so these are the packages' **real tests**,
internal (`package foo`) tests included. Each snapshot has a
`CORPUS_SOURCE.txt` naming the repository, ref and commit it came from.

Why snapshots and not one entry per repository: the corpus runner always
tests the latest commit on each repository's default branch. Pinned
snapshots mean a NimbleTerminal refactor never breaks TinyGo's CI; the
corpus moves only when you bump a ref here.

## Layout

```
corpus.yaml           modules, refs and packages (the only file you edit by hand)
mods/                 generated snapshots: run `task sync`, commit the result
repos.snippet.yaml    generated entry for the corpus's repos.yaml
tools/ntsync/         sync / verify / list / snippet
scripts/test.sh       tinygo test per package, as the corpus runner does it
scripts/harness.sh    the same, through the real dgryski runner
.github/workflows/    verify + tinygo on native, wasip1, wasip2 + harness
```

## Workflow

Testing the complete corpus needs Go 1.27.1+, [TinyGo](https://tinygo.org/getting-started/install/) and
[Task](https://taskfile.dev) (or run the commands under each task directly).

```sh
task test                      # all packages, native + wasip1 + wasip2
task test -- wasip1            # one target
ONLY=ntpdf task test           # some packages

task bench                     # native Go and TinyGo benchmarks, saved in reports/
ONLY=ntlayout BENCH=Dashboard COUNT=5 task bench -- go /opt/tinygo-a/bin/tinygo /opt/tinygo-b/bin/tinygo

task sync                      # after editing corpus.yaml: refresh mods/
task sync -- -only ntpdf       # one module
task sync-local -- ~/src       # take modules from ~/src/<name>, uncommitted edits included
task verify                    # mods/ matches corpus.yaml (CI runs this)

task harness                   # run through dgryski's runner, exactly as their CI will
task snippet                   # print the entry for their repos.yaml
```

Native benchmarks require Python 3 and run sequentially. TinyGo builds use its native default garbage collector, `boehm` (set `GC` to compare another; `task test` keeps the corpus runner's `precise`), and `-opt=2`, which optimizes for speed as Go does, rather than TinyGo's default `-opt=z`, which optimizes for size (set `OPT` to change it). With `-opt=z`, ntlayout ran about twice as slow; with `-opt=2` it was slightly faster than Go on an Apple M-series Mac, and its test binary grew 8%. Tests keep TinyGo's defaults. Every report lists the flags each toolchain was built and run with. Package measurements include elapsed execution time, peak resident memory on macOS and Linux, and test executable bytes before and after gzip level 9. A run writes raw text, JSON samples, a standalone HTML comparison and a Markdown summary under the same timestamp in `reports/`. The first toolchain is the baseline. Both reports open with a scorecard (speed as the geometric mean of time ratios, test binary size, peak memory), then one verdict line per package with its benchmarks folded underneath, largest speed difference first. Comparisons read as `1.4× slower` or `3.0× faster`; within 5% is "about the same", and `~` marks results with fewer than three samples or more noise than difference. The Markdown pastes into GitHub issues and pull requests. Standard Go benchmarks default to one logical processor. Set `GOMAXPROCS` to compare a different setting. Regenerate both reports with `task bench-report -- reports/<run>.json`. Each report includes the UTC timestamp, corpus commit, toolchain versions and commands; the raw benchmark output stays in the `.txt` file. Set `BENCHTIME` to change the default one second per benchmark and `COUNT` to change the default three samples.

For package-level elapsed time and peak RSS comparisons, set a fixed iteration
count such as `BENCHTIME=100x` and use the same selection and sample count.
A duration such as `1s` lets each toolchain perform a different amount of work.
Executable and gzip sizes include the toolchains' default debug information.

### Weekly benchmarks

<https://nimbleterminal.github.io/tinygo-corpus/> shows the corpus
benchmarked with the latest stable Go, the latest TinyGo release and the
TinyGo dev build, each TinyGo compared with Go. The weekly benchmarks workflow (`bench-pages.yml`)
runs every Monday at 08:17 UTC and can be started by hand; it uses
`BENCHTIME=100x COUNT=5`. Timings come from GitHub's shared Linux machines,
so treat small speed differences as noise; binary sizes and allocations are
the reliable figures. Every run is archived on the `gh-pages` branch and
listed on the site's "All runs" page with the TinyGo flags it used; runs before 10 December 2026 used `-opt=z`, so their speed and size are not comparable with later runs. A run where a toolchain could not be
installed is still published and marked incomplete there; the front page
shows the newest run that has Go and at least one TinyGo build. Only the
publishing job can write to the repository: the benchmark job, which runs a
nightly compiler, gets a read-only token.

### Adding or fixing a package

1. Add it under its module in `corpus.yaml` (paths are relative to the repository
   root), then `task sync`.
2. `task test`. For a failure, either fix it upstream and bump `ref`, or record
   it:
   - `skip: TestName|OtherTest`: skipped on every target,
   - `skipwasi: true`: the whole package is skipped on wasip1/wasip2,
   - `skipwasi: TestName`: skipped only on wasip1/wasip2,
   - `stacksize: 64kb`, or `stacksizewasi: 64kb` for a WASI override.
3. `task sync` warns when a listed package's test refers to a file outside its
   package (`../something`). Add the path under the module's `extra:` or skip
   that test. Some warnings refer to literal strings used in tests.
4. `task snippet > repos.snippet.yaml`, commit, and send the snippet to
   tinygo-test-corpus.

The top-level `tags: noasm` setting selects portable implementations for every
package, including the x/image vector rasterizer on linux/amd64.

## Verified coverage

The **Corpus tests** badge at the top, also shown on every benchmark page,
is the latest corpus tests run (`ci.yml`) on `main`: every push plus a weekly run on Mondays at
06:17 UTC. It turns red when the harness checks or TinyGo 0.45.0 fail on any
target. TinyGo dev jobs are allowed to fail without turning it red, so check
the run itself for dev results. The **Weekly benchmarks** badge turns red when
a run could not install a toolchain or a package failed to build or run.

On Linux amd64 with Go 1.27.1, the corpus passed 64 native packages and 63
each on wasip1 and wasip2 under both TinyGo 0.45.0 and the TinyGo dev build
(0.46.0-dev-1b42440f); the upstream harness passed the same with 0.45.0.
XDG is the one package skipped on WASI, and the WASI filter suites skip the
LZW cancellation test.
[GitHub Actions run 48402113511](https://github.com/NimbleTerminal/tinygo-corpus/actions/runs/48402113511)

CI runs Go 1.27.1 (the version TinyGo's own CI uses) with TinyGo 0.45.0 and,
reported but not blocking, the TinyGo dev build; the corpus needs Go 1.27.1
or later. In an earlier check with TinyGo 0.45.0,
nthtml/latex panicked on native Linux, exceeded a 60-second limit during
wasip1 rendering, and failed to compile termios on wasip2.

Left out on purpose:

- nthtml/latex is deferred pending the toolchain failures above.
- TinyBubbles/tinyhal requires bare-metal legacy driver helpers when built with TinyGo.
- `ntfonts/packs/emoji` and `packs/emoji/sbix`: about 21 MB of embedded Noto
  Color Emoji in every test binary.
- Packages that use cgo, `os/exec`, `os/signal`, `net/http/httptest`, GPU code
  (gogpu, ebiten, purego), quic-go or duckdb.
- Packages that depend on Bubble Tea v2 / Lip Gloss v2 / ultraviolet (about 17,
  mostly in TinyBubbles and booba). Worth trying once the core list is green.
- Commands, examples and tools.

Two repo-hygiene tests are skipped because they read files outside their
package, which the trimmed snapshot doesn't carry: ntrecord's
`TestRepositoryRespectsBoundaries` and ntshim's
`TestVendoredBundlesMatchProvenance`.
