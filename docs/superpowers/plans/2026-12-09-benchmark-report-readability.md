# Benchmark Report Readability Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the flat benchmark HTML table with a scorecard plus per-package verdicts (folded benchmark tables), and write the same summary as Markdown.

**Architecture:** `tools/benchreport` keeps its parser and JSON format. A pure comparison layer (wording, units, noise) feeds a `Summary` model built from a `Run`; two renderers (HTML via `html/template`, Markdown via `text/template` or a builder) turn the model into `<run>.html` and `<run>.md`.

**Tech Stack:** Go standard library only (`html/template`, `math`, `slices`). No JavaScript in the HTML.

**Spec:** `docs/superpowers/specs/2026-12-09-benchmark-report-readability-design.md`

## Global Constraints

- The first toolchain is the baseline; every other toolchain is compared with it.
- Ratio r = other / baseline. "About the same" when `max(r, 1/r) < 1.05`.
- Wording by kind, r > 1 / r < 1: time `slower`/`faster`; size `larger`/`smaller`; memory `more`/`less`; count `more`/`fewer`. Magnitude is `max(r, 1/r)` to two significant figures followed by `×` (`1.4×`, `14×`, `3.0×`).
- Colour classes: better `#0b6aa8`, worse `#b4530a`, same `#5b6b76`. Words always carry the verdict; colour is never the only cue.
- Uncertain (prefix `~`) when either side has fewer than 3 samples, or `(max − min) / median` on either side exceeds `|r − 1|`.
- HTML stays a single self-contained file: inline CSS, `<details>` for folding, no JavaScript.
- JSON report format is unchanged; old JSON reports must still render.
- Work on a branch (`bench-report-readability`), not `main`.

## Review Focus

1. Two toolchains with the same short name (two TinyGo builds of one release) must get distinct column names. Test in Task 2.
2. A single-toolchain run renders without verdicts or errors, and says there is nothing to compare. Tests in Tasks 2 and 3.
3. A benchmark present in only one toolchain (renamed, or the package failed partway) shows `—` and is excluded from geometric means and counts. Test in Task 2.
4. Zero baselines (`0 → 184 B/op`, `0 → 0 allocs/op`) never produce `Inf`, `NaN` or a division by zero in output. Tests in Tasks 1 and 2.
5. An old JSON report with no package metrics and the old `-benchtime=` command style renders, with binary and memory shown as `—`. Test in Task 4.

---

### Task 1: Comparison wording, units and noise

**Files:**
- Create: `tools/benchreport/compare.go`
- Test: `tools/benchreport/compare_test.go`

**Interfaces:**
- Produces:
  - `type Kind int` with constants `Time`, `Size`, `Memory`, `Count`.
  - `type Verdict struct { Ratio float64; Text string; Class string; Uncertain bool }` — `Class` is one of `"better"`, `"worse"`, `"same"`, `"none"` (`"none"` = not comparable, `Text` is `"—"`).
  - `func verdict(k Kind, ratio float64) Verdict` — wording only, no noise.
  - `func compare(k Kind, base, other []float64) Verdict` — medians, zero handling, noise.
  - `func median(vs []float64) float64`, `func spread(vs []float64) float64` (`(max−min)/median`; 0 when median is 0 or fewer than 2 values), `func geomean(ratios []float64) float64` (NaN for empty input).
  - `func formatValue(unit string, v float64) string` — dispatches on the Go benchmark unit: `ns/op` → time, `B/op` and byte metrics → bytes, anything else → count.
  - `func formatTime(ns float64) string`, `func formatBytes(b float64) string`, `func formatCount(n float64) string`.

- [ ] **Step 1: Write the failing tests** (table-driven, in `compare_test.go`)

