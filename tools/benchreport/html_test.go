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
