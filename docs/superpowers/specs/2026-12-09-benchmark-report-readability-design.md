# Benchmark report readability

Small change to `tools/benchreport`. Approved layout: package summaries (mockup C).

## Why

A report exists to answer one question: how much better or worse is TinyGo
than Go, or than another TinyGo version? Today's HTML answers it badly: one
row per benchmark *and* metric (154 rows in the last run), raw numbers
(`2797208`), each comparison stated twice (ratio and Δ %), no overall verdict,
no sense of noise, and full version strings as column headers.

## Goals

- The overall answer is visible without scrolling: a scorecard.
- Each package has a one-line verdict; its benchmarks are one click away.
- Every comparison is phrased the same way, in words: `1.4× slower`,
  `3.0× faster`, `about the same`.
- The same summary can be pasted into a GitHub issue or PR.

Non-goals: interactive sorting or filtering, switching the baseline in the
browser, charts, changes to how `scripts/bench.sh` runs benchmarks.

Anti-goals: a report that looks precise when it isn't (single samples
presented without warning), or one that no longer opens as a single file
offline.

## Approaches considered

1. Static HTML from the existing Go `html/template`, folding with
   `<details>`, no JavaScript.
2. JSON embedded in the page, rendered by JavaScript: interactive, but more
   code, harder to test, blank without scripts.
3. Approach 1 plus a Markdown rendering of the same summary.

**Chosen: 3.** Static HTML stays self-contained and testable in Go; the
Markdown copy covers sharing results with TinyGo maintainers.

## Design

**Outputs.** `benchreport` writes `<run>.html` and `<run>.md` next to the
JSON, from either a `.txt` or a `.json` input. `scripts/bench.sh` lists the
`.md` path with the others. JSON format is unchanged.

**Baseline.** The first toolchain stays the baseline. With three or more
toolchains, every other toolchain is compared with it, and each verdict
appears once per non-baseline toolchain.

**Comparison wording** *(my call)*. Ratio r = other / baseline, for
"lower is better" metrics (time, bytes, allocations, RSS):
- r within 5% of 1: `about the same`
- r > 1: `r× slower` (time) / `r× larger` (bytes) / `r× more` (allocs, RSS)
- r < 1: `(1/r)× faster` / `smaller` / `fewer` / `less`

Shown to two significant figures (`1.4×`, `14×`). Colour: blue = better,
orange = worse, grey = about the same (colour-blind safe; never the only
cue, the words carry it).

**Scorecard** (top of page, per non-baseline toolchain):
- speed: geometric mean of `ns/op` ratios across every benchmark that both
  toolchains ran, plus counts faster / slower / about the same;
- test binary: geometric mean of executable-size ratios across packages,
  with the gzip figure underneath;
- peak memory: geometric mean of peak-RSS ratios across packages.

**Package lines**, sorted with the largest speed difference from baseline
first *(my call)*: `ntlayout: 1.4× slower · binary 3.9× smaller · peak
memory 2.2× more`, then a fold line naming the count and the worst and best
benchmark. Opening it shows a table, one row per benchmark: median time per
toolchain, the time verdict, memory/op and allocs/op as `before → after`
with verdict colour. Units are humanised (`ns`, `µs`, `ms`, `s`; `B`, `KB`,
`MB`; thousands separators). Custom counters (`pixels/op` and the like)
appear only when toolchains disagree on them.

**Noise** *(my call)*. A comparison is marked uncertain (shown with a `~`
and a tooltip) when either side has fewer than 3 samples, or when the
spread `(max − min) / median` on either side is larger than the difference
`|r − 1|`. The scorecard shows a banner when most results are uncertain.
When the recorded benchtime is a duration rather than a fixed count (`Nx`),
a footnote says elapsed-time and peak-RSS comparisons are not
like-for-like (as the README already explains).

**Headers.** Toolchains are named short (`Go 1.27.4`, `TinyGo 0.44.0`,
parsed from the version line); the full version strings, executables,
host, commit and commands move to a "Run details" fold at the bottom.
Failures stay listed, above the run details.

**Markdown.** The scorecard as a short table, the package lines as a list,
and each package's benchmark table inside a `<details>` block (GitHub
renders these). No colour; the words carry the verdict.

## Left to the builder

Exact CSS, number-formatting helpers, file layout inside
`tools/benchreport`, and tests: at least the wording/threshold rules, the
geometric means, the noise rule, and golden output for a small fixture run.