```go
// TestVerdictWording
{Time, 1.4, "1.4× slower", "worse"}, {Time, 1 / 3.0, "3.0× faster", "better"},
{Time, 14.27, "14× slower", "worse"}, {Time, 1.049, "about the same", "same"},
{Time, 1.051, "1.1× slower", "worse"}, {Time, 0.96, "about the same", "same"},
{Size, 0.174, "5.7× smaller", "better"}, {Memory, 2.2, "2.2× more", "worse"},
{Memory, 0.628, "1.6× less", "better"}, {Count, 1.17, "1.2× more", "worse"},
{Count, 0.5, "2.0× fewer", "better"},

// TestCompareZeroes
compare(Count, []float64{0, 0, 0}, []float64{0, 0, 0}) == Verdict{Ratio: 1, Text: "same", Class: "same"}
compare(Size, []float64{0, 0, 0}, []float64{184, 184, 184}) -> Text "up from 0", Class "worse", Ratio is +Inf but Text/Class carry no "Inf"
compare(Size, []float64{64, 64, 64}, []float64{0, 0, 0})   -> Text "down to 0", Class "better"
compare(Time, nil, []float64{5}) -> Class "none", Text "—"

// TestCompareNoise
compare(Time, {100,100,100}, {150,150,150}).Uncertain == false
compare(Time, {100}, {150}).Uncertain == true                 // fewer than 3 samples
compare(Time, {80,100,120}, {105,110,115}).Uncertain == true  // base spread 0.4 > |r−1|

// TestFormat
formatTime(500) "500 ns"; formatTime(66625) "66.6 µs"; formatTime(821334) "821 µs"
formatTime(2797208) "2.80 ms"; formatTime(121122833) "121 ms"; formatTime(1.5e9) "1.50 s"
formatBytes(64) "64 B"; formatBytes(5552) "5.6 KB"; formatBytes(433616) "434 KB"
formatBytes(3943616) "3.9 MB"; formatBytes(352783424) "353 MB"
formatCount(2) "2"; formatCount(8780) "8,780"; formatCount(413246) "413,246"; formatCount(2.5) "2.5"
geomean([]float64{2, 0.5}) == 1
```

- [ ] **Step 2: Run and confirm they fail**

Run: `go test ./tools/benchreport -run 'TestVerdict|TestCompare|TestFormat' -v`
Expected: FAIL, undefined `verdict`, `compare`, `formatTime`, …

- [ ] **Step 3: Implement `compare.go`**

Time: three significant figures in the largest unit with value ≥ 1 (`ns`, `µs`, `ms`, `s`). Bytes: decimal units (1000), two significant figures below 10 of a unit, whole numbers above (`3.9 MB`, `434 KB`). Count: thousands separators for integers, up to three significant figures otherwise.

- [ ] **Step 4: Run and confirm they pass**

Run: `go test ./tools/benchreport -run 'TestVerdict|TestCompare|TestFormat' -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add tools/benchreport/compare.go tools/benchreport/compare_test.go
git commit -m "benchreport: add comparison wording, units and noise rules"
```

---

### Task 2: Summary model

**Files:**
- Create: `tools/benchreport/summary.go`
- Test: `tools/benchreport/summary_test.go`

**Interfaces:**
- Consumes: Task 1 (`Kind`, `Verdict`, `compare`, `geomean`, `formatValue`).
- Produces:
  - `func buildSummary(r Run) Summary` (the old `summarize`, `page`, `row`, `cell` and template stay untouched until Task 3, so every commit builds)
  - `type Summary struct { Run Run; Names []string; Scores []Score; Packages []PackageSummary; MostlyUncertain bool; DurationBenchtime bool; Failures []string }` — `Names[i]` is the display name of `Run.Toolchains[i]`; `Scores` has one entry per non-baseline toolchain (empty for a single toolchain).
  - `type Score struct { Name string; Speed Verdict; Faster, Slower, Same int; Binary, Gzip, Memory Verdict }`
  - `type PackageSummary struct { Name string; Lines []PackageLine; Rows []BenchRow }` — `Name` drops the `mods/` prefix; `Lines` has one entry per non-baseline toolchain.
  - `type PackageLine struct { Name string; Speed, Binary, Memory Verdict; Count int; Worst, Best string }` — `Worst`/`Best` like `"LargeMixedTree10k 1.7× slower"`; empty when not applicable.
  - `type BenchRow struct { Name string; Time []string; TimeVs []Verdict; Bytes, Allocs []string; BytesVs, AllocsVs []Verdict; Extra []ExtraMetric }` — `Name` drops the `Benchmark` prefix; value slices are indexed by toolchain (`"—"` when missing); `*Vs` slices are indexed by non-baseline toolchain.
  - `type ExtraMetric struct { Unit string; Values []string; Vs []Verdict }` — only for units other than `ns/op`, `B/op`, `allocs/op` whose medians differ between toolchains.
  - `func displayName(t Toolchain) string` — `"go version go1.27.4 darwin/arm64"` → `"Go 1.27.4"`, `"tinygo version 0.44.0 …"` → `"TinyGo 0.44.0"`, otherwise `t.Name`.

- [ ] **Step 1: Write the failing tests** (build `Run` values in Go, no files)

