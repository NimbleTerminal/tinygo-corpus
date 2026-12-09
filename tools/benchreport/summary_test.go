package main

import (
	"fmt"
	"strings"
	"testing"
)

// samples returns n copies of one benchmark result.
func samples(name string, n int, metrics map[string]float64) []Sample {
	var out []Sample
	for range n {
		out = append(out, Sample{Name: name, Iterations: 100, Metrics: metrics})
	}
	return out
}

func ns(v float64) map[string]float64 { return map[string]float64{"ns/op": v} }

func pkg(name string, metrics map[string]float64, ss ...[]Sample) Package {
	p := Package{Name: name, Metrics: metrics, Command: "bench.test -test.benchtime=100x"}
	for _, s := range ss {
		p.Samples = append(p.Samples, s...)
	}
	return p
}

func goTC(pkgs ...Package) Toolchain {
	return Toolchain{Name: "go", Version: "go version go1.27.4 darwin/arm64", Packages: pkgs}
}

func tinyTC(pkgs ...Package) Toolchain {
	return Toolchain{Name: "tinygo", Version: "tinygo version 0.44.0 darwin/arm64 (using go version go1.27.4 and LLVM version 22.1.4)", Packages: pkgs}
}

func pkgMetrics(exe, gz, rss float64) map[string]float64 {
	return map[string]float64{"executable (bytes)": exe, "gzip -9 (bytes)": gz, "peak RSS (bytes)": rss, "elapsed (ms)": 10}
}

func scorecardRun() Run {
	return Run{Toolchains: []Toolchain{
		goTC(
			pkg("mods/a", pkgMetrics(4e6, 2e6, 2e6), samples("BenchmarkSlow", 3, ns(100)), samples("BenchmarkFast", 3, ns(100))),
			pkg("mods/b", pkgMetrics(4e6, 2e6, 2e6), samples("BenchmarkSame", 3, ns(100))),
		),
		tinyTC(
			pkg("mods/a", pkgMetrics(1e6, 0.5e6, 1e6), samples("BenchmarkSlow", 3, ns(200)), samples("BenchmarkFast", 3, ns(50))),
			pkg("mods/b", pkgMetrics(1e6, 0.5e6, 1e6), samples("BenchmarkSame", 3, ns(102))),
		),
	}}
}

func TestScorecard(t *testing.T) {
	s := buildSummary(scorecardRun())
	if len(s.Scores) != 1 {
		t.Fatalf("scores: %+v", s.Scores)
	}
	sc := s.Scores[0]
	if sc.Name != "TinyGo 0.44.0" || sc.Speed.Text != "about the same" || sc.Faster != 1 || sc.Slower != 1 || sc.Same != 1 {
		t.Errorf("speed: %+v", sc)
	}
	if sc.Binary.Text != "4.0× smaller" || sc.Gzip.Text != "4.0× smaller" || sc.Memory.Text != "2.0× less" {
		t.Errorf("binary %q gzip %q memory %q", sc.Binary.Text, sc.Gzip.Text, sc.Memory.Text)
	}
	if s.Names[0] != "Go 1.27.4" || s.Names[1] != "TinyGo 0.44.0" {
		t.Errorf("names %v", s.Names)
	}
	var a PackageSummary
	for _, p := range s.Packages {
		if p.Name == "a" {
			a = p
		}
	}
	if a.Name != "a" || len(a.Lines) != 1 || a.Lines[0].Count != 2 {
		t.Fatalf("package a: %+v", a)
	}
	if a.Lines[0].Worst != "Slow 2.0× slower" || a.Lines[0].Best != "Fast 2.0× faster" {
		t.Errorf("worst %q best %q", a.Lines[0].Worst, a.Lines[0].Best)
	}
	row := a.Rows[0]
	if row.Name != "Slow" || row.Time[0] != "100 ns" || row.Time[1] != "200 ns" || row.TimeVs[0].Text != "2.0× slower" {
		t.Errorf("row %+v", row)
	}
}

