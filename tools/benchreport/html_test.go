package main

import (
	"strings"
	"testing"
)

func mustHTML(t *testing.T, r Run) string {
	t.Helper()
	b, err := renderHTML(buildSummary(r))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestHTMLStructure(t *testing.T) {
	out := mustHTML(t, scorecardRun())
	for _, want := range []string{"<details", "4.0× smaller", "Run details", "TinyGo 0.44.0", "about the same", "2.0× slower"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q", want)
		}
	}
	for _, bad := range []string{"Δ %", "<script", "NaN", "Inf"} {
		if strings.Contains(out, bad) {
			t.Errorf("contains %q", bad)
		}
	}
}

func TestHTMLSingleToolchain(t *testing.T) {
	out := mustHTML(t, Run{Toolchains: []Toolchain{goTC(pkg("mods/a", nil, samples("BenchmarkX", 3, ns(100))))}})
	if !strings.Contains(out, "nothing to compare") {
		t.Error("no single-toolchain notice")
	}
	if !strings.Contains(out, "▸ 1 benchmark<") {
		t.Error("benchmark count not singular")
	}
	if strings.Contains(out, `class="worse"`) || strings.Contains(out, `class="better"`) {
		t.Error("verdicts rendered for a single toolchain")
	}
}

func TestHTMLEscapes(t *testing.T) {
	out := mustHTML(t, Run{Toolchains: []Toolchain{
		goTC(pkg("mods/a", nil, samples("Benchmark<script>x", 3, ns(100)))),
		tinyTC(pkg("mods/a", nil, samples("Benchmark<script>x", 3, ns(100)))),
	}})
	if !strings.Contains(out, "&lt;script&gt;x") || strings.Contains(out, "<script>x") {
		t.Error("benchmark name not escaped")
	}
}

func TestHTMLMeasuresAndBenchtimeNote(t *testing.T) {
	r := scorecardRun()
	r.Toolchains[0].Packages[0].Command = "bench.test -test.benchtime=1s"
	out := mustHTML(t, r)
	if !strings.Contains(out, "4.0 MB → 1.0 MB") {
		t.Error("package binary sizes missing")
	}
	if strings.Contains(out, `class="banner">⚠ Benchmarks ran for a fixed duration`) || !strings.Contains(out, `<p class="note">Benchmarks ran for a fixed duration`) {
		t.Error("benchtime notice should be a note, not a banner")
	}
}

func TestHTMLNav(t *testing.T) {
	s := buildSummary(scorecardRun())
	s.Nav = Nav{AllRuns: "runs.html", Notice: "The latest run, 2026-12-16 08:17 UTC, was incomplete.", NoticeURL: "runs/20261216T081700Z/bench.html"}
	b, err := renderHTML(s)
	if err != nil {
		t.Fatal(err)
	}
	out := string(b)
	for _, want := range []string{`href="runs.html"`, "← All runs", "was incomplete", `href="runs/20261216T081700Z/bench.html"`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q", want)
		}
	}
}

func TestHTMLNoNavByDefault(t *testing.T) {
	out := mustHTML(t, scorecardRun())
	if strings.Contains(out, "All runs") || strings.Contains(out, `class="nav"`) {
		t.Error("navigation rendered without being set")
	}
}