```go
// TestScorecard: baseline go, other tinygo, two packages, 3 samples each.
// ns/op ratios 2.0 and 0.5 plus one at 1.02 -> Score.Speed.Text "about the same", Faster 1, Slower 1, Same 1.
// package metrics executable 4e6 vs 1e6 -> Binary.Text "4.0× smaller"; peak RSS 2e6 vs 1e6 -> Memory.Text "2.0× less".

// TestPackageOrder: package with speed ratio 1.1 and one with 3.0 -> Packages[0] is the 3.0 one;
// a package with no comparable benchmarks sorts last.

// TestDisplayNames: two toolchains whose versions are both "tinygo version 0.45.0 linux/amd64",
// requested names "/opt/a/tinygo" and "/opt/b/tinygo" -> Names
// ["TinyGo 0.45.0 (/opt/a/tinygo)", "TinyGo 0.45.0 (/opt/b/tinygo)"].

// TestSingleToolchain: one toolchain -> len(Scores) == 0, every BenchRow has empty TimeVs, no panic.

// TestMissingBenchmark: BenchmarkOnlyGo exists only for the baseline -> its row has Time[1] == "—",
// TimeVs[0].Class == "none", and it is not counted in Faster/Slower/Same or the geometric mean.

// TestZeroAllocs: B/op 0 -> 184 renders BytesVs[0].Text "up from 0"; no field anywhere contains "Inf" or "NaN".

// TestExtraMetrics: pixels/op equal across toolchains -> Extra empty; rects/op 161 vs 170 -> one ExtraMetric.

// TestNoiseBanner: all benchmarks single-sample -> MostlyUncertain true.

// TestBenchtime: a package Command containing "-test.benchtime=1s" -> DurationBenchtime true;
// "-test.benchtime=100x" or old style "-benchtime=1x" -> false.
```

- [ ] **Step 2: Run and confirm they fail**

Run: `go test ./tools/benchreport -v`
Expected: FAIL, undefined `Summary`, `displayName`, …

- [ ] **Step 3: Implement `buildSummary(r Run) Summary` in `summary.go`**

Group samples by (package, benchmark) per toolchain; compare with Task 1's `compare`. Package speed = `geomean` of the package's comparable `ns/op` ratios; scorecard speed = `geomean` over all comparable benchmarks; binary, gzip and memory = `geomean` of per-package `executable (bytes)`, `gzip -9 (bytes)`, `peak RSS (bytes)` ratios (single values, so these verdicts are never marked uncertain). Counts use the verdict class (`better`/`worse`/`same`). `MostlyUncertain` when more than half of the comparable `ns/op` verdicts are uncertain. Sort packages by the largest `|log(Speed.Ratio)|` across lines, descending; packages without a comparable ratio last, then by name. Failures are collected as today.

- [ ] **Step 4: Run and confirm they pass**

Run: `go test ./tools/benchreport -v`
Expected: PASS (old and new tests)

- [ ] **Step 5: Commit**

```bash
git add tools/benchreport
git commit -m "benchreport: summarize runs into scorecard and package verdicts"
```

---

### Task 3: HTML report

**Files:**
- Create: `tools/benchreport/html.go` (template and `renderHTML`)
- Modify: `tools/benchreport/main.go` (`generate` calls `renderHTML(buildSummary(r))`; delete `cell`, `row`, `page`, the old `summarize` and the old template)
- Modify: `tools/benchreport/main_test.go` (`TestPartialPackage` calls `buildSummary` and asserts one package, one row, one failure)
- Test: `tools/benchreport/html_test.go`

**Interfaces:**
- Consumes: Task 2 (`Summary` and its types).
- Produces: `func renderHTML(s Summary) ([]byte, error)`.

Page order (from the spec): title and one-line run identity (timestamp, short toolchain names); noise banner when `MostlyUncertain`; benchtime footnote when `DurationBenchtime`; scorecard (one block per `Score`: speed with counts, binary with gzip underneath, peak memory); one `<details>` per package whose `<summary>` is the package line(s) and fold line (`▸ N benchmarks: worst … · best …`), containing a table with one row per `BenchRow` (median time per toolchain, time verdict per other toolchain, memory/op and allocs/op as `before → after` coloured by verdict, extra metrics on a sub-line); failures; a `<details>` "Run details" with full version strings, executables, host, CPU, commit, dirty flag and each package's command. Uncertain verdicts render as `~` + text with `title="fewer than 3 samples, or noisy"`.