func TestPackageOrder(t *testing.T) {
	r := Run{Toolchains: []Toolchain{
		goTC(pkg("mods/near", nil, samples("BenchmarkX", 3, ns(100))),
			pkg("mods/far", nil, samples("BenchmarkX", 3, ns(100))),
			pkg("mods/alone", nil, samples("BenchmarkOnlyGo", 3, ns(100)))),
		tinyTC(pkg("mods/near", nil, samples("BenchmarkX", 3, ns(110))),
			pkg("mods/far", nil, samples("BenchmarkX", 3, ns(300)))),
	}}
	var got []string
	for _, p := range buildSummary(r).Packages {
		got = append(got, p.Name)
	}
	if strings.Join(got, " ") != "far near alone" {
		t.Errorf("order %v", got)
	}
}

func TestDisplayNames(t *testing.T) {
	v := "tinygo version 0.45.0 linux/amd64 (using go version go1.26.11 and LLVM version 20.1.1)"
	r := Run{Toolchains: []Toolchain{{Name: "/opt/a/tinygo", Version: v}, {Name: "/opt/b/tinygo", Version: v}}}
	s := buildSummary(r)
	if s.Names[0] != "TinyGo 0.45.0 (/opt/a/tinygo)" || s.Names[1] != "TinyGo 0.45.0 (/opt/b/tinygo)" {
		t.Errorf("names %v", s.Names)
	}
	if n := displayName(Toolchain{Name: "mygo", Version: "something else"}); n != "mygo" {
		t.Errorf("fallback name %q", n)
	}
}

func TestSingleToolchain(t *testing.T) {
	s := buildSummary(Run{Toolchains: []Toolchain{goTC(pkg("mods/a", nil, samples("BenchmarkX", 3, ns(100))))}})
	if len(s.Scores) != 0 || len(s.Packages) != 1 || len(s.Packages[0].Lines) != 0 {
		t.Fatalf("summary %+v", s)
	}
	if row := s.Packages[0].Rows[0]; len(row.TimeVs) != 0 || row.Time[0] != "100 ns" {
		t.Errorf("row %+v", row)
	}
}

func TestMissingBenchmark(t *testing.T) {
	r := Run{Toolchains: []Toolchain{
		goTC(pkg("mods/a", nil, samples("BenchmarkBoth", 3, ns(100)), samples("BenchmarkOnlyGo", 3, ns(100)))),
		tinyTC(pkg("mods/a", nil, samples("BenchmarkBoth", 3, ns(400)))),
	}}
	s := buildSummary(r)
	var only BenchRow
	for _, row := range s.Packages[0].Rows {
		if row.Name == "OnlyGo" {
			only = row
		}
	}
	if only.Time[1] != "—" || only.TimeVs[0].Class != "none" {
		t.Errorf("row %+v", only)
	}
	if sc := s.Scores[0]; sc.Slower != 1 || sc.Faster+sc.Same != 0 || sc.Speed.Text != "4.0× slower" {
		t.Errorf("score %+v", sc)
	}
}

func TestZeroAllocs(t *testing.T) {
	r := Run{Toolchains: []Toolchain{
		goTC(pkg("mods/a", nil, samples("BenchmarkX", 3, map[string]float64{"ns/op": 10, "B/op": 0, "allocs/op": 0}))),
		tinyTC(pkg("mods/a", nil, samples("BenchmarkX", 3, map[string]float64{"ns/op": 10, "B/op": 184, "allocs/op": 0}))),
	}}
	s := buildSummary(r)
	row := s.Packages[0].Rows[0]
	if row.BytesVs[0].Text != "up from 0" || row.AllocsVs[0].Text != "same" {
		t.Errorf("row %+v", row)
	}
	if dump := fmt.Sprintf("%+v", s.Packages); strings.Contains(dump, "Text:Inf") || strings.Contains(dump, "NaN") {
		t.Errorf("non-finite output: %s", dump)
	}
}

func TestExtraMetrics(t *testing.T) {
	m := func(rects float64) map[string]float64 {
		return map[string]float64{"ns/op": 10, "pixels/op": 8820, "rects/op": rects}
	}
	r := Run{Toolchains: []Toolchain{
		goTC(pkg("mods/a", nil, samples("BenchmarkX", 3, m(161)))),
		tinyTC(pkg("mods/a", nil, samples("BenchmarkX", 3, m(170)))),
	}}
	extra := buildSummary(r).Packages[0].Rows[0].Extra
	if len(extra) != 1 || extra[0].Unit != "rects/op" || extra[0].Values[1] != "170" {
		t.Errorf("extra %+v", extra)
	}
}