- [ ] **Step 1: Write the failing tests**

```go
// TestHTMLStructure (summary from the Task 2 scorecard fixture):
// output contains "<details", "4.0× smaller", "Run details", "TinyGo"; does not contain "Δ %", "<script", "NaN", "Inf".
// TestHTMLSingleToolchain: contains "nothing to compare"; no verdict classes rendered.
// TestHTMLEscapes: a benchmark named `Benchmark<b>` appears escaped as "&lt;b&gt;".
```

- [ ] **Step 2: Run and confirm they fail**

Run: `go test ./tools/benchreport -run TestHTML -v`
Expected: FAIL, undefined `renderHTML`

- [ ] **Step 3: Implement `renderHTML`, switch `generate` to it, remove the old model and template, update `TestPartialPackage`**

- [ ] **Step 4: Run all tests, then regenerate a real report and look at it**

Run: `go test ./tools/benchreport -v && go run ./tools/benchreport reports/<latest>.json`
Expected: PASS; the HTML opens offline and shows the scorecard, folded packages and run details.

- [ ] **Step 5: Commit**

```bash
git add tools/benchreport
git commit -m "benchreport: render scorecard and package summaries as HTML"
```

---

### Task 4: Markdown report and wiring

**Files:**
- Create: `tools/benchreport/markdown.go`
- Create: `tools/benchreport/testdata/fixture.txt`, `testdata/old.json`, `testdata/fixture.md` (golden)
- Modify: `tools/benchreport/main.go` (`generate` also writes `<base>.md`)
- Modify: `scripts/bench.sh:84` (list the `.md` path), `README.md` (benchmark paragraph mentions the Markdown file and the scorecard)
- Test: `tools/benchreport/markdown_test.go`

**Interfaces:**
- Consumes: Task 2 (`Summary`), Task 3 (`generate` already calls `renderHTML`).
- Produces: `func renderMarkdown(s Summary) ([]byte, error)`.

Markdown content: a scorecard table (`| | Speed | Test binary | Peak memory |`, one row per `Score`, e.g. `| TinyGo 0.44.0 vs Go 1.27.4 | 1.2× slower (9 faster · 23 slower · 4 about the same) | 5.7× smaller (9.0× gzipped) | 1.6× less |`); the noise and benchtime notes as blockquotes; a bullet list of package lines; then per package `<details><summary>NAME: N benchmarks</summary>`, a blank line, a Markdown table of its rows, and `</details>`. No colour. `|` in names is escaped as `\|`.

- [ ] **Step 1: Write the fixtures and failing tests**

`testdata/fixture.txt`: a hand-written raw report in today's format (header lines, two toolchains `go` and `tinygo`, two packages, three samples per benchmark, one custom metric that differs, one `FAILED:` line, `package metrics:` lines).
`testdata/old.json`: two toolchains, samples only, no `metrics` on packages, commands using `-benchtime=1x`.

```go
// TestMarkdownGolden: parse fixture.txt -> buildSummary -> renderMarkdown equals testdata/fixture.md
//   (regenerate with: go test ./tools/benchreport -run TestMarkdownGolden -update).
// TestGenerateWritesAll: copy fixture.txt to a temp dir, generate() -> .json, .html and .md all exist.
// TestOldJSON: generate(old.json) succeeds; the .md contains "—" in the binary and memory columns.
```

- [ ] **Step 2: Run and confirm they fail**

Run: `go test ./tools/benchreport -run 'TestMarkdown|TestGenerate|TestOldJSON' -v`
Expected: FAIL, undefined `renderMarkdown`

- [ ] **Step 3: Implement `renderMarkdown`, write `<base>.md` in `generate`, create the golden file with `-update`, and read it to check it by eye**

- [ ] **Step 4: Run everything**

Run: `go test ./tools/... && go vet ./tools/... && gofmt -l tools`
Expected: all tests PASS, no vet output, no files listed by gofmt.

- [ ] **Step 5: Update `scripts/bench.sh` and `README.md`, then run a tiny real benchmark end to end**

Run: `ONLY=nt3d/cam BENCHTIME=10x COUNT=3 task bench`
Expected: the final line lists `.txt`, `.json`, `.html` and `.md`; the Markdown pastes cleanly into a GitHub comment preview.

- [ ] **Step 6: Commit**

```bash
git add tools/benchreport scripts/bench.sh README.md
git commit -m "benchreport: write a Markdown summary alongside the HTML report"
```