func TestNoiseBanner(t *testing.T) {
	r := Run{Toolchains: []Toolchain{
		goTC(pkg("mods/a", nil, samples("BenchmarkX", 1, ns(100)), samples("BenchmarkY", 1, ns(100)))),
		tinyTC(pkg("mods/a", nil, samples("BenchmarkX", 1, ns(150)), samples("BenchmarkY", 1, ns(150)))),
	}}
	if !buildSummary(r).MostlyUncertain {
		t.Error("single-sample run not flagged")
	}
	if buildSummary(scorecardRun()).MostlyUncertain {
		t.Error("steady run flagged")
	}
}

func TestBenchtime(t *testing.T) {
	for cmd, want := range map[string]bool{
		"bench.test -test.run=\\^\\$ -test.benchtime=1s -test.count=3": true,
		"bench.test -test.benchtime=100x":                              false,
		"/opt/homebrew/bin/go test -run=\\^\\$ -benchtime=1x -count=2": false,
	} {
		p := pkg("mods/a", nil, samples("BenchmarkX", 3, ns(1)))
		p.Command = cmd
		if got := buildSummary(Run{Toolchains: []Toolchain{goTC(p)}}).DurationBenchtime; got != want {
			t.Errorf("%q: got %v", cmd, got)
		}
	}
}

func TestPackageMeasures(t *testing.T) {
	s := buildSummary(scorecardRun())
	var a PackageSummary
	for _, p := range s.Packages {
		if p.Name == "a" {
			a = p
		}
	}
	got := map[string]ExtraMetric{}
	for _, m := range a.Measures {
		got[m.Unit] = m
	}
	if m := got["test binary"]; strings.Join(m.Values, " → ") != "4.0 MB → 1.0 MB" || m.Vs[0].Text != "4.0× smaller" {
		t.Errorf("binary %+v", m)
	}
	if m := got["peak RSS"]; strings.Join(m.Values, " → ") != "2.0 MB → 1.0 MB" || m.Vs[0].Text != "2.0× less" {
		t.Errorf("rss %+v", m)
	}
	if m := got["elapsed"]; strings.Join(m.Values, " → ") != "10.0 ms → 10.0 ms" {
		t.Errorf("elapsed %+v", m)
	}
	single := buildSummary(Run{Toolchains: []Toolchain{goTC(pkg("mods/a", pkgMetrics(4e6, 2e6, 2e6), samples("BenchmarkX", 3, ns(1))))}})
	if len(single.Packages[0].Measures) == 0 {
		t.Error("single toolchain lost its package measures")
	}
}

func TestExtraMetricsNeutral(t *testing.T) {
	m := func(rects float64) map[string]float64 { return map[string]float64{"ns/op": 10, "rects/op": rects} }
	r := Run{Toolchains: []Toolchain{
		goTC(pkg("mods/a", nil, samples("BenchmarkX", 3, m(170)))),
		tinyTC(pkg("mods/a", nil, samples("BenchmarkX", 3, m(161)))),
	}}
	if v := buildSummary(r).Packages[0].Rows[0].Extra[0].Vs[0]; v.Class != "neutral" || v.Text != "1.1× fewer" {
		t.Errorf("extra verdict %+v", v)
	}
}

func TestWorstBestUncertain(t *testing.T) {
	r := Run{Toolchains: []Toolchain{
		goTC(pkg("mods/a", nil, samples("BenchmarkSlow", 1, ns(100)), samples("BenchmarkFast", 1, ns(100)))),
		tinyTC(pkg("mods/a", nil, samples("BenchmarkSlow", 1, ns(300)), samples("BenchmarkFast", 1, ns(20)))),
	}}
	l := buildSummary(r).Packages[0].Lines[0]
	if l.Worst != "Slow ~3.0× slower" || l.Best != "Fast ~5.0× faster" {
		t.Errorf("worst %q best %q", l.Worst, l.Best)
	}
}
